package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/auth"
	db "github.com/bol-platform/backend/internal/db/sqlc"
)

const (
	loginChallengeTTL         = 10 * time.Minute
	loginChallengeMaxAttempts = 5
	recoveryCodeCount         = 8
	recoveryCodeAlphabet      = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

var (
	ErrLoginCodeInvalid   = errors.New("service: invalid login code")
	ErrLoginCodeExpired   = errors.New("service: login code expired")
	ErrLoginCodeLocked    = errors.New("service: too many incorrect login codes")
	ErrTOTPAlreadyEnabled = errors.New("service: two-factor authentication is already enabled")
	ErrTOTPNotConfigured  = errors.New("service: two-factor authentication is not set up")
	ErrTOTPUnavailable    = errors.New("service: two-factor authentication is only available to provider accounts")
	ErrLoginCodeCooldown  = errors.New("service: login code was sent too recently")
	ErrLoginCodeResend    = errors.New("service: this login challenge cannot be resent")
)

// LoginChallenge is the second step of a provider sign-in. The client returns
// the ID with the code from the email or authenticator app.
type LoginChallenge struct {
	ID      uuid.UUID
	Method  string
	DevCode string
}

// ProviderTwoFactorRequired reports whether sign-in for this user must finish
// with an emailed code or authenticator code.
func (s *Service) ProviderTwoFactorRequired(ctx context.Context, userID uuid.UUID) (bool, error) {
	provider, err := s.isProviderUser(ctx, userID)
	if err != nil || !provider {
		return false, err
	}
	return s.providerLoginOTPEnabled(ctx)
}

// providerLoginOTPEnabled reports whether the platform asks providers to enter
// a login code. It defaults to true when the settings row is missing.
func (s *Service) providerLoginOTPEnabled(ctx context.Context) (bool, error) {
	var enabled bool
	err := s.DB.QueryRow(ctx, `SELECT provider_login_otp_enabled FROM platform_settings WHERE id = true`).Scan(&enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	return enabled, err
}

// BeginLoginChallenge sends the second-factor challenge for a user whose
// password (or Google identity) was already verified.
func (s *Service) BeginLoginChallenge(ctx context.Context, user db.User, ip, ua string) (LoginChallenge, error) {
	return s.startLoginChallenge(ctx, user, ip, ua)
}

// isProviderUser reports whether the account belongs to a company, either as
// its owner or as an active team member.
func (s *Service) isProviderUser(ctx context.Context, userID uuid.UUID) (bool, error) {
	var provider bool
	err := s.DB.QueryRow(ctx, `
		SELECT u.account_type = 'company' OR EXISTS (
			SELECT 1 FROM company_members m
			WHERE m.user_id = u.id AND m.status = 'active' AND m.deleted_at IS NULL
		)
		FROM users u WHERE u.id = $1`, userID).Scan(&provider)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return provider, err
}

func (s *Service) recordLogin(ctx context.Context, user db.User, action, ip, ua string) {
	_ = s.Q.TouchLastLogin(ctx, user.ID)
	s.Audit(ctx, AuditEntry{
		ActorID:    &user.ID,
		Action:     action,
		EntityType: "user",
		EntityID:   &user.ID,
		IP:         ip,
		UserAgent:  ua,
	})
}

func (s *Service) startLoginChallenge(ctx context.Context, user db.User, ip, ua string) (LoginChallenge, error) {
	var secret string
	var enabledAt *time.Time
	if err := s.DB.QueryRow(ctx,
		`SELECT COALESCE(totp_secret, ''), totp_enabled_at FROM users WHERE id = $1`,
		user.ID).Scan(&secret, &enabledAt); err != nil {
		return LoginChallenge{}, fmt.Errorf("load two-factor settings: %w", err)
	}

	method := "email"
	code := ""
	if enabledAt != nil && secret != "" {
		method = "totp"
	} else {
		generated, err := randomDigits(6)
		if err != nil {
			return LoginChallenge{}, err
		}
		code = generated
	}

	challengeID := uuid.New()
	codeHash := ""
	if code != "" {
		codeHash = loginCodeHash(challengeID, code)
	}
	if _, err := s.DB.Exec(ctx, `
		INSERT INTO login_otp_challenges (id, user_id, method, code_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5)`,
		challengeID, user.ID, method, codeHash, time.Now().Add(loginChallengeTTL)); err != nil {
		return LoginChallenge{}, fmt.Errorf("store login challenge: %w", err)
	}

	if method == "email" {
		if err := s.Mailer.SendLoginCode(ctx, user.Email, code, int(loginChallengeTTL.Minutes())); err != nil {
			s.Log.Warn("could not send login code", "error", err, "user_id", user.ID)
		}
	}

	s.Audit(ctx, AuditEntry{
		ActorID:    &user.ID,
		Action:     "auth.login_challenge",
		EntityType: "user",
		EntityID:   &user.ID,
		Metadata:   map[string]any{"method": method},
		IP:         ip,
		UserAgent:  ua,
	})

	challenge := LoginChallenge{ID: challengeID, Method: method}
	if method == "email" && s.Cfg.ExposeDevKeys {
		challenge.DevCode = code
	}
	return challenge, nil
}

// VerifyLoginCode exchanges a valid six-digit code for a session.
func (s *Service) VerifyLoginCode(ctx context.Context, challengeID uuid.UUID, code, ip, ua string) (Session, error) {
	code = strings.TrimSpace(code)

	var (
		userID    uuid.UUID
		method    string
		codeHash  string
		attempts  int
		expiresAt time.Time
		consumed  *time.Time
	)
	err := s.DB.QueryRow(ctx, `
		SELECT user_id, method, code_hash, attempts, expires_at, consumed_at
		FROM login_otp_challenges WHERE id = $1`, challengeID).Scan(
		&userID, &method, &codeHash, &attempts, &expiresAt, &consumed)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrLoginCodeInvalid
	}
	if err != nil {
		return Session{}, fmt.Errorf("load login challenge: %w", err)
	}
	if consumed != nil || time.Now().After(expiresAt) {
		return Session{}, ErrLoginCodeExpired
	}
	if attempts >= loginChallengeMaxAttempts {
		return Session{}, ErrLoginCodeLocked
	}

	var valid bool
	switch method {
	case "totp":
		var secret string
		if err := s.DB.QueryRow(ctx,
			`SELECT COALESCE(totp_secret, '') FROM users WHERE id = $1`, userID).Scan(&secret); err != nil {
			return Session{}, fmt.Errorf("load totp secret: %w", err)
		}
		valid = auth.ValidateTOTP(secret, code, time.Now())
		if !valid {
			// A recovery code replaces the authenticator code for one sign-in.
			valid = s.consumeRecoveryCode(ctx, userID, code)
		}
	case "email":
		valid = subtle.ConstantTimeCompare([]byte(codeHash), []byte(loginCodeHash(challengeID, code))) == 1
	}
	if !valid {
		_, _ = s.DB.Exec(ctx,
			`UPDATE login_otp_challenges SET attempts = attempts + 1 WHERE id = $1`, challengeID)
		return Session{}, ErrLoginCodeInvalid
	}

	tag, err := s.DB.Exec(ctx,
		`UPDATE login_otp_challenges SET consumed_at = now() WHERE id = $1 AND consumed_at IS NULL`,
		challengeID)
	if err != nil {
		return Session{}, fmt.Errorf("consume login challenge: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return Session{}, ErrLoginCodeExpired
	}

	user, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		return Session{}, fmt.Errorf("load login user: %w", err)
	}
	if user.Status != "active" || user.DeletedAt != nil {
		return Session{}, ErrUserSuspended
	}

	s.recordLogin(ctx, user, "auth.login", ip, ua)
	return s.startSession(ctx, user, uuid.Nil, ip, ua)
}

func loginCodeHash(challengeID uuid.UUID, code string) string {
	sum := sha256.Sum256([]byte(challengeID.String() + ":" + strings.TrimSpace(code)))
	return hex.EncodeToString(sum[:])
}

func randomDigits(n int) (string, error) {
	var out strings.Builder
	for i := 0; i < n; i++ {
		digit, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		out.WriteByte(byte('0' + digit.Int64()))
	}
	return out.String(), nil
}

// ResendLoginCode emails a fresh code for an open sign-in challenge and
// replaces the old code. Authenticator challenges cannot be resent.
func (s *Service) ResendLoginCode(ctx context.Context, challengeID uuid.UUID, ip, ua string) (LoginChallenge, error) {
	var (
		userID    uuid.UUID
		method    string
		consumed  *time.Time
		createdAt time.Time
	)
	err := s.DB.QueryRow(ctx, `
		SELECT user_id, method, consumed_at, created_at
		FROM login_otp_challenges WHERE id = $1`, challengeID).Scan(
		&userID, &method, &consumed, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return LoginChallenge{}, ErrLoginCodeExpired
	}
	if err != nil {
		return LoginChallenge{}, fmt.Errorf("load login challenge: %w", err)
	}
	if consumed != nil || time.Since(createdAt) > 30*time.Minute {
		return LoginChallenge{}, ErrLoginCodeExpired
	}
	if method != "email" {
		return LoginChallenge{}, ErrLoginCodeResend
	}
	if time.Since(createdAt) < time.Minute {
		return LoginChallenge{}, ErrLoginCodeCooldown
	}

	user, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		return LoginChallenge{}, fmt.Errorf("load login user: %w", err)
	}
	if user.Status != "active" || user.DeletedAt != nil {
		return LoginChallenge{}, ErrUserSuspended
	}

	challenge, err := s.startLoginChallenge(ctx, user, ip, ua)
	if err != nil {
		return LoginChallenge{}, err
	}
	// The previous code stops working once the new one is on its way.
	_, _ = s.DB.Exec(ctx,
		`UPDATE login_otp_challenges SET consumed_at = now() WHERE id = $1 AND consumed_at IS NULL`,
		challengeID)
	return challenge, nil
}

// TwoFactorStatus describes the signed-in user's authenticator state.
func (s *Service) TwoFactorStatus(ctx context.Context, userID uuid.UUID) (enabled, pending, dismissed bool, recoveryCodes int, err error) {
	var (
		secret      string
		enabledAt   *time.Time
		dismissedAt *time.Time
		remaining   int
	)
	err = s.DB.QueryRow(ctx, `
		SELECT COALESCE(totp_secret, ''), totp_enabled_at, two_factor_prompt_dismissed_at,
		       (SELECT count(*) FROM user_recovery_codes r
		        WHERE r.user_id = u.id AND r.used_at IS NULL)
		FROM users u WHERE u.id = $1`, userID).Scan(&secret, &enabledAt, &dismissedAt, &remaining)
	if err != nil {
		return false, false, false, 0, err
	}
	return enabledAt != nil, secret != "" && enabledAt == nil, dismissedAt != nil, remaining, nil
}

// StartTOTPSetup creates a pending authenticator secret and returns it with
// the otpauth URI for the QR code. It only takes effect after EnableTOTP.
func (s *Service) StartTOTPSetup(ctx context.Context, userID uuid.UUID) (string, string, error) {
	provider, err := s.isProviderUser(ctx, userID)
	if err != nil {
		return "", "", err
	}
	if !provider {
		return "", "", ErrTOTPUnavailable
	}

	user, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		return "", "", err
	}
	var enabledAt *time.Time
	if err := s.DB.QueryRow(ctx, `SELECT totp_enabled_at FROM users WHERE id = $1`, userID).Scan(&enabledAt); err != nil {
		return "", "", err
	}
	if enabledAt != nil {
		return "", "", ErrTOTPAlreadyEnabled
	}

	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		return "", "", err
	}
	if _, err := s.DB.Exec(ctx, `UPDATE users SET totp_secret = $2 WHERE id = $1`, userID, secret); err != nil {
		return "", "", fmt.Errorf("store totp secret: %w", err)
	}
	return secret, auth.TOTPURL(secret, user.Email, "BOL"), nil
}

// EnableTOTP confirms the authenticator is working before it gates sign-in and
// returns the one-time recovery codes, which are only ever shown once.
func (s *Service) EnableTOTP(ctx context.Context, userID uuid.UUID, code string) ([]string, error) {
	var (
		secret    string
		enabledAt *time.Time
	)
	if err := s.DB.QueryRow(ctx,
		`SELECT COALESCE(totp_secret, ''), totp_enabled_at FROM users WHERE id = $1`,
		userID).Scan(&secret, &enabledAt); err != nil {
		return nil, err
	}
	if secret == "" {
		return nil, ErrTOTPNotConfigured
	}
	if enabledAt != nil {
		return nil, ErrTOTPAlreadyEnabled
	}
	if !auth.ValidateTOTP(secret, code, time.Now()) {
		return nil, ErrLoginCodeInvalid
	}

	if _, err := s.DB.Exec(ctx, `
		UPDATE users SET totp_enabled_at = now(), two_factor_prompt_dismissed_at = NULL
		WHERE id = $1`, userID); err != nil {
		return nil, fmt.Errorf("enable totp: %w", err)
	}
	codes, err := s.replaceRecoveryCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	s.Audit(ctx, AuditEntry{
		ActorID: &userID, Action: "auth.totp_enabled", EntityType: "user", EntityID: &userID,
	})
	return codes, nil
}

// RegenerateRecoveryCodes replaces the one-time codes after checking the
// password, and returns the new set once.
func (s *Service) RegenerateRecoveryCodes(ctx context.Context, userID uuid.UUID, password string) ([]string, error) {
	var enabledAt *time.Time
	if err := s.DB.QueryRow(ctx, `SELECT totp_enabled_at FROM users WHERE id = $1`, userID).Scan(&enabledAt); err != nil {
		return nil, err
	}
	if enabledAt == nil {
		return nil, ErrTOTPNotConfigured
	}

	user, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	valid, err := auth.VerifyPassword(user.PasswordHash, password)
	if err != nil || !valid {
		return nil, ErrInvalidCredentials
	}

	codes, err := s.replaceRecoveryCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	s.Audit(ctx, AuditEntry{
		ActorID: &userID, Action: "auth.recovery_codes_regenerated", EntityType: "user", EntityID: &userID,
	})
	return codes, nil
}

func generateRecoveryCodes() ([]string, error) {
	codes := make([]string, 0, recoveryCodeCount)
	for i := 0; i < recoveryCodeCount; i++ {
		var raw strings.Builder
		for j := 0; j < 8; j++ {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(recoveryCodeAlphabet))))
			if err != nil {
				return nil, err
			}
			raw.WriteByte(recoveryCodeAlphabet[n.Int64()])
		}
		text := raw.String()
		codes = append(codes, text[:4]+"-"+text[4:])
	}
	return codes, nil
}

func normalizeRecoveryCode(code string) string {
	replacer := strings.NewReplacer("-", "", " ", "", "\t", "")
	return strings.ToUpper(replacer.Replace(strings.TrimSpace(code)))
}

func recoveryCodeHash(code string) string {
	sum := sha256.Sum256([]byte(normalizeRecoveryCode(code)))
	return hex.EncodeToString(sum[:])
}

// replaceRecoveryCodes swaps the user's codes for a fresh set.
func (s *Service) replaceRecoveryCodes(ctx context.Context, userID uuid.UUID) ([]string, error) {
	codes, err := generateRecoveryCodes()
	if err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM user_recovery_codes WHERE user_id = $1`, userID); err != nil {
			return err
		}
		for _, code := range codes {
			if _, err := tx.Exec(ctx,
				`INSERT INTO user_recovery_codes (user_id, code_hash) VALUES ($1, $2)`,
				userID, recoveryCodeHash(code)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store recovery codes: %w", err)
	}
	return codes, nil
}

// consumeRecoveryCode marks a matching unused code as used.
func (s *Service) consumeRecoveryCode(ctx context.Context, userID uuid.UUID, code string) bool {
	if len(normalizeRecoveryCode(code)) != 8 {
		return false
	}
	tag, err := s.DB.Exec(ctx, `
		UPDATE user_recovery_codes SET used_at = now()
		WHERE user_id = $1 AND code_hash = $2 AND used_at IS NULL`,
		userID, recoveryCodeHash(code))
	return err == nil && tag.RowsAffected() > 0
}

// DisableTOTP requires the account password so a borrowed session cannot turn
// off the second factor.
func (s *Service) DisableTOTP(ctx context.Context, userID uuid.UUID, password string) error {
	user, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	valid, err := auth.VerifyPassword(user.PasswordHash, password)
	if err != nil || !valid {
		return ErrInvalidCredentials
	}
	if _, err := s.DB.Exec(ctx,
		`UPDATE users SET totp_secret = NULL, totp_enabled_at = NULL WHERE id = $1`, userID); err != nil {
		return fmt.Errorf("disable totp: %w", err)
	}
	_, _ = s.DB.Exec(ctx, `DELETE FROM user_recovery_codes WHERE user_id = $1`, userID)
	s.Audit(ctx, AuditEntry{
		ActorID: &userID, Action: "auth.totp_disabled", EntityType: "user", EntityID: &userID,
	})
	return nil
}

func (s *Service) DismissTwoFactorPrompt(ctx context.Context, userID uuid.UUID) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE users SET two_factor_prompt_dismissed_at = now() WHERE id = $1`, userID)
	return err
}
