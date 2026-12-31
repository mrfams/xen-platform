package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type ctxKey int

const (
	keyRequestID ctxKey = iota
	keyTenantID
	keyUserID
	keyRole
	keyActorType
	keyScopes
	keyPermissions
	keyRoleRank
	keyGranular
	keySessionHash
)

// WithRequestID stores the request ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

// RequestID returns the request ID, if any.
func RequestID(ctx context.Context) string {
	if v, ok := ctx.Value(keyRequestID).(string); ok {
		return v
	}
	return ""
}

// WithAuth stores the verified identity.
func WithAuth(ctx context.Context, tenantID, userID, role, actorType string) context.Context {
	ctx = context.WithValue(ctx, keyTenantID, tenantID)
	ctx = context.WithValue(ctx, keyUserID, userID)
	ctx = context.WithValue(ctx, keyRole, role)
	return context.WithValue(ctx, keyActorType, actorType)
}

// WithAuthScopes also stores API-key scopes (nil = session, unrestricted).
func WithAuthScopes(ctx context.Context, tenantID, userID, role, actorType string, scopes []string) context.Context {
	ctx = WithAuth(ctx, tenantID, userID, role, actorType)
	return context.WithValue(ctx, keyScopes, scopes)
}

// WithPermissions stores the caller's effective permissions, role rank, and
// whether a route-level permission check already ran.
func WithPermissions(ctx context.Context, perms []string, rank int, granular bool) context.Context {
	set := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		set[p] = struct{}{}
	}
	ctx = context.WithValue(ctx, keyPermissions, set)
	ctx = context.WithValue(ctx, keyRoleRank, rank)
	return context.WithValue(ctx, keyGranular, granular)
}

// WithGranular marks that a route-level permission check already decided access.
func WithGranular(ctx context.Context, granular bool) context.Context {
	return context.WithValue(ctx, keyGranular, granular)
}

// WithSessionHash stores the verified bearer token hash (sessions only).
func WithSessionHash(ctx context.Context, hash string) context.Context {
	return context.WithValue(ctx, keySessionHash, hash)
}

// SessionHash returns the verified bearer token hash, or empty for API keys.
func SessionHash(ctx context.Context) string {
	if v, ok := ctx.Value(keySessionHash).(string); ok {
		return v
	}
	return ""
}

// Permissions returns the caller's effective permission keys.
func Permissions(ctx context.Context) []string {
	if v, ok := ctx.Value(keyPermissions).(map[string]struct{}); ok {
		out := make([]string, 0, len(v))
		for p := range v {
			out = append(out, p)
		}
		return out
	}
	return []string{}
}

// IsGranular reports whether the middleware loaded the caller's effective
// permission set. When true, role rank must not be used as a fallback.
func IsGranular(ctx context.Context) bool {
	v, _ := ctx.Value(keyGranular).(bool)
	return v
}

// HasPermission reports whether the caller's effective permission set includes p.
// The owner always has every permission. When no permission set is loaded
// (internal tests and direct service calls), fall back to the role rank.
func HasPermission(ctx context.Context, p string) bool {
	if Role(ctx) == "owner" {
		return true
	}
	if v, ok := ctx.Value(keyPermissions).(map[string]struct{}); ok {
		_, exists := v[p]
		return exists
	}
	if v, ok := ctx.Value(keyGranular).(bool); ok && v {
		return false
	}
	return true
}

// RequirePermission returns 403 when the caller lacks the permission.
func RequirePermission(ctx context.Context, p string) error {
	if !HasPermission(ctx, p) {
		return Forbidden("you do not have permission to do that")
	}
	return nil
}

// RoleRank returns the stored rank when loaded, else the built-in default.
func RoleRank(ctx context.Context) int {
	if v, ok := ctx.Value(keyRoleRank).(int); ok {
		return v
	}
	return roleRank(Role(ctx))
}

// APIScopes returns stored scopes, or nil when the caller is a session
// (no key scopes). A non-nil empty slice means a key with no scopes.
func APIScopes(ctx context.Context) []string {
	if v, ok := ctx.Value(keyScopes).([]string); ok {
		return v
	}
	return nil
}

// HasScope reports whether the caller may act under scope.
// Sessions (nil scopes) may do everything. A key may do what its
// scopes say: "read" allows reads, "write" allows writes, "admin"
// allows both. An empty but non-nil scope list (legacy keys) allows
// everything, so existing keys keep working.
func HasScope(ctx context.Context, scope string) bool {
	scopes := APIScopes(ctx)
	if scopes == nil || len(scopes) == 0 {
		return true
	}
	for _, s := range scopes {
		if s == scope || s == "admin" {
			return true
		}
		if scope == "read" && s == "write" {
			// write implies read, so dashboards still work.
			return true
		}
	}
	return false
}

// RequireScope returns an error when the caller's key lacks scope.
func RequireScope(ctx context.Context, scope string) error {
	if !HasScope(ctx, scope) {
		return Forbidden("api key lacks " + scope + " scope")
	}
	return nil
}

// TenantID returns the tenant from the verified session. Never from a header.
func TenantID(ctx context.Context) string {
	if v, ok := ctx.Value(keyTenantID).(string); ok {
		return v
	}
	return ""
}

// UserID returns the verified user ID.
func UserID(ctx context.Context) string {
	if v, ok := ctx.Value(keyUserID).(string); ok {
		return v
	}
	return ""
}

// Role returns the verified role.
func Role(ctx context.Context) string {
	if v, ok := ctx.Value(keyRole).(string); ok {
		return v
	}
	return ""
}

// ActorType returns "user", "agent", or "system".
func ActorType(ctx context.Context) string {
	if v, ok := ctx.Value(keyActorType).(string); ok {
		return v
	}
	return "user"
}

// NewRequestID makes a random request ID.
func NewRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "req-unknown"
	}
	return "req-" + hex.EncodeToString(b)
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *Error) Error() string { return e.Message }

func BadRequest(msg string) *Error   { return &Error{Code: "bad_request", Message: msg, Status: 400} }
func Unauthorized(msg string) *Error { return &Error{Code: "unauthorized", Message: msg, Status: 401} }
func Forbidden(msg string) *Error    { return &Error{Code: "forbidden", Message: msg, Status: 403} }
func NotFound(msg string) *Error     { return &Error{Code: "not_found", Message: msg, Status: 404} }
func Conflict(msg string) *Error     { return &Error{Code: "conflict", Message: msg, Status: 409} }
func Unprocessable(msg string) *Error {
	return &Error{Code: "unprocessable", Message: msg, Status: 422}
}
func Internal(msg string) *Error { return &Error{Code: "internal", Message: msg, Status: 500} }

// WriteError writes a structured error. It never leaks a stack trace.
func WriteError(w http.ResponseWriter, err error) {
	var e *Error
	if errors.As(err, &e) {
		writeBody(w, e.Status, map[string]any{
			"error": map[string]string{"code": e.Code, "message": e.Message},
		})
		return
	}
	writeBody(w, 500, map[string]any{
		"error": map[string]string{"code": "internal", "message": "internal error"},
	})
	slog.Error("internal error", "err", err)
}

// WriteJSON writes a success body.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	writeBody(w, status, v)
}

func writeBody(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// DecodeJSON reads a JSON body with a hard size limit.
func DecodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20) // 1 MiB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return BadRequest("invalid JSON body")
	}
	return nil
}

func roleRank(role string) int {
	return map[string]int{"external": 0, "viewer": 1, "employee": 2, "member": 2, "manager": 3, "admin": 4, "owner": 5}[role]
}

// HasRole checks a role at or above the required rank.
func HasRole(role, need string) bool {
	return roleRank(role) >= roleRank(need)
}

// RequireRole returns an error if the role is too low. When the middleware
// already checked a granular route permission, roles do not block the caller.
func RequireRole(ctx context.Context, need string) error {
	if v, ok := ctx.Value(keyGranular).(bool); ok && v {
		return nil
	}
	rank := RoleRank(ctx)
	base := map[string]int{"viewer": 1, "member": 2, "employee": 2, "manager": 3, "admin": 4, "owner": 5}
	if rank >= base[need] {
		return nil
	}
	return Forbidden("insufficient role")
}

// ParsePagination reads offset/limit with safe defaults and caps.
func ParsePagination(r *http.Request) (limit, offset int) {
	limit, offset = 50, 0
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := parseInt(v)
		if err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		n, err := parseInt(v)
		if err == nil && n >= 0 {
			offset = n
		}
	}
	return limit, offset
}

func parseInt(s string) (int, error) {
	var n int
	_, err := scanInt(s, &n)
	return n, err
}

func scanInt(s string, n *int) (int, error) {
	s = strings.TrimSpace(s)
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errors.New("not a number")
		}
	}
	v := 0
	for _, c := range s {
		v = v*10 + int(c-'0')
	}
	*n = v
	return v, nil
}

// NowUTC is a small helper for timestamps.
func NowUTC() time.Time { return time.Now().UTC() }

// LogIdentity is the per-request holder the access logger reads after the
// request finishes. The auth middleware fills it so request logs can carry
// tenant, user and actor type without changing every handler signature.
type LogIdentity struct {
	TenantID  string
	UserID    string
	ActorType string
}

type logIdentityKey struct{}

// WithLogIdentity puts a holder in the context and returns it.
func WithLogIdentity(ctx context.Context) (context.Context, *LogIdentity) {
	id := &LogIdentity{}
	return context.WithValue(ctx, logIdentityKey{}, id), id
}

// SetLogIdentity fills the holder if one is present in the context.
func SetLogIdentity(ctx context.Context, tenantID, userID, actorType string) {
	if id, ok := ctx.Value(logIdentityKey{}).(*LogIdentity); ok && id != nil {
		id.TenantID = tenantID
		id.UserID = userID
		id.ActorType = actorType
	}
}
