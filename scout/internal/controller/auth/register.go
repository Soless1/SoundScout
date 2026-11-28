package auth

import "net/http"

func (c *authServer) RegisterUser(w http.ResponseWriter, r *http.Request) {
	c.passwordAction(w, r, true)
}
