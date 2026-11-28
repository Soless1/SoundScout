package tests

import (
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestREST(t *testing.T) {
	var config struct {
		Mode string `json:"source_mode"`
	}
	callAPI(t, http.MethodGet, "/config", nil, http.StatusOK, &config)
	if config.Mode != "demo" {
		t.Fatal("integration tests require a demo source")
	}
	callAPI(t, http.MethodPost, "/jobs", map[string]any{"tags": []string{}, "track_limit": 0}, http.StatusBadRequest, nil)
	callAPI(t, http.MethodGet, "/jobs?status=unknown", nil, http.StatusBadRequest, nil)
	callAPI(t, http.MethodGet, "/jobs?page=-1", nil, http.StatusBadRequest, nil)
	callAPI(t, http.MethodGet, "/jobs/9223372036854775807", nil, http.StatusNotFound, nil)
	first := createJob(t, []string{" HYPERPOP ", "hyperpop", "#madk1d"}, 30)
	if !reflect.DeepEqual(first.Tags, []string{"hyperpop", "madk1d"}) {
		t.Fatalf("tags not normalized: %v", first.Tags)
	}
	callAPI(t, http.MethodPost, "/jobs/"+first.ID+"/start", nil, http.StatusAccepted, nil)
	callAPI(t, http.MethodPost, "/jobs/"+first.ID+"/start", nil, http.StatusAccepted, nil)
	second := createJob(t, []string{"ambient", "electronic"}, 30)
	callAPI(t, http.MethodPost, "/jobs/"+second.ID+"/start", nil, http.StatusAccepted, nil)
	first = awaitJob(t, first.ID, func(item job) bool { return item.Status != "running" })
	second = awaitJob(t, second.ID, func(item job) bool { return item.Status != "running" })
	if first.Status != "completed" || first.ProcessedTracks != 30 || first.MatchedTracks != 30 || second.ProcessedTracks != 30 {
		t.Fatalf("unexpected results: %+v %+v", first, second)
	}
	callAPI(t, http.MethodPost, "/jobs/"+first.ID+"/start", nil, http.StatusConflict, nil)
	var artists page[artist]
	callAPI(t, http.MethodGet, "/jobs/"+first.ID+"/artists?has_contact=true", nil, http.StatusOK, &artists)
	if artists.Total == 0 {
		t.Fatal("expected demo contacts")
	}
	for _, artist := range artists.Items {
		if !artist.HasContact {
			t.Fatal("contact filter ignored")
		}
	}
	var tracks page[map[string]any]
	callAPI(t, http.MethodGet, "/jobs/"+first.ID+"/artists/"+artists.Items[0].ID+"/tracks", nil, http.StatusOK, &tracks)
	if tracks.Total == 0 {
		t.Fatal("missing artist tracks")
	}
	var contacts page[map[string]any]
	callAPI(t, http.MethodGet, "/jobs/"+first.ID+"/contacts", nil, http.StatusOK, &contacts)
	if contacts.Total != first.FoundContacts {
		t.Fatal("contact statistics do not match saved results")
	}
	callAPI(t, http.MethodGet, "/jobs/"+first.ID+"/artists?has_contact=invalid", nil, http.StatusBadRequest, nil)
	var filtered page[artist]
	callAPI(t, http.MethodGet, "/jobs/"+first.ID+"/artists?tag=unknown-tag", nil, http.StatusOK, &filtered)
	if filtered.Total != 0 || len(filtered.Items) != 0 {
		t.Fatal("tag filter ignored")
	}
	var statistics struct {
		Job       job `json:"job"`
		Analytics struct {
			Available bool `json:"available"`
			Intervals []struct {
				Count int `json:"count"`
			} `json:"intervals"`
		} `json:"analytics"`
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		callAPI(t, http.MethodGet, "/jobs/"+first.ID+"/statistics", nil, http.StatusOK, &statistics)
		count := 0
		for _, interval := range statistics.Analytics.Intervals {
			count += interval.Count
		}
		if statistics.Analytics.Available && count == first.ProcessedTracks {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Kafka events did not reach ClickHouse")
		}
		time.Sleep(250 * time.Millisecond)
	}
	if statistics.Job.ProcessedTracks != first.ProcessedTracks {
		t.Fatal("statistics changed the saved result")
	}
}

func TestCancellation(t *testing.T) {
	created := createJob(t, []string{"ambient"}, 10)
	callAPI(t, http.MethodPost, "/jobs/"+created.ID+"/cancel", nil, http.StatusOK, nil)
	callAPI(t, http.MethodPost, "/jobs/"+created.ID+"/cancel", nil, http.StatusOK, nil)
	callAPI(t, http.MethodPost, "/jobs/"+created.ID+"/start", nil, http.StatusConflict, nil)
	active := createJob(t, []string{"independent"}, 240)
	callAPI(t, http.MethodPost, "/jobs/"+active.ID+"/start", nil, http.StatusAccepted, nil)
	awaitJob(t, active.ID, func(item job) bool { return item.ProcessedTracks >= 5 })
	var cancelled job
	callAPI(t, http.MethodPost, "/jobs/"+active.ID+"/cancel", nil, http.StatusOK, &cancelled)
	time.Sleep(150 * time.Millisecond)
	after := getJob(t, active.ID)
	if after.Status != "cancelled" || after.ProcessedTracks == 0 || after.ProcessedTracks != cancelled.ProcessedTracks {
		t.Fatalf("cancellation changed saved results: %+v %+v", cancelled, after)
	}
}
