package service

import "github.com/alexedwards/argon2id"

type HashService interface {
	CreateHash(password string) (string, error)
	VerifyHash(password, hash string) (bool, error)
}

type hashService struct {
	params *argon2id.Params
}

func NewArgonHasher() HashService {
	return &hashService{
		params: &argon2id.Params{
			Memory:      64 * 1024,
			Iterations:  1,
			Parallelism: 2,
			SaltLength:  16,
			KeyLength:   32,
		},
	}
}

func (h *hashService) CreateHash(password string) (string, error) {
	return argon2id.CreateHash(password, h.params)
}

func (h *hashService) VerifyHash(password string, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}
