package job

import (
	"context"
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *jobServer) jobAction(w http.ResponseWriter, r *http.Request, action func(context.Context, int64) (entity.Job, error), status int) {
	id, err := converter.PathID(r, "job_id")
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	job, err := action(r.Context(), id)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, status, converter.FromJob(job))
}
