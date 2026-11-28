package entity

import (
	"context"
	"errors"
	"time"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

var (
	ErrUnauthorized = errors.New("authentication required")
	ErrForbidden    = errors.New("access denied")
	ErrLoginTaken   = errors.New("login already registered")
	ErrLastAdmin    = errors.New("cannot disable last administrator")
	ErrSearchLimit  = errors.New("user search limit exceeded")
)

type User struct {
	ID           int64  `json:"id,string"`
	Login        string `json:"login"`
	Role         string `json:"role"`
	Blocked      bool   `json:"blocked"`
	PasswordHash string `json:"-"`
}

type SearchLimits struct {
	SeedLimit       int `json:"seed_limit"`
	TracksPerArtist int `json:"tracks_per_artist"`
	ProfileLimit    int `json:"profile_limit"`
	ConcurrentJobs  int `json:"concurrent_jobs"`
}

type actorKey struct{}

type Session struct {
	ID        string
	UserID    int64
	ExpiresAt time.Time
}

type SystemOverview struct {
	Users       int64 `json:"users"`
	Jobs        int64 `json:"jobs"`
	RunningJobs int64 `json:"running_jobs"`
	FailedJobs  int64 `json:"failed_jobs"`
}

type Credentials struct {
	AccessToken      string    `json:"access_token"`
	ExpiresIn        int64     `json:"expires_in"`
	User             User      `json:"user"`
	RefreshToken     string    `json:"-"`
	RefreshExpiresAt time.Time `json:"-"`
}

func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, actorKey{}, user)
}

func CurrentUser(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(actorKey{}).(User)
	return user, ok
}

// UserScope returns zero for internal operations and administrators.
// HTTP requests must pass authentication middleware before reaching repositories.
func UserScope(ctx context.Context) int64 {
	user, ok := CurrentUser(ctx)
	if !ok || user.Role == RoleAdmin {
		return 0
	}
	return user.ID
}
