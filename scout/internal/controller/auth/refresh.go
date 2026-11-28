package auth

import (
	"errors"
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *authServer) Refresh(w http.ResponseWriter, r *http.Request) {
	if !c.validOrigin(r) {
		converter.WriteError(w, entity.ErrForbidden, c.logger)
		return
	}
	cookie, err := r.Cookie(refreshCookie)
	if err != nil {
		converter.WriteError(w, entity.ErrUnauthorized, c.logger)
		return
	}
	result, err := c.authService.Refresh(r.Context(), cookie.Value)
	if err != nil {
		if errors.Is(err, entity.ErrUnauthorized) || errors.Is(err, entity.ErrForbidden) {
			c.clearCookie(w)
		}
		converter.WriteError(w, err, c.logger)
		return
	}
	c.setCookie(w, result)
	converter.WriteJSON(w, http.StatusOK, result)
}
