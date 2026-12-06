package password

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrHashFailed = errors.New("password hashing failed")
	ErrMismatch   = errors.New("password does not match")
)

type Hasher struct {
	cost int
}

func NewHasher(costs ...int) *Hasher {
	cost := bcrypt.DefaultCost

	if len(costs) > 0 {
		cost = costs[0]
	}

	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}

	return &Hasher{
		cost: cost,
	}
}

func (h *Hasher) Hash(plainPassword string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(plainPassword),
		h.cost,
	)
	if err != nil {
		return "", ErrHashFailed
	}

	return string(hashedPassword), nil
}

func (h *Hasher) Compare(hashedPassword, plainPassword string) error {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(plainPassword),
	)

	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrMismatch
	}

	if err != nil {
		return err
	}

	return nil
}
