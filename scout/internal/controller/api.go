package controller

import "net/http"

type (
	AuthServer interface {
		Register(mux *http.ServeMux)
		Middleware(next http.Handler) http.Handler
	}

	AdminServer interface {
		Register(mux *http.ServeMux)
	}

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
	Auth       AuthServer
	Admin      AdminServer
	Job        JobServer
	Catalog    CatalogServer
	Statistics StatisticsServer
}

func New(job JobServer, catalog CatalogServer, statistics StatisticsServer, auth AuthServer, admin AdminServer) *API {
	return &API{
		Auth:       auth,
		Admin:      admin,
		Job:        job,
		Catalog:    catalog,
		Statistics: statistics,
	}
}

func (a *API) Register(mux *http.ServeMux) {
	protected := http.NewServeMux()
	protected.HandleFunc("POST /api/v1/jobs", a.Job.CreateJob)
	protected.HandleFunc("GET /api/v1/jobs", a.Job.ListJobs)
	protected.HandleFunc("GET /api/v1/jobs/{job_id}", a.Job.GetJob)
	protected.HandleFunc("POST /api/v1/jobs/{job_id}/start", a.Job.StartJob)
	protected.HandleFunc("POST /api/v1/jobs/{job_id}/cancel", a.Job.CancelJob)
	protected.HandleFunc("GET /api/v1/jobs/{job_id}/artists", a.Catalog.ListArtists)
	protected.HandleFunc("GET /api/v1/jobs/{job_id}/artists/{artist_id}/tracks", a.Catalog.ListTracks)
	protected.HandleFunc("GET /api/v1/jobs/{job_id}/contacts", a.Catalog.ListContacts)
	protected.HandleFunc("GET /api/v1/jobs/{job_id}/statistics", a.Statistics.GetStatistics)
	a.Admin.Register(protected)
	mux.Handle("/api/v1/", a.Auth.Middleware(protected))
	a.Auth.Register(mux)
}
