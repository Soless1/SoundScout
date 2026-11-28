package admin

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *adminServer) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := converter.PathID(r, "user_id")
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	var request struct {
		Role    string `json:"role"`
		Blocked *bool  `json:"blocked"`
	}
	if err = converter.ReadJSON(w, r, &request); err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	if request.Blocked == nil {
		converter.WriteError(w, entity.ErrInvalidInput, c.logger)
		return
	}
	user, err := c.adminService.UpdateUser(r.Context(), id, request.Role, *request.Blocked)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, http.StatusOK, user)
}
