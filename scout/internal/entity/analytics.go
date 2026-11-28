package entity

type Analytics struct {
	Available        bool
	RequestErrors    int64
	AverageRequestMS float64
	MaxRequestMS     uint32
	UpdatedAt        string
	Intervals        []Interval
	Errors           []RequestError
}

type Interval struct {
	FromSeconds int64 `json:"from_seconds"`
	Count       int64 `json:"count"`
}

type RequestError struct {
	OccurredAt string `json:"occurred_at"`
	EntityID   string `json:"entity_id"`
	HTTPStatus uint16 `json:"http_status"`
	Message    string `json:"message"`
}

type Event struct {
	ID           string  `json:"event_id"`
	JobID        uint64  `json:"job_id"`
	Timestamp    string  `json:"occurred_at"`
	WorkerID     uint8   `json:"worker_id"`
	Type         string  `json:"event_type"`
	EntityType   string  `json:"entity_type"`
	SoundCloudID string  `json:"soundcloud_entity_id"`
	DurationMS   *uint32 `json:"duration_ms"`
	HTTPStatus   *uint16 `json:"http_status"`
	ErrorMessage *string `json:"error_message"`
}
