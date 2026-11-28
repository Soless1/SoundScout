package port

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

type SearchPage struct {
	Tracks []entity.Track
	Next   string
}

type RequestObservation struct {
	StatusCode uint16
	DurationMS uint32
	EntityID   string
	Error      error
}

type Observer func(RequestObservation)

type observerKey struct{}

func WithObserver(ctx context.Context, observer Observer) context.Context {
	return context.WithValue(ctx, observerKey{}, observer)
}

func Observe(ctx context.Context, observation RequestObservation) {
	if observer, ok := ctx.Value(observerKey{}).(Observer); ok {
		observer(observation)
	}
}

type ArtistPage struct {
	Artists []entity.Artist
	Next    string
}
