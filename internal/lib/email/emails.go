package email

func (client *Client) SendWelcomeEmail(
	recipient string,
	username string,
) error {
	data := map[string]string{
		"Username": username,
	}

	return client.SendEmail(
		recipient,
		TemplateWelcome,
		data,
	)
}
