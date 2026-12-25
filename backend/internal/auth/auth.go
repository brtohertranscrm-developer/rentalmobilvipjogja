package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
	"rentalmobilvipjogja/backend/internal/models"
)

const SessionCookieName = "agni_admin_session"

type contextKey string

const sessionCtxKey contextKey = "admin_session"

func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type Manager struct {
	db            *sql.DB
	cookieSecure  bool
	sessionTTLHrs int
}

func NewManager(db *sql.DB, cookieSecure bool, sessionTTLHrs int) *Manager {
	if sessionTTLHrs <= 0 {
		sessionTTLHrs = 24 * 7
	}
	return &Manager{
		db:            db,
		cookieSecure:  cookieSecure,
		sessionTTLHrs: sessionTTLHrs,
	}
}

func (m *Manager) CreateSession(ctx context.Context, userID int) (*models.Session, error) {
	sid, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	csrf, err := randomHex(24)
	if err != nil {
		return nil, err
	}
	expires := time.Now().UTC().Add(time.Duration(m.sessionTTLHrs) * time.Hour).Format(time.RFC3339)

	_, err = m.db.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, csrf_token, expires_at) VALUES (?, ?, ?, ?)`,
		sid, userID, csrf, expires,
	)
	if err != nil {
		return nil, err
	}
	return &models.Session{ID: sid, UserID: userID, CSRFToken: csrf, ExpiresAt: expires}, nil
}

func (m *Manager) DeleteSession(ctx context.Context, sid string) error {
	_, err := m.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, sid)
	return err
}

func (m *Manager) PurgeExpired(ctx context.Context) {
	_, _ = m.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, time.Now().UTC().Format(time.RFC3339))
}

func (m *Manager) GetSession(ctx context.Context, sid string) (*models.Session, error) {
	if sid == "" {
		return nil, errors.New("empty session")
	}
	var s models.Session
	err := m.db.QueryRowContext(ctx, `
		SELECT s.id, s.user_id, s.csrf_token, s.expires_at,
		       u.id, u.email, u.name, u.role, u.created_at
		FROM sessions s
		JOIN admin_users u ON u.id = s.user_id
		WHERE s.id = ?
	`, sid).Scan(
		&s.ID, &s.UserID, &s.CSRFToken, &s.ExpiresAt,
		&s.User.ID, &s.User.Email, &s.User.Name, &s.User.Role, &s.User.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	exp, err := time.Parse(time.RFC3339, s.ExpiresAt)
	if err != nil || time.Now().UTC().After(exp) {
		_ = m.DeleteSession(ctx, sid)
		return nil, errors.New("session expired")
	}
	return &s, nil
}

func (m *Manager) SetCookie(w http.ResponseWriter, sid string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   m.sessionTTLHrs * 3600,
	})
}

func (m *Manager) ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (m *Manager) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(SessionCookieName)
		if err != nil || c.Value == "" {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		sess, err := m.GetSession(r.Context(), c.Value)
		if err != nil {
			m.ClearCookie(w)
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), sessionCtxKey, sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func SessionFromContext(ctx context.Context) *models.Session {
	if s, ok := ctx.Value(sessionCtxKey).(*models.Session); ok {
		return s
	}
	return nil
}

func VerifyCSRF(r *http.Request, sess *models.Session) bool {
	if sess == nil || sess.CSRFToken == "" {
		return false
	}
	token := r.Header.Get("X-CSRF-Token")
	if token == "" {
		token = r.FormValue("csrf_token")
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(sess.CSRFToken)) == 1
}
