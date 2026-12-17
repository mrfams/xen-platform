package xenadmin

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Email == "" || in.Password == "" {
		writeErr(w, 400, "email and password are required")
		return
	}
	var id, email, name, hash, status, roleKey string
	err := s.db.QueryRow(r.Context(), `select id::text, email, name, coalesce(password_hash,''), status, role_key from staff where lower(email)=$1`, in.Email).Scan(&id, &email, &name, &hash, &status, &roleKey)
	if err != nil || hash == "" || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		s.logSecurity(r, "login_failed", "medium", in.Email, "Invalid credentials", "staff", "", "")
		s.audit(nil, r, "auth.login", "staff", "", "failure", map[string]any{"email": in.Email})
		writeErr(w, 401, "invalid email or password")
		return
	}
	if status != "active" {
		s.logSecurity(r, "login_blocked", "medium", in.Email, "Staff account is "+status, "staff", id, id)
		writeErr(w, 403, "staff account is not active")
		return
	}
	var mfaEnabled bool
	_ = s.db.QueryRow(r.Context(), `select mfa_enabled from staff where id=$1`, id).Scan(&mfaEnabled)
	if mfaEnabled {
		challenge := randToken(32)
		if _, err := s.db.Exec(r.Context(), `insert into mfa_challenges (staff_id, token_hash, expires_at) values ($1,$2, now() + interval '10 minutes')`, id, hashToken(challenge)); err != nil {
			writeErr(w, 500, "could not start MFA challenge")
			return
		}
		s.logSecurity(r, "mfa_challenge", "low", email, "Password accepted, MFA required", "staff", id, id)
		writeJSON(w, 200, map[string]any{"mfa_required": true, "challenge": challenge, "email": email})
		return
	}
	s.createSession(w, r, id, email, name, roleKey, false, "password")
}

func (s *Server) handleMFAChallenge(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Challenge string `json:"challenge"`
		Code      string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	var id, staffID, email, name, roleKey, secret, status string
	err := s.db.QueryRow(r.Context(), `select c.id::text, st.id::text, st.email, st.name, st.role_key, st.totp_secret, st.status
		from mfa_challenges c join staff st on st.id = c.staff_id
		where c.token_hash=$1 and c.used_at is null and c.expires_at > now()`, hashToken(in.Challenge)).Scan(&id, &staffID, &email, &name, &roleKey, &secret, &status)
	if err != nil || status != "active" {
		writeErr(w, 401, "challenge is invalid or expired")
		return
	}
	code := strings.TrimSpace(strings.ReplaceAll(in.Code, " ", ""))
	if !verifyTOTP(secret, code, time.Now()) {
		// Try a single-use recovery code.
		var rid string
		re := s.db.QueryRow(r.Context(), `select id::text from mfa_recovery_codes where staff_id=$1 and used_at is null and code_hash=$2`, staffID, hashToken(strings.ToUpper(code)))
		if re.Scan(&rid) != nil {
			s.logSecurity(r, "mfa_failed", "high", email, "Invalid MFA code", "staff", staffID, staffID)
			writeErr(w, 401, "invalid MFA code")
			return
		}
		_, _ = s.db.Exec(r.Context(), `update mfa_recovery_codes set used_at=now() where id=$1`, rid)
	}
	if _, err := s.db.Exec(r.Context(), `update mfa_challenges set used_at=now() where id=$1`, id); err != nil {
		writeErr(w, 500, "could not complete MFA")
		return
	}
	s.createSession(w, r, staffID, email, name, roleKey, true, "mfa")
}

func (s *Server) createSession(w http.ResponseWriter, r *http.Request, id, email, name, roleKey string, mfa bool, method string) {
	token := randToken(32)
	expires := time.Now().Add(8 * time.Hour)
	_, err := s.db.Exec(r.Context(), `insert into sessions (staff_id, token_hash, expires_at, ip, user_agent, mfa_verified) values ($1,$2,$3,$4,$5,$6)`,
		id, hashToken(token), expires, ipOf(r), r.UserAgent(), mfa)
	if err != nil {
		writeErr(w, 500, "could not create session")
		return
	}
	_, _ = s.db.Exec(r.Context(), `update staff set last_login_at=now() where id=$1`, id)
	tx, _ := s.db.Begin(r.Context())
	if tx != nil {
		_ = s.logAudit(r.Context(), tx, &authCtx{Staff: Staff{ID: id, Email: email, Name: name}, IP: ipOf(r)}, "auth.login", "staff", id, "success", map[string]any{"method": method})
		_ = tx.Commit(r.Context())
	}
	s.logSecurity(r, "login_success", "low", email, "Staff signed in with "+method, "staff", id, id)
	perms, _ := s.effectivePermissions(r.Context(), id, roleKey)
	var st Staff
	_ = s.db.QueryRow(r.Context(), `select id::text, email, name, role_key, status, title, employment_type, phone, location, mfa_enabled, created_at::text, updated_at::text from staff where id=$1`, id).
		Scan(&st.ID, &st.Email, &st.Name, &st.RoleKey, &st.Status, &st.Title, &st.EmploymentType, &st.Phone, &st.Location, &st.MFAEnabled, &st.CreatedAt, &st.UpdatedAt)
	st.RoleName = ""
	_ = s.db.QueryRow(r.Context(), `select name from roles where key=$1`, roleKey).Scan(&st.RoleName)
	permList := make([]string, 0, len(perms))
	for k := range perms {
		permList = append(permList, k)
	}
	writeJSON(w, 200, map[string]any{"token": token, "expires_at": expires.UTC().Format(time.RFC3339), "staff": st, "permissions": permList, "mfa_required": false})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	_, _ = s.db.Exec(r.Context(), `update sessions set revoked_at=now() where token_hash=$1`, hashToken(a.Token))
	s.audit(a, r, "auth.logout", "staff", a.Staff.ID, "success", nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	perms := make([]string, 0, len(a.Perms))
	for k := range a.Perms {
		perms = append(perms, k)
	}
	writeJSON(w, 200, map[string]any{"staff": a.Staff, "permissions": perms})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if len(in.New) < 12 {
		writeErr(w, 400, "new password must be at least 12 characters")
		return
	}
	var hash string
	if err := s.db.QueryRow(r.Context(), `select coalesce(password_hash,'') from staff where id=$1`, a.Staff.ID).Scan(&hash); err != nil {
		writeErr(w, 500, "could not load account")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Current)) != nil {
		s.logSecurity(r, "password_change_failed", "medium", a.Staff.Email, "Current password did not match", "staff", a.Staff.ID, a.Staff.ID)
		writeErr(w, 400, "current password is incorrect")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(in.New), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "could not hash password")
		return
	}
	_, err = s.db.Exec(r.Context(), `update staff set password_hash=$1, updated_at=now() where id=$2`, string(newHash), a.Staff.ID)
	if err != nil {
		writeErr(w, 500, "could not update password")
		return
	}
	_, _ = s.db.Exec(r.Context(), `update sessions set revoked_at=now() where staff_id=$1 and token_hash <> $2 and revoked_at is null`, a.Staff.ID, hashToken(a.Token))
	s.audit(a, r, "auth.password_change", "staff", a.Staff.ID, "success", nil)
	s.logSecurity(r, "password_changed", "low", a.Staff.Email, "Password changed", "staff", a.Staff.ID, a.Staff.ID)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func generateTOTPSecret() string {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

func totpCode(secret string, t time.Time) string {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		return ""
	}
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(t.Unix()/30))
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := (int(sum[off]&0x7f) << 24) | (int(sum[off+1]) << 16) | (int(sum[off+2]) << 8) | int(sum[off+3])
	return fmt.Sprintf("%06d", v%1000000)
}

func verifyTOTP(secret, code string, t time.Time) bool {
	if secret == "" || len(code) != 6 {
		return false
	}
	for _, d := range []int{-1, 0, 1} {
		want := totpCode(secret, t.Add(time.Duration(d)*30*time.Second))
		if want != "" && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

func (s *Server) handleMFASetup(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	var enabled bool
	_ = s.db.QueryRow(r.Context(), `select mfa_enabled from staff where id=$1`, a.Staff.ID).Scan(&enabled)
	if enabled {
		writeErr(w, 409, "MFA is already enabled")
		return
	}
	secret := generateTOTPSecret()
	_, err := s.db.Exec(r.Context(), `update staff set totp_secret=$1, updated_at=now() where id=$2`, secret, a.Staff.ID)
	if err != nil {
		writeErr(w, 500, "could not start MFA setup")
		return
	}
	issuer := url.QueryEscape("Xen Admin")
	label := url.QueryEscape(a.Staff.Email)
	uri := fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30", issuer, label, secret, issuer)
	s.logSecurity(r, "mfa_setup_started", "low", a.Staff.Email, "MFA setup started", "staff", a.Staff.ID, a.Staff.ID)
	writeJSON(w, 200, map[string]any{"secret": secret, "otpauth_uri": uri})
}

func (s *Server) handleMFAEnable(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	var in struct {
		Code string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	var secret string
	_ = s.db.QueryRow(r.Context(), `select totp_secret from staff where id=$1`, a.Staff.ID).Scan(&secret)
	if !verifyTOTP(secret, strings.TrimSpace(in.Code), time.Now()) {
		writeErr(w, 400, "invalid authenticator code")
		return
	}
	recovery := make([]string, 8)
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	if _, err := tx.Exec(r.Context(), `update staff set mfa_enabled=true, updated_at=now() where id=$1`, a.Staff.ID); err != nil {
		writeErr(w, 500, "could not enable MFA")
		return
	}
	_, _ = tx.Exec(r.Context(), `delete from mfa_recovery_codes where staff_id=$1`, a.Staff.ID)
	for i := range recovery {
		code := strings.ToUpper(randToken(5))
		recovery[i] = code
		if _, err := tx.Exec(r.Context(), `insert into mfa_recovery_codes (staff_id, code_hash) values ($1,$2)`, a.Staff.ID, hashToken(code)); err != nil {
			writeErr(w, 500, "could not create recovery codes")
			return
		}
	}
	if err := s.logAudit(r.Context(), tx, a, "auth.mfa_enable", "staff", a.Staff.ID, "success", nil); err != nil {
		writeErr(w, 500, "could not audit")
		return
	}
	s.securityEvent(r.Context(), tx, "mfa_enabled", "medium", a.Staff.Email, "MFA enabled", "staff", a.Staff.ID, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not enable MFA")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "recovery_codes": recovery})
}

func (s *Server) handleMFADisable(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	var in struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	var hash, secret string
	if err := s.db.QueryRow(r.Context(), `select coalesce(password_hash,''), totp_secret from staff where id=$1`, a.Staff.ID).Scan(&hash, &secret); err != nil {
		writeErr(w, 500, "could not load account")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		writeErr(w, 400, "password is incorrect")
		return
	}
	if !verifyTOTP(secret, strings.TrimSpace(in.Code), time.Now()) {
		writeErr(w, 400, "invalid authenticator code")
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	_, _ = tx.Exec(r.Context(), `update staff set mfa_enabled=false, totp_secret='', updated_at=now() where id=$1`, a.Staff.ID)
	_, _ = tx.Exec(r.Context(), `delete from mfa_recovery_codes where staff_id=$1`, a.Staff.ID)
	if err := s.logAudit(r.Context(), tx, a, "auth.mfa_disable", "staff", a.Staff.ID, "success", nil); err != nil {
		writeErr(w, 500, "could not audit")
		return
	}
	s.securityEvent(r.Context(), tx, "mfa_disabled", "high", a.Staff.Email, "MFA disabled", "staff", a.Staff.ID, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not disable MFA")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) hashPassword(pw string) (string, error) {
	if len(pw) < 12 {
		return "", errors.New("password must be at least 12 characters")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func isUniqueErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "duplicate key")
}

var errNotFound = pgx.ErrNoRows
