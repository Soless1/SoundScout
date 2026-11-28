package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/adapter/password"
	"github.com/Soless1/SoundScout/scout/internal/adapter/token"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/usecase/auth/mocks"
	"go.uber.org/mock/gomock"
)

func TestInvalidLoginDoesNotCreateSession(t *testing.T) {
	ctrl := gomock.NewController(t)
	users := mocks.NewMockuserRepository(ctrl)
	sessions := mocks.NewMocksessionRepository(ctrl)
	tokens := mocks.NewMocktokenManager(ctrl)
	hasher := password.NewHasher()
	hash, err := hasher.Hash("a-long-test-password")
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewAuthService(users, sessions, tokens, hasher, time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	users.EXPECT().GetUserByLogin(gomock.Any(), "missing").Return(entity.User{}, entity.ErrUnauthorized)
	users.EXPECT().GetUserByLogin(gomock.Any(), "blocked").Return(entity.User{
		ID:           2,
		PasswordHash: hash,
		Blocked:      true,
	}, nil)
	users.EXPECT().GetUserByLogin(gomock.Any(), "wrong").Return(entity.User{
		ID:           2,
		PasswordHash: hash,
	}, nil)
	for _, login := range []string{"missing", "blocked", "wrong"} {
		if _, err = service.Login(context.Background(), login, "wrong-password"); !errors.Is(err, entity.ErrUnauthorized) {
			t.Fatalf("%s: got %v, want unauthorized", login, err)
		}
	}
}

func TestRefreshUsesRotatedSession(t *testing.T) {
	ctrl := gomock.NewController(t)
	users := mocks.NewMockuserRepository(ctrl)
	sessions := mocks.NewMocksessionRepository(ctrl)
	tokens := mocks.NewMocktokenManager(ctrl)
	service, err := NewAuthService(users, sessions, tokens, password.NewHasher(), time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	old := token.Random()
	var replacementHash string
	expires := time.Now().Add(time.Hour)
	sessions.EXPECT().RotateSession(gomock.Any(), token.Hash(old), gomock.Any()).DoAndReturn(func(_ context.Context, _, next string) (entity.Session, error) {
		replacementHash = next
		return entity.Session{
			ID:        "session",
			UserID:    2,
			ExpiresAt: expires,
		}, nil
	})
	sessions.EXPECT().GetSessionUser(gomock.Any(), "session", int64(2)).Return(entity.User{
		ID:   2,
		Role: entity.RoleUser,
	}, nil)
	tokens.EXPECT().Issue(int64(2), "session").Return("new-access", nil)
	result, err := service.Refresh(context.Background(), old)
	if err != nil || result.AccessToken != "new-access" || result.RefreshToken == old || token.Hash(result.RefreshToken) != replacementHash || !result.RefreshExpiresAt.Equal(expires) {
		t.Fatalf("invalid rotation: %+v %v", result, err)
	}
}
