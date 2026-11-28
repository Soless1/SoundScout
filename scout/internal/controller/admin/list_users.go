package admin

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
)

func (c *adminServer) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, size, err := converter.Paging(r)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	users, err := c.adminService.ListUsers(r.Context(), page, size)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, http.StatusOK, users)
}
