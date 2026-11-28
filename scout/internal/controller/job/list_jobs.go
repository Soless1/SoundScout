package job

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *jobServer) ListJobs(w http.ResponseWriter, r *http.Request) {
	page, size, err := converter.Paging(r)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	status := entity.JobStatus(r.URL.Query().Get("status"))
	if !converter.ValidStatus(status) {
		converter.WriteError(w, entity.ErrInvalidInput, c.logger)
		return
	}
	items, total, err := c.jobService.ListJobs(r.Context(), entity.JobFilter{
		Status: status,
		Tag:    converter.Tag(r),
		Page:   page,
		Size:   size,
	})
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	rows := make([]converter.JobResponse, 0, len(items))
	for _, item := range items {
		rows = append(rows, converter.FromJob(item))
	}
	converter.WriteJSON(w, http.StatusOK, converter.PageResponse[converter.JobResponse]{
		Items:    rows,
		Total:    total,
		Page:     page,
		PageSize: size,
	})
}
