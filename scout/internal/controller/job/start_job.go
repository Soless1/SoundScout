package job

import (
	"net/http"
)

func (c *jobServer) StartJob(w http.ResponseWriter, r *http.Request) {
	c.jobAction(w, r, c.jobService.StartJob, http.StatusAccepted)
}
