package admin

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
)

func (c *adminServer) Overview(w http.ResponseWriter, r *http.Request) {
	stats, err := c.adminService.Overview(r.Context())
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, http.StatusOK, stats)
}
