package auth

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *authServer) Logout(w http.ResponseWriter, r *http.Request) {
	if !c.validOrigin(r) {
		converter.WriteError(w, entity.ErrForbidden, c.logger)
		return
	}
	if cookie, err := r.Cookie(refreshCookie); err == nil {
		if err2 := c.authService.Logout(r.Context(), cookie.Value); err2 != nil {
			converter.WriteError(w, err2, c.logger)
			return
		}
	}
	c.clearCookie(w)
	converter.WriteJSON(w, http.StatusOK, struct{}{})
}
