package admin

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *adminServer) GetLimits(w http.ResponseWriter, r *http.Request) {
	limits, err := c.adminService.GetLimits(r.Context())
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, http.StatusOK, limits)
}

func (c *adminServer) UpdateLimits(w http.ResponseWriter, r *http.Request) {
	var limits entity.SearchLimits
	if err := converter.ReadJSON(w, r, &limits); err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	if err := c.adminService.UpdateLimits(r.Context(), limits); err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, http.StatusOK, limits)
}
