package job

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *jobServer) CreateJob(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Tags               []string `json:"tags"`
		TrackLimit         int      `json:"track_limit"`
		CrawlMode          string   `json:"crawl_mode"`
		SeedArtistLimit    int      `json:"seed_artist_limit"`
		TracksPerArtist    int      `json:"tracks_per_artist"`
		ProfileLimit       int      `json:"profile_limit"`
		RequireTaggedTrack bool     `json:"require_tagged_track"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		converter.WriteError(w, fmt.Errorf("%w: неверный JSON запроса", entity.ErrInvalidInput), c.logger)
		return
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		converter.WriteError(w, entity.ErrInvalidInput, c.logger)
		return
	}
	var job entity.Job
	var err error
	switch request.CrawlMode {
	case entity.CrawlGraph:
		job, err = c.jobService.CreateGraphJob(r.Context(), request.Tags, request.SeedArtistLimit, request.TracksPerArtist, request.ProfileLimit, request.RequireTaggedTrack)
	case "", "tracks":
		if request.SeedArtistLimit != 0 || request.TracksPerArtist != 0 || request.ProfileLimit != 0 || request.RequireTaggedTrack {
			err = entity.ErrInvalidInput
		} else {
			job, err = c.jobService.CreateJob(r.Context(), request.Tags, request.TrackLimit)
		}
	default:
		err = entity.ErrInvalidInput
	}
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, http.StatusCreated, converter.FromJob(job))
}
