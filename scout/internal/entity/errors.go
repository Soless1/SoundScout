package entity

import "errors"

var (
	ErrJobNotFound    = errors.New("job not found")
	ErrInvalidInput   = errors.New("invalid input")
	ErrInvalidStatus  = errors.New("invalid job status")
	ErrLimitReached   = errors.New("track limit reached")
	ErrItemExists     = errors.New("track already processed")
	ErrSourceAccess   = errors.New("SoundCloud access unavailable")
	ErrArtistNotFound = errors.New("artist not found in job")
)
