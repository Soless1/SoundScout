package token

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTValidation(t *testing.T) {
	secret := Random()
	manager, err := NewManager(secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	valid, err := manager.Issue(42, "session")
	if err != nil {
		t.Fatal(err)
	}
	id, session, err := manager.Verify(valid)
	if err != nil || id != 42 || session != "session" {
		t.Fatalf("valid token rejected: %d %s %v", id, session, err)
	}
	for _, test := range []struct {
		name   string
		change func(*Claims)
		method jwt.SigningMethod
	}{
		{
			name: "expired",
			change: func(c *Claims) {
				c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
			},
		},
		{
			name: "missing expiration",
			change: func(c *Claims) {
				c.ExpiresAt = nil
			},
		},
		{
			name: "wrong issuer",
			change: func(c *Claims) {
				c.Issuer = "other"
			},
		},
		{
			name: "wrong audience",
			change: func(c *Claims) {
				c.Audience = jwt.ClaimStrings{"other"}
			},
		},
		{
			name: "missing session",
			change: func(c *Claims) {
				c.SessionID = ""
			},
		},
		{
			name: "invalid user",
			change: func(c *Claims) {
				c.Subject = "0"
			},
		},
		{
			name:   "wrong algorithm",
			method: jwt.SigningMethodHS384,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			claims := Claims{
				SessionID: "session",
				RegisteredClaims: jwt.RegisteredClaims{
					Subject:   "42",
					Issuer:    issuer,
					Audience:  jwt.ClaimStrings{audience},
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
				},
			}
			if test.change != nil {
				test.change(&claims)
			}
			method := test.method
			if method == nil {
				method = jwt.SigningMethodHS256
			}
			value, signErr := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
			if signErr != nil {
				t.Fatal(signErr)
			}
			if _, _, verifyErr := manager.Verify(value); verifyErr == nil {
				t.Fatal("invalid JWT accepted")
			}
		})
	}
	other, err := NewManager(Random(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = other.Verify(valid); err == nil {
		t.Fatal("token with foreign signature accepted")
	}
	if _, _, err = manager.Verify(strings.Replace(valid, ".", "!", 1)); err == nil {
		t.Fatal("malformed token accepted")
	}
}
