package email

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"

	"github.com/resend/resend-go/v4"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

var emailTemplates embed.FS

type Client struct {
	client *resend.Client
	logger *logger.Logger
}

func NewClient(
	emailProviderApiKey string,
	logger *logger.Logger,
) (*Client, error) {
	if emailProviderApiKey == "" {
		return nil, errors.New("email service api key cannot be empty")
	}

	return &Client{
		client: resend.NewClient(emailProviderApiKey),
		logger: logger,
	}, nil
}

func (c *Client) SendEmail(
	recipient string,
	templateName Template,
	data map[string]string,
) error {
	tmplPath := fmt.Sprintf("templates/emails/%s.html", templateName)

	tmplContent, err := emailTemplates.ReadFile(tmplPath)
	if err != nil {
		return fmt.Errorf(
			"failed to read email template %s: %w",
			templateName,
			err,
		)
	}

	tmpl, err := template.New(string(templateName)).Parse(string(tmplContent))
	if err != nil {
		return fmt.Errorf(
			"failed to parse email template %s: %w",
			templateName,
			err,
		)
	}

	var subject bytes.Buffer
	if err := tmpl.ExecuteTemplate(&subject, "subject", data); err != nil {
		return fmt.Errorf(
			"failed to execute email subject %s: %w",
			templateName,
			err,
		)
	}

	var body bytes.Buffer
	if err := tmpl.ExecuteTemplate(&body, "body", data); err != nil {
		return fmt.Errorf(
			"failed to execute email body %s: %w",
			templateName,
			err,
		)
	}

	params := &resend.SendEmailRequest{
		From:    "Codec-Lens <onboarding@resend.dev>",
		To:      []string{recipient},
		Subject: subject.String(),
		Html:    body.String(),
	}

	if _, err := c.client.Emails.Send(params); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
