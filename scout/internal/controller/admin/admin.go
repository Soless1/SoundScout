package admin

import (
	"context"
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type adminService interface {
	ListUsers(ctx context.Context, page int, size int) ([]entity.User, error)
	UpdateUser(ctx context.Context, id int64, role string, blocked bool) (entity.User, error)
	GetLimits(ctx context.Context) (entity.SearchLimits, error)
	UpdateLimits(ctx context.Context, limits entity.SearchLimits) error
	Overview(ctx context.Context) (entity.SystemOverview, error)
}

type adminServer struct {
	adminService adminService
	logger       *zap.Logger
}

func NewAdminServer(adminService adminService, logger *zap.Logger) *adminServer {
	return &adminServer{
		adminService: adminService,
		logger:       logger,
	}
}

func (c *adminServer) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/admin/users", c.ListUsers)
	mux.HandleFunc("POST /api/v1/admin/users/{user_id}", c.UpdateUser)
	mux.HandleFunc("GET /api/v1/admin/limits", c.GetLimits)
	mux.HandleFunc("POST /api/v1/admin/limits", c.UpdateLimits)
	mux.HandleFunc("GET /api/v1/admin/overview", c.Overview)
}
