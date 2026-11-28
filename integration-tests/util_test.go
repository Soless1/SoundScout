package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

type job struct {
	ID              string   `json:"id"`
	Status          string   `json:"status"`
	Tags            []string `json:"tags"`
	ProcessedTracks int      `json:"processed_tracks"`
	MatchedTracks   int      `json:"matched_tracks"`
	FoundArtists    int      `json:"found_artists"`
	FoundContacts   int      `json:"found_contacts"`
}

type page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

type artist struct {
	ID         string `json:"id"`
	HasContact bool   `json:"has_contact"`
}

func gatewayAddress() string {
	if address := os.Getenv("SCOUT_GATEWAY_ADDR"); address != "" {
		return address
	}
	return "http://127.0.0.1:8080"
}

func callAPI(t *testing.T, method, path string, body any, expectedStatus int, response any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, gatewayAddress()+"/api/v1"+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 15 * time.Second}
	result, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Body.Close()
	if result.StatusCode != expectedStatus {
		raw, _ := io.ReadAll(result.Body)
		t.Fatalf("%s %s: HTTP %d, want %d; %s", method, path, result.StatusCode, expectedStatus, raw)
	}
	if response != nil {
		if err := json.NewDecoder(result.Body).Decode(response); err != nil {
			t.Fatal(err)
		}
	}
}

func createJob(t *testing.T, tags []string, limit int) job {
	t.Helper()
	var item job
	callAPI(t, http.MethodPost, "/jobs", map[string]any{"tags": tags, "track_limit": limit}, http.StatusCreated, &item)
	return item
}

func getJob(t *testing.T, id string) job {
	t.Helper()
	var item job
	callAPI(t, http.MethodGet, "/jobs/"+id, nil, http.StatusOK, &item)
	return item
}

func awaitJob(t *testing.T, id string, ready func(job) bool) job {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		item := getJob(t, id)
		if ready(item) {
			return item
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("job did not reach the expected state")
	return job{}
}
