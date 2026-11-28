package job

import (
	"net/http"
)

func (c *jobServer) CancelJob(w http.ResponseWriter, r *http.Request) {
	c.jobAction(w, r, c.jobService.CancelJob, http.StatusOK)
}
