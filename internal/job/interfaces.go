package job

import (
	"context"

	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
)

type Handler interface {
	HandleEmail(
		ctx context.Context,
		job Job,
	) error
}

type EmailProvider interface {
	SendEmail(
		recipient string,
		template email.Template,
		data map[string]string,
	) error
}
