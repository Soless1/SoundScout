package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type authenticator interface {
	Authenticate(ctx context.Context, access string) (entity.User, error)
}

func Authenticate(service authenticator, logger *zap.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			converter.WriteError(w, entity.ErrUnauthorized, logger)
			return
		}
		user, err := service.Authenticate(r.Context(), parts[1])
		if err != nil {
			converter.WriteError(w, err, logger)
			return
		}
		if user.ID <= 0 || user.Blocked || (user.Role != entity.RoleAdmin && user.Role != entity.RoleUser) {
			converter.WriteError(w, entity.ErrUnauthorized, logger)
			return
		}
		next.ServeHTTP(w, r.WithContext(entity.WithUser(r.Context(), user)))
	})
}
