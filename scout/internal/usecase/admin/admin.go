package admin

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

type userRepository interface {
	ListUsers(ctx context.Context, page int, size int) ([]entity.User, error)
	UpdateUser(ctx context.Context, id int64, role string, blocked bool) (entity.User, error)
	GetLimits(ctx context.Context) (entity.SearchLimits, error)
	UpdateLimits(ctx context.Context, limits entity.SearchLimits) error
	Overview(ctx context.Context) (entity.SystemOverview, error)
}

type adminService struct {
	userRepository userRepository
}

func NewAdminService(userRepository userRepository) *adminService {
	return &adminService{userRepository: userRepository}
}

func (s *adminService) ListUsers(ctx context.Context, page, size int) ([]entity.User, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	if page < 1 || page > 1000000 || size < 1 || size > entity.MaxPageSize {
		return nil, entity.ErrInvalidInput
	}
	return s.userRepository.ListUsers(ctx, page, size)
}

func (s *adminService) UpdateUser(ctx context.Context, id int64, role string, blocked bool) (entity.User, error) {
	if err := requireAdmin(ctx); err != nil {
		return entity.User{}, err
	}
	if id <= 0 || (role != entity.RoleAdmin && role != entity.RoleUser) {
		return entity.User{}, entity.ErrInvalidInput
	}
	return s.userRepository.UpdateUser(ctx, id, role, blocked)
}

func (s *adminService) GetLimits(ctx context.Context) (entity.SearchLimits, error) {
	if err := requireAdmin(ctx); err != nil {
		return entity.SearchLimits{}, err
	}
	return s.userRepository.GetLimits(ctx)
}

func (s *adminService) UpdateLimits(ctx context.Context, limits entity.SearchLimits) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	if limits.SeedLimit < 1 || limits.SeedLimit > 100 || limits.TracksPerArtist < 1 || limits.TracksPerArtist > 20 || limits.ProfileLimit < 1 || limits.ProfileLimit > entity.MaxProfileLimit || limits.ConcurrentJobs < 1 || limits.ConcurrentJobs > 100 {
		return entity.ErrInvalidInput
	}
	return s.userRepository.UpdateLimits(ctx, limits)
}

func (s *adminService) Overview(ctx context.Context) (entity.SystemOverview, error) {
	if err := requireAdmin(ctx); err != nil {
		return entity.SystemOverview{}, err
	}
	return s.userRepository.Overview(ctx)
}

func requireAdmin(ctx context.Context) error {
	user, ok := entity.CurrentUser(ctx)
	if !ok || user.Role != entity.RoleAdmin || user.Blocked {
		return entity.ErrForbidden
	}
	return nil
}
