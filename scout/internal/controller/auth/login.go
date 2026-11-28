package auth

import (
	"net"
	"net/http"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (c *authServer) Login(w http.ResponseWriter, r *http.Request) {
	c.passwordAction(w, r, false)
}

func (c *authServer) passwordAction(w http.ResponseWriter, r *http.Request, register bool) {
	if !c.validOrigin(r) {
		converter.WriteError(w, entity.ErrForbidden, c.logger)
		return
	}
	if !c.allowAttempt(r) {
		w.Header().Set("Retry-After", "60")
		converter.WriteJSON(w, http.StatusTooManyRequests, map[string]any{"error": map[string]string{"message": "Слишком много попыток. Повторите через минуту."}})
		return
	}
	var request struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := converter.ReadJSON(w, r, &request); err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	var result entity.Credentials
	var err error
	status := http.StatusOK
	if register {
		status = http.StatusCreated
		result, err = c.authService.Register(r.Context(), request.Login, request.Password)
	} else {
		result, err = c.authService.Login(r.Context(), request.Login, request.Password)
	}
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	c.setCookie(w, result)
	converter.WriteJSON(w, status, result)
}

func (c *authServer) allowAttempt(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for key, value := range c.attempts {
		if now.After(value.expires) {
			delete(c.attempts, key)
		}
	}
	value, exists := c.attempts[host]
	if !exists {
		if len(c.attempts) >= maxLimiterEntries {
			return false
		}
		value.expires = now.Add(time.Minute)
	}
	value.count++
	c.attempts[host] = value
	return value.count <= maxLoginAttempts
}
