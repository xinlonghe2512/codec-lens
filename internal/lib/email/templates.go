package email

type Template string

const (
	TemplateWelcome           Template = "welcome"
	TemplatePasswordReset     Template = "password-reset"
	TemplateEmailVerification Template = "email-verification"
)
