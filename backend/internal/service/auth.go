package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"hr-information-system/internal/domain"
)

type Auth struct {
	accounts IdentityRepository
	sessions SessionRepository
}

func NewAuth(accounts IdentityRepository, sessions SessionRepository) *Auth {
	return &Auth{accounts: accounts, sessions: sessions}
}

func emailAddress(input string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(input))
	v, err := mail.ParseAddress(s)
	if err != nil || v.Address != s || len(s) > 254 {
		return "", domain.Invalid
	}
	return s, nil
}

func passwordHash(p string) (string, error) {
	if len(p) < 10 || len(p) > 72 {
		return "", domain.Explain(domain.Invalid, "Введите пароль длиной от 10 до 72 байт.")
	}

	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), err
}

func token() (string, error) {
	var b [32]byte
	_, err := rand.Read(b[:])
	return hex.EncodeToString(b[:]), err
}

// Храним только отпечаток токена. Исходный токен остаётся у клиента.
func digest(token string) string {
	v := sha256.Sum256([]byte(token))
	return hex.EncodeToString(v[:])
}

func (a *Auth) Bootstrap(ctx context.Context, email, password, role string) error {
	if email == "" && password == "" {
		return nil
	}

	email, err := emailAddress(email)
	if err != nil {
		return err
	}

	hash, err := passwordHash(password)
	if err != nil {
		return err
	}
	return a.accounts.Bootstrap(ctx, email, hash, role)
}

func (a *Auth) Register(ctx context.Context, inviteToken, password string) error {
	if len(inviteToken) != 64 {
		return domain.InvalidInvitation
	}

	h, err := passwordHash(password)
	if err != nil {
		return err
	}
	return a.accounts.Register(ctx, digest(inviteToken), h)
}

func (a *Auth) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	email, err := emailAddress(email)
	if err != nil {
		return domain.User{}, "", domain.Unauthorized
	}

	u, err := a.accounts.AccountByEmail(ctx, email)
	if errors.Is(err, domain.Missing) {
		return domain.User{}, "", domain.Unauthorized
	}
	if err != nil {
		return domain.User{}, "", err
	}
	if !u.IsActive() || len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return domain.User{}, "", domain.Unauthorized
	}

	sessionToken, err := token()
	if err != nil {
		return domain.User{}, "", err
	}
	if err := a.sessions.Save(ctx, digest(sessionToken), u.ID, u.Version); err != nil {
		return domain.User{}, "", err
	}
	return u.User, sessionToken, nil
}

func (a *Auth) Current(ctx context.Context, sessionToken string) (domain.User, error) {
	id, v, err := a.sessions.Lookup(ctx, digest(sessionToken))
	if err != nil {
		return domain.User{}, err
	}

	u, err := a.accounts.AccountByID(ctx, id)
	// Смена пароля, роли или статуса увеличивает версию аккаунта и отзывает старые сессии.
	if errors.Is(err, domain.Missing) || err == nil && (!u.IsActive() || v != u.Version) {
		return domain.User{}, domain.Unauthorized
	}
	if err != nil {
		return domain.User{}, err
	}
	return u.User, nil
}

func (a *Auth) Logout(ctx context.Context, sessionToken string) error {
	return a.sessions.Remove(ctx, digest(sessionToken))
}

func (a *Auth) ChangePassword(ctx context.Context, userID int64, old, new string) error {
	account, err := a.accounts.AccountByID(ctx, userID)
	if err != nil {
		return err
	}
	if len(old) > 72 || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(old)) != nil {
		return domain.Unauthorized
	}

	hash, err := passwordHash(new)
	if err != nil {
		return err
	}
	return a.accounts.Password(ctx, account.ID, account.PasswordHash, hash)
}
