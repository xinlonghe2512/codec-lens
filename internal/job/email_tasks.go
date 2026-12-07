package job

import (
	"encoding/json"
)

const WelcomeEmail = "email:welcome"

type WelcomeEmailPayload struct {
	Username string `json:"username"`
}

func NewWelcomeEmailPayload(username string) ([]byte, error) {
	return json.Marshal(WelcomeEmailPayload{
		Username: username,
	})
}
