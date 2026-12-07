package job

// RegisterHandlers registers all supported background job handlers.
func (s *JobService) RegisterHandlers(
	emailHandler *EmailHandler,
) {
	s.Register(
		JobTypeWelcomeEmail,
		emailHandler.HandleWelcomeEmail,
	)
}
