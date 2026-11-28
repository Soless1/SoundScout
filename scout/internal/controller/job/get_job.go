package job

import (
	"net/http"
)

func (c *jobServer) GetJob(w http.ResponseWriter, r *http.Request) {
	c.jobAction(w, r, c.jobService.GetJob, http.StatusOK)
}
