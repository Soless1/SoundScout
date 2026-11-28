package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"testing"
	"time"
)

func TestAuthorization(t *testing.T) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 15 * time.Second}
	call := func(access, method, path string, body any, expected int, result any) {
		t.Helper()
		var reader io.Reader
		if body != nil {
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			reader = bytes.NewReader(data)
		}
		req, err := http.NewRequest(method, gatewayAddress()+"/api/v1"+path, reader)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if access != "" {
			req.Header.Set("Authorization", "Bearer "+access)
		}
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != expected {
			data, _ := io.ReadAll(response.Body)
			t.Fatalf("%s %s: HTTP %d, want %d; %s", method, path, response.StatusCode, expected, data)
		}
		if result != nil {
			if err := json.NewDecoder(response.Body).Decode(result); err != nil {
				t.Fatal(err)
			}
		}
	}
	type credentials struct {
		Access string `json:"access_token"`
		User   struct {
			ID   string `json:"id"`
			Role string `json:"role"`
		} `json:"user"`
	}
	call("", "GET", "/jobs", nil, 401, nil)
	var first, second credentials
	for index, target := range []*credentials{&first, &second} {
		call("", "POST", "/auth/register", map[string]string{
			"login":    fmt.Sprintf("ci-%d-%d", time.Now().UnixNano(), index),
			"password": "integration-user-password",
		}, 201, target)
		if target.User.Role != "user" {
			t.Fatal("registration granted administrator privileges")
		}
	}
	var created job
	call(first.Access, "POST", "/jobs", map[string]any{"tags": []string{"hyperpop"}, "track_limit": 5}, 201, &created)
	for _, suffix := range []string{"", "/artists", "/contacts", "/statistics"} {
		call(second.Access, "GET", "/jobs/"+created.ID+suffix, nil, 404, nil)
	}
	call(second.Access, "POST", "/jobs/"+created.ID+"/cancel", nil, 404, nil)
	call(second.Access, "GET", "/admin/users", nil, 403, nil)
	callAPI(t, "GET", "/jobs/"+created.ID, nil, 200, nil)
	var renewed credentials
	call("", "POST", "/auth/refresh", nil, 200, &renewed)
	if renewed.User.ID != second.User.ID {
		t.Fatal("refresh changed identity")
	}
	call("", "POST", "/auth/logout", nil, 200, nil)
	call(renewed.Access, "GET", "/jobs", nil, 401, nil)
	call("", "POST", "/auth/refresh", nil, 401, nil)
	callAPI(t, "POST", "/admin/users/"+first.User.ID, map[string]any{"role": "user", "blocked": true}, 200, nil)
	call(first.Access, "GET", "/jobs", nil, 401, nil)
}
