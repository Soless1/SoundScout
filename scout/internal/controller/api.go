package controller

import "net/http"

type (
	JobServer interface {
		CreateJob(w http.ResponseWriter, r *http.Request)
		ListJobs(w http.ResponseWriter, r *http.Request)
		GetJob(w http.ResponseWriter, r *http.Request)
		StartJob(w http.ResponseWriter, r *http.Request)
		CancelJob(w http.ResponseWriter, r *http.Request)
	}

	CatalogServer interface {
		ListArtists(w http.ResponseWriter, r *http.Request)
		ListTracks(w http.ResponseWriter, r *http.Request)
		ListContacts(w http.ResponseWriter, r *http.Request)
	}

	StatisticsServer interface {
		GetStatistics(w http.ResponseWriter, r *http.Request)
	}
)

type API struct {
	Job        JobServer
	Catalog    CatalogServer
	Statistics StatisticsServer
}

func New(job JobServer, catalog CatalogServer, statistics StatisticsServer) *API {
	return &API{
		Job:        job,
		Catalog:    catalog,
		Statistics: statistics,
	}
}

func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/jobs", a.Job.CreateJob)
	mux.HandleFunc("GET /api/v1/jobs", a.Job.ListJobs)
	mux.HandleFunc("GET /api/v1/jobs/{job_id}", a.Job.GetJob)
	mux.HandleFunc("POST /api/v1/jobs/{job_id}/start", a.Job.StartJob)
	mux.HandleFunc("POST /api/v1/jobs/{job_id}/cancel", a.Job.CancelJob)
	mux.HandleFunc("GET /api/v1/jobs/{job_id}/artists", a.Catalog.ListArtists)
	mux.HandleFunc("GET /api/v1/jobs/{job_id}/artists/{artist_id}/tracks", a.Catalog.ListTracks)
	mux.HandleFunc("GET /api/v1/jobs/{job_id}/contacts", a.Catalog.ListContacts)
	mux.HandleFunc("GET /api/v1/jobs/{job_id}/statistics", a.Statistics.GetStatistics)
}
