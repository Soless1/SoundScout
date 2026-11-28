package entity

import "time"

type Artist struct {
	ID             int64
	SoundCloudID   string
	Alias          string
	ProfileURL     string
	FollowersCount *int64
	OriginKind     string
	OriginURL      string
	Description    string
	WebLinks       []string
	Tags           []string
	TrackCount     int64
	HasContact     bool
}

type Track struct {
	ID           int64
	SoundCloudID string
	ArtistID     int64
	Artist       Artist
	Title        string
	URL          string
	Tags         []string
}

type Contact struct {
	ID             int64
	ArtistID       int64
	Alias          string
	FollowersCount *int64
	URL            string
	SourceURL      string
	DiscoveredAt   time.Time
	Tags           []string
}
