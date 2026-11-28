package password

import "golang.org/x/crypto/bcrypt"

type hasher struct{}

func NewHasher() *hasher {
	return &hasher{}
}

func (h *hasher) Hash(value string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(value), bcrypt.DefaultCost)
	return string(hash), err
}

func (h *hasher) Matches(hash, value string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(value)) == nil
}
