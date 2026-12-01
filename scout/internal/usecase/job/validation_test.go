package job

import (
	"context"
	"errors"
	"testing"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

func TestGraphProfileLimitValidation(t *testing.T) {
	service := NewJobService(nil, nil, nil, nil, nil, zap.NewNop(), 5)
	for _, limit := range []int{-1, entity.MaxProfileLimit + 1} {
		if _, err := service.CreateGraphJob(context.Background(), []string{"hyperpop"}, 2, 2, limit, false); !errors.Is(err, entity.ErrInvalidInput) {
			t.Fatalf("profile limit %d: error = %v, want invalid input", limit, err)
		}
	}
}
