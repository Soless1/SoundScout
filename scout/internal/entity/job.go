package entity

import "time"

type JobStatus string

const (
	JobStatusCreated   JobStatus = "created"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusCancelled JobStatus = "cancelled"
	JobStatusFailed    JobStatus = "failed"
	CrawlGraph                   = "graph"
	CrawlTracks                  = "tracks"
	MaxTrackLimit                = 1000
	MaxProfileLimit              = 100000
	MaxTags                      = 10
	MaxPageSize                  = 50
	DefaultPageSize              = 20
)

type Job struct {
	ID                 int64
	UserID             int64
	Status             JobStatus
	Tags               []string
	TrackLimit         int
	CrawlMode          string
	SeedArtistLimit    int
	TracksPerArtist    int
	ProfileLimit       int
	RequireTaggedTrack bool
	ProcessedProfiles  int64
	FailedProfiles     int64
	CreatedAt          time.Time
	StartedAt          *time.Time
	FinishedAt         *time.Time
	CompletionReason   string
	ErrorMessage       string
	ProcessedTracks    int64
	MatchedTracks      int64
	FoundArtists       int64
	FoundContacts      int64
}

type JobFilter struct {
	Status JobStatus
	Tag    string
	Page   int
	Size   int
}

type ResultFilter struct {
	JobID        int64
	ArtistID     int64
	Tag          string
	HasContact   *bool
	MinFollowers *int64
	MaxFollowers *int64
	Sort         string
	Page         int
	Size         int
}

type Outcome string

const (
	OutcomeMatched Outcome = "matched"
	OutcomeNoMatch Outcome = "no_match"
	OutcomeFailed  Outcome = "failed"
)

type Item struct {
	SoundCloudTrackID string
	Outcome           Outcome
	Track             Track
	Artist            Artist
	Contacts          []Contact
	ErrorMessage      string
}

type PersonCandidate struct {
	Artist     Artist
	OriginKind string
	OriginURL  string
}

type PersonCheck struct {
	Candidate    PersonCandidate
	Profile      Artist
	Contacts     []Contact
	ErrorMessage string
}
