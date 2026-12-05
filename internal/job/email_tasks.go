package job

import (
	"encoding/json"
)

const WelcomeEmail = "email:welcome"

type WelcomeEmailPayload struct {
	UserID string `json:"user_id"`
}

func NewWelcomeEmailPayload(userID string) ([]byte, error) {
	return json.Marshal(WelcomeEmailPayload{
		UserID: userID,
	})
}
