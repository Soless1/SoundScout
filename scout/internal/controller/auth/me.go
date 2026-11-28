package auth

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *authServer) Me(w http.ResponseWriter, r *http.Request) {
	user, _ := entity.CurrentUser(r.Context())
	limits, err := c.authService.GetLimits(r.Context())
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	converter.WriteJSON(w, http.StatusOK, struct {
		User   entity.User         `json:"user"`
		Limits entity.SearchLimits `json:"limits"`
	}{
		User:   user,
		Limits: limits,
	})
}
