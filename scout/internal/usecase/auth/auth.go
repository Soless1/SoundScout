package auth

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/adapter/token"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

const (
	minPasswordLength = 12
	maxPasswordLength = 72
	maxRefreshLength  = 256
)

var loginPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{2,63}$`)

type (
	userRepository interface {
		CreateUser(ctx context.Context, login string, hash string) (entity.User, error)
		GetUserByLogin(ctx context.Context, login string) (entity.User, error)
		GetUser(ctx context.Context, id int64) (entity.User, error)
		BootstrapAdmin(ctx context.Context, login string, hash string) error
		GetLimits(ctx context.Context) (entity.SearchLimits, error)
	}

	sessionRepository interface {
		CreateSession(ctx context.Context, session entity.Session, hash string) error
		RotateSession(ctx context.Context, oldHash string, newHash string) (entity.Session, error)
		GetSessionUser(ctx context.Context, id string, userID int64) (entity.User, error)
		DeleteSession(ctx context.Context, hash string) error
		DeleteExpiredSessions(ctx context.Context) error
	}

	tokenManager interface {
		Issue(userID int64, sessionID string) (string, error)
		Verify(value string) (int64, string, error)
	}

	passwordHasher interface {
		Hash(value string) (string, error)
		Matches(hash string, value string) bool
	}
)

//go:generate mockgen -source=auth.go -destination=mocks/auth_mock.go -package=mocks

type authService struct {
	userRepository    userRepository
	sessionRepository sessionRepository
	tokenManager      tokenManager
	passwordHasher    passwordHasher
	accessLifetime    time.Duration
	refreshLifetime   time.Duration
	dummyHash         string
}

func NewAuthService(users userRepository, sessions sessionRepository, tokens tokenManager, passwords passwordHasher, accessLifetime, refreshLifetime time.Duration) (*authService, error) {
	if accessLifetime <= 0 || refreshLifetime <= accessLifetime {
		return nil, errors.New("refresh lifetime must exceed a positive access lifetime")
	}
	dummy, err := passwords.Hash(token.Random())
	if err != nil {
		return nil, err
	}
	return &authService{
		userRepository:    users,
		sessionRepository: sessions,
		tokenManager:      tokens,
		passwordHasher:    passwords,
		accessLifetime:    accessLifetime,
		refreshLifetime:   refreshLifetime,
		dummyHash:         dummy,
	}, nil
}

func (s *authService) Bootstrap(ctx context.Context, login, password string) error {
	user, err := s.userRepository.GetUser(ctx, 1)
	if err != nil || user.PasswordHash != "" {
		return err
	}
	login = strings.ToLower(strings.TrimSpace(login))
	if !validCredentials(login, password) {
		return errors.New("configure AUTH_ADMIN_LOGIN (3–64 characters) and AUTH_ADMIN_PASSWORD (12–72 bytes) for first startup")
	}
	hash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return err
	}
	return s.userRepository.BootstrapAdmin(ctx, login, hash)
}

func (s *authService) Register(ctx context.Context, login, password string) (entity.Credentials, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	if !validCredentials(login, password) {
		return entity.Credentials{}, entity.ErrInvalidInput
	}
	hash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return entity.Credentials{}, err
	}
	user, err := s.userRepository.CreateUser(ctx, login, hash)
	if err != nil {
		return entity.Credentials{}, err
	}
	return s.createSession(ctx, user)
}

func (s *authService) Login(ctx context.Context, login, password string) (entity.Credentials, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	if len(login) > 64 || len(password) > maxPasswordLength {
		return entity.Credentials{}, entity.ErrUnauthorized
	}
	user, err := s.userRepository.GetUserByLogin(ctx, login)
	if err != nil && !errors.Is(err, entity.ErrUnauthorized) {
		return entity.Credentials{}, err
	}
	hash := user.PasswordHash
	if err != nil || hash == "" {
		hash = s.dummyHash
	}
	matched := s.passwordHasher.Matches(hash, password)
	if err != nil || !matched || user.Blocked {
		return entity.Credentials{}, entity.ErrUnauthorized
	}
	return s.createSession(ctx, user)
}

func (s *authService) createSession(ctx context.Context, user entity.User) (entity.Credentials, error) {
	refresh := token.Random()
	session := entity.Session{
		ID:        token.Random(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(s.refreshLifetime),
	}
	access, err := s.tokenManager.Issue(user.ID, session.ID)
	if err != nil {
		return entity.Credentials{}, err
	}
	if err = s.sessionRepository.DeleteExpiredSessions(ctx); err != nil {
		return entity.Credentials{}, err
	}
	if err = s.sessionRepository.CreateSession(ctx, session, token.Hash(refresh)); err != nil {
		return entity.Credentials{}, err
	}
	return s.credentials(user, access, refresh, session.ExpiresAt), nil
}

func (s *authService) Refresh(ctx context.Context, value string) (entity.Credentials, error) {
	if value == "" || len(value) > maxRefreshLength {
		return entity.Credentials{}, entity.ErrUnauthorized
	}
	refresh := token.Random()
	session, err := s.sessionRepository.RotateSession(ctx, token.Hash(value), token.Hash(refresh))
	if err != nil {
		return entity.Credentials{}, err
	}
	user, err := s.sessionRepository.GetSessionUser(ctx, session.ID, session.UserID)
	if err != nil {
		return entity.Credentials{}, err
	}
	access, err := s.tokenManager.Issue(user.ID, session.ID)
	if err != nil {
		return entity.Credentials{}, err
	}
	return s.credentials(user, access, refresh, session.ExpiresAt), nil
}

func (s *authService) Logout(ctx context.Context, refresh string) error {
	if len(refresh) > maxRefreshLength {
		return entity.ErrUnauthorized
	}
	return s.sessionRepository.DeleteSession(ctx, token.Hash(refresh))
}

func (s *authService) Authenticate(ctx context.Context, access string) (entity.User, error) {
	id, session, err := s.tokenManager.Verify(access)
	if err != nil {
		return entity.User{}, err
	}
	return s.sessionRepository.GetSessionUser(ctx, session, id)
}

func (s *authService) GetLimits(ctx context.Context) (entity.SearchLimits, error) {
	return s.userRepository.GetLimits(ctx)
}

func (s *authService) credentials(user entity.User, access, refresh string, expires time.Time) entity.Credentials {
	return entity.Credentials{
		User:             user,
		AccessToken:      access,
		RefreshToken:     refresh,
		ExpiresIn:        int64(s.accessLifetime.Seconds()),
		RefreshExpiresAt: expires,
	}
}

func validCredentials(login, password string) bool {
	return loginPattern.MatchString(login) && len(password) >= minPasswordLength && len(password) <= maxPasswordLength
}
