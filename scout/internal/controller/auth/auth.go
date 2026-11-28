package auth

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/controller/middleware"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

const (
	refreshCookie     = "soundscout_refresh"
	refreshPath       = "/api/v1/auth"
	maxLoginAttempts  = 20
	maxLimiterEntries = 10000
)

type authService interface {
	Register(ctx context.Context, login string, password string) (entity.Credentials, error)
	Login(ctx context.Context, login string, password string) (entity.Credentials, error)
	Refresh(ctx context.Context, value string) (entity.Credentials, error)
	Logout(ctx context.Context, value string) error
	Authenticate(ctx context.Context, access string) (entity.User, error)
	GetLimits(ctx context.Context) (entity.SearchLimits, error)
}

type attempts struct {
	count   int
	expires time.Time
}

type authServer struct {
	authService authService
	logger      *zap.Logger
	origin      string
	secure      bool
	mu          sync.Mutex
	attempts    map[string]attempts
}

func NewAuthServer(authService authService, logger *zap.Logger, origin string, secure bool) *authServer {
	return &authServer{
		authService: authService,
		logger:      logger,
		origin:      origin,
		secure:      secure,
		attempts:    make(map[string]attempts),
	}
}

func (c *authServer) Middleware(next http.Handler) http.Handler {
	return middleware.Authenticate(c.authService, c.logger, next)
}

func (c *authServer) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", c.RegisterUser)
	mux.HandleFunc("POST /api/v1/auth/login", c.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", c.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", c.Logout)
	mux.Handle("GET /api/v1/auth/me", c.Middleware(http.HandlerFunc(c.Me)))
}

func (c *authServer) setCookie(w http.ResponseWriter, credentials entity.Credentials) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    credentials.RefreshToken,
		Path:     refreshPath,
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteStrictMode,
		Expires:  credentials.RefreshExpiresAt,
		MaxAge:   int(time.Until(credentials.RefreshExpiresAt).Seconds()),
	})
}

func (c *authServer) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Path:     refreshPath,
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
}

func (c *authServer) validOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin == "" || (c.origin != "" && origin == c.origin)
}
