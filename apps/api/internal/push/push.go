// Package push sends Firebase Cloud Messaging (FCM) notifications to Android
// phones. It uses the FCM HTTP v1 API with a Google service account JSON in
// XEEM_FCM_SERVICE_ACCOUNT. When that variable is empty, push is off: sends
// return ErrNotConfigured and the API keeps working.
package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/db"
	"xeem/api/internal/gservice"
)

// ErrNotConfigured means XEEM_FCM_SERVICE_ACCOUNT is not set.
var ErrNotConfigured = errors.New("push is not configured (XEEM_FCM_SERVICE_ACCOUNT is empty)")

// Service stores device tokens and sends push messages.
type Service struct {
	Store *db.Store
	// HTTPClient is injectable for tests; default has a short timeout.
	HTTPClient *http.Client
	// Now is injectable for tests.
	Now func() time.Time
}

func (s *Service) client() *http.Client {
	if s.HTTPClient != nil {
		return s.HTTPClient
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Register stores or refreshes a device token for a user.
func (s *Service) Register(ctx context.Context, tenantID, userID, token, platform string) error {
	token = strings.TrimSpace(token)
	if len(token) < 20 || len(token) > 4096 || strings.ContainsAny(token, " \r\n\t") {
		return errors.New("device token is not valid")
	}
	if platform == "" {
		platform = "android"
	}
	if platform != "android" && platform != "ios" {
		return errors.New("platform must be android or ios")
	}
	return s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into device_tokens (tenant_id, user_id, token, platform, last_seen_at)
			values ($1,$2,$3,$4,now())
			on conflict (tenant_id, token) do update set
			  user_id=excluded.user_id, platform=excluded.platform, last_seen_at=now()`,
			tenantID, userID, token, platform)
		return err
	})
}

// Unregister removes one device token of a user.
func (s *Service) Unregister(ctx context.Context, tenantID, userID, token string) error {
	return s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `delete from device_tokens where tenant_id=$1 and user_id=$2 and token=$3`, tenantID, userID, token)
		return err
	})
}

// TokensForUser returns the registered tokens of one user in a tenant.
func (s *Service) TokensForUser(ctx context.Context, tenantID, userID string) ([]string, error) {
	var out []string
	err := s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select token from device_tokens where tenant_id=$1 and user_id=$2 order by last_seen_at desc`, tenantID, userID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t string
			if err := rows.Scan(&t); err != nil {
				return err
			}
			out = append(out, t)
		}
		return rows.Err()
	})
	return out, err
}

// NotifyUser sends a notification to every device of one user. It never
// returns an error to the caller's main job when push is off or fails; the
// in-app notification is the source of truth. Returns the number sent.
func (s *Service) NotifyUser(ctx context.Context, tenantID, userID, title, body string) int {
	if strings.TrimSpace(os.Getenv("XEEM_FCM_SERVICE_ACCOUNT")) == "" {
		return 0
	}
	tokens, err := s.TokensForUser(ctx, tenantID, userID)
	if err != nil || len(tokens) == 0 {
		return 0
	}
	n := 0
	for _, t := range tokens {
		if err := s.Send(ctx, t, title, body, map[string]string{"tenant_id": tenantID}); err == nil {
			n++
		}
	}
	return n
}

// FCMMessage builds the FCM HTTP v1 message body for one token. Pure.
func FCMMessage(token, title, body string, data map[string]string) ([]byte, error) {
	msg := map[string]any{
		"message": map[string]any{
			"token": token,
			"notification": map[string]string{
				"title": title, "body": body,
			},
			"android": map[string]any{
				"priority": "HIGH",
				"notification": map[string]string{
					"channel_id": "xeem_default",
				},
			},
		},
	}
	if len(data) > 0 {
		msg["message"].(map[string]any)["data"] = data
	}
	return json.Marshal(msg)
}

// AccessToken exchanges the service account JWT for a short-lived OAuth token
// for the Firebase Messaging scope.
func AccessToken(ctx context.Context, client *http.Client, saJSON string, now time.Time) (string, string, error) {
	sa, err := gservice.ParseServiceAccount(saJSON)
	if err != nil {
		return "", "", err
	}
	var proj struct {
		ProjectID string `json:"project_id"`
	}
	_ = json.Unmarshal([]byte(saJSON), &proj)
	if proj.ProjectID == "" {
		return "", "", errors.New("service account JSON has no project_id")
	}
	const scope = "https://www.googleapis.com/auth/firebase.messaging"
	tokenURI := sa.TokenURI
	if tokenURI == "" {
		tokenURI = "https://oauth2.googleapis.com/token"
	}
	jwt, err := gservice.BuildJWT(sa, "", scope, tokenURI, now)
	if err != nil {
		return "", "", err
	}
	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", jwt)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("FCM token request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("FCM token endpoint returned HTTP %d", resp.StatusCode)
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(raw, &tok); err != nil || tok.AccessToken == "" {
		return "", "", errors.New("FCM token response has no access_token")
	}
	return tok.AccessToken, proj.ProjectID, nil
}

// Send delivers one message to one device token with FCM HTTP v1.
func (s *Service) Send(ctx context.Context, token, title, body string, data map[string]string) error {
	saJSON := strings.TrimSpace(os.Getenv("XEEM_FCM_SERVICE_ACCOUNT"))
	if saJSON == "" {
		return ErrNotConfigured
	}
	access, projectID, err := AccessToken(ctx, s.client(), saJSON, s.now())
	if err != nil {
		return err
	}
	payload, err := FCMMessage(token, title, body, data)
	if err != nil {
		return err
	}
	endpoint := "https://fcm.googleapis.com/v1/projects/" + url.PathEscape(projectID) + "/messages:send"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client().Do(req)
	if err != nil {
		return fmt.Errorf("FCM send failed: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("FCM returned HTTP %d", resp.StatusCode)
	}
	return nil
}
