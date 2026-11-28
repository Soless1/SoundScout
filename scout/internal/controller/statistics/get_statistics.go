package statistics

import (
	"net/http"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
)

func (c *statisticsServer) GetStatistics(w http.ResponseWriter, r *http.Request) {
	id, err := converter.PathID(r, "job_id")
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	job, analytics, err := c.statisticsService.GetStatistics(r.Context(), id)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	duration := float64(0)
	if job.StartedAt != nil {
		end := time.Now()
		if job.FinishedAt != nil {
			end = *job.FinishedAt
		}
		duration = max(0, end.Sub(*job.StartedAt).Seconds())
	}
	converter.WriteJSON(w, http.StatusOK, struct {
		Job             converter.JobResponse       `json:"job"`
		DurationSeconds float64                     `json:"duration_seconds"`
		Analytics       converter.AnalyticsResponse `json:"analytics"`
	}{
		Job:             converter.FromJob(job),
		DurationSeconds: duration,
		Analytics: converter.AnalyticsResponse{
			Available:        analytics.Available,
			RequestErrors:    analytics.RequestErrors,
			AverageRequestMS: analytics.AverageRequestMS,
			MaxRequestMS:     analytics.MaxRequestMS,
			UpdatedAt:        analytics.UpdatedAt,
			Intervals:        analytics.Intervals,
			Errors:           analytics.Errors,
		},
	})
}
