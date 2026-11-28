package converter

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type JobResponse struct {
	ID                 string           `json:"id"`
	UserID             string           `json:"user_id"`
	Status             entity.JobStatus `json:"status"`
	Tags               []string         `json:"tags"`
	TrackLimit         int              `json:"track_limit"`
	CrawlMode          string           `json:"crawl_mode"`
	SeedArtistLimit    int              `json:"seed_artist_limit"`
	TracksPerArtist    int              `json:"tracks_per_artist"`
	ProfileLimit       int              `json:"profile_limit"`
	RequireTaggedTrack bool             `json:"require_tagged_track"`
	ProcessedProfiles  int64            `json:"processed_profiles"`
	FailedProfiles     int64            `json:"failed_profiles"`
	CreatedAt          time.Time        `json:"created_at"`
	StartedAt          *time.Time       `json:"started_at"`
	FinishedAt         *time.Time       `json:"finished_at"`
	CompletionReason   string           `json:"completion_reason"`
	ErrorMessage       string           `json:"error_message"`
	ProcessedTracks    int64            `json:"processed_tracks"`
	MatchedTracks      int64            `json:"matched_tracks"`
	FoundArtists       int64            `json:"found_artists"`
	FoundContacts      int64            `json:"found_contacts"`
}

type PageResponse[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

type ArtistResponse struct {
	OriginKind     string   `json:"origin_kind"`
	OriginURL      string   `json:"origin_url"`
	ID             string   `json:"id"`
	Alias          string   `json:"alias"`
	ProfileURL     string   `json:"profile_url"`
	Tags           []string `json:"tags"`
	TrackCount     int64    `json:"track_count"`
	HasContact     bool     `json:"has_contact"`
	FollowersCount *int64   `json:"followers_count"`
}

type TrackResponse struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	URL   string   `json:"url"`
	Tags  []string `json:"tags"`
}

type ContactResponse struct {
	ID             string    `json:"id"`
	ArtistID       string    `json:"artist_id"`
	FollowersCount *int64    `json:"followers_count"`
	Alias          string    `json:"alias"`
	URL            string    `json:"url"`
	SourceURL      string    `json:"source_url"`
	DiscoveredAt   time.Time `json:"discovered_at"`
	Tags           []string  `json:"tags"`
}

type AnalyticsResponse struct {
	Available        bool                  `json:"available"`
	RequestErrors    int64                 `json:"request_errors"`
	AverageRequestMS float64               `json:"average_request_ms"`
	MaxRequestMS     uint32                `json:"max_request_ms"`
	UpdatedAt        string                `json:"updated_at"`
	Intervals        []entity.Interval     `json:"intervals"`
	Errors           []entity.RequestError `json:"errors"`
}

func FromJob(job entity.Job) JobResponse {
	return JobResponse{
		ID:                 IDString(job.ID),
		UserID:             IDString(job.UserID),
		CrawlMode:          job.CrawlMode,
		SeedArtistLimit:    job.SeedArtistLimit,
		TracksPerArtist:    job.TracksPerArtist,
		ProfileLimit:       job.ProfileLimit,
		RequireTaggedTrack: job.RequireTaggedTrack,
		ProcessedProfiles:  job.ProcessedProfiles,
		FailedProfiles:     job.FailedProfiles,
		Status:             job.Status,
		Tags:               job.Tags,
		TrackLimit:         job.TrackLimit,
		CreatedAt:          job.CreatedAt,
		StartedAt:          job.StartedAt,
		FinishedAt:         job.FinishedAt,
		CompletionReason:   job.CompletionReason,
		ErrorMessage:       job.ErrorMessage,
		ProcessedTracks:    job.ProcessedTracks,
		MatchedTracks:      job.MatchedTracks,
		FoundArtists:       job.FoundArtists,
		FoundContacts:      job.FoundContacts,
	}
}

func WriteError(w http.ResponseWriter, err error, logger *zap.Logger) {
	status, code, message := http.StatusInternalServerError, "internal_error", "Не удалось выполнить запрос. Попробуйте ещё раз."
	switch {
	case errors.Is(err, entity.ErrUnauthorized):
		w.Header().Set("WWW-Authenticate", "Bearer")
		status, code, message = http.StatusUnauthorized, "unauthorized", "Требуется вход. Проверьте логин и пароль."
	case errors.Is(err, entity.ErrForbidden):
		status, code, message = http.StatusForbidden, "forbidden", "Недостаточно прав"
	case errors.Is(err, entity.ErrLoginTaken):
		status, code, message = http.StatusConflict, "login_taken", "Логин уже занят"
	case errors.Is(err, entity.ErrLastAdmin):
		status, code, message = http.StatusConflict, "last_admin", "Нельзя отключить последнего администратора"
	case errors.Is(err, entity.ErrSearchLimit):
		status, code, message = http.StatusConflict, "search_limit", "Превышены ограничения поиска или число запущенных заданий"
	case errors.Is(err, entity.ErrJobNotFound):
		status, code, message = http.StatusNotFound, "job_not_found", "Задание не найдено"
	case errors.Is(err, entity.ErrArtistNotFound):
		status, code, message = http.StatusNotFound, "artist_not_found", "Исполнитель не найден в этом задании"
	case errors.Is(err, entity.ErrInvalidInput):
		status, code, message = http.StatusBadRequest, "invalid_input", "Проверьте введённые данные и допустимые значения полей"
	case errors.Is(err, entity.ErrInvalidStatus):
		status, code, message = http.StatusConflict, "invalid_status", "Действие недоступно в текущем статусе задания"
	default:
		logger.Error("API request failed", zap.Error(err))
	}
	WriteJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func ReadJSON(w http.ResponseWriter, r *http.Request, value any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return entity.ErrInvalidInput
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return entity.ErrInvalidInput
	}
	return nil
}

func Paging(r *http.Request) (int, int, error) {
	page, size := 1, entity.DefaultPageSize
	var err error
	if raw := r.URL.Query().Get("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, entity.ErrInvalidInput
		}
	}
	if raw := r.URL.Query().Get("page_size"); raw != "" {
		size, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, entity.ErrInvalidInput
		}
	}
	if page < 1 || page > 1_000_000 || size < 1 || size > entity.MaxPageSize {
		return 0, 0, entity.ErrInvalidInput
	}
	return page, size, nil
}

func PathID(r *http.Request, key string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil || id <= 0 {
		return 0, entity.ErrInvalidInput
	}
	return id, nil
}

func IDString(id int64) string {
	return strconv.FormatInt(id, 10)
}

func Tag(r *http.Request) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(r.URL.Query().Get("tag")), "#"))
}

func ValidStatus(status entity.JobStatus) bool {
	switch status {
	case "", entity.JobStatusCreated, entity.JobStatusRunning, entity.JobStatusCompleted, entity.JobStatusCancelled, entity.JobStatusFailed:
		return true
	}
	return false
}

func ResultFilter(r *http.Request) (entity.ResultFilter, error) {
	f := entity.ResultFilter{Tag: Tag(r)}
	var err error
	f.JobID, err = PathID(r, "job_id")
	if err != nil {
		return f, err
	}
	f.Page, f.Size, err = Paging(r)
	if err != nil {
		return f, err
	}
	if raw := r.URL.Query().Get("has_contact"); raw != "" {
		value, parseErr := strconv.ParseBool(raw)
		if parseErr != nil {
			return f, entity.ErrInvalidInput
		}
		f.HasContact = &value
	}
	for key, target := range map[string]**int64{"min_followers": &f.MinFollowers, "max_followers": &f.MaxFollowers} {
		if raw := r.URL.Query().Get(key); raw != "" {
			value, parseErr := strconv.ParseInt(raw, 10, 64)
			if parseErr != nil || value < 0 {
				return f, entity.ErrInvalidInput
			}
			*target = &value
		}
	}
	if f.MinFollowers != nil && f.MaxFollowers != nil && *f.MinFollowers > *f.MaxFollowers {
		return f, entity.ErrInvalidInput
	}
	f.Sort = r.URL.Query().Get("sort")
	switch f.Sort {
	case "", "name", "followers_asc", "followers_desc":
	default:
		return f, entity.ErrInvalidInput
	}

	return f, nil
}
