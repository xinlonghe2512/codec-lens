package config

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/xinlonghe2512/codec-lens/internal/util/env"
)

type Config struct {
	ApplicationConfig   ApplicationConfig
	BackgroundJobConfig BackgroundJobConfig
	ServerConfig        ServerConfig
	DatabaseConfig      DatabaseConfig
	AuthConfig          AuthConfig
	IntegrationConfig   IntegrationConfig
}

type ApplicationConfig struct {
	Name           string `validate:"required"`
	Version        string `validate:"required"`
	ApiVersion     int    `validate:"required"`
	Environment    string `validate:"required"`
	ContextTimeout int    `validate:"required"`
}

type BackgroundJobConfig struct {
	BackgroundJobWorkers   int `validate:"required"`
	BackgroundJobQueueSize int `validate:"required"`
}

type ServerConfig struct {
	Port               int      `validate:"gt=0,lte=65535"`
	ReadTimeout        int      `validate:"gt=0"`
	WriteTimeout       int      `validate:"gt=0"`
	IdleTimeout        int      `validate:"gt=0"`
	CORSAllowedOrigins []string `validate:"min=1,dive,required"`
}

type DatabaseConfig struct {
	Host            string `validate:"required"`
	Port            int
	Username        string
	Password        string
	Driver          string `validate:"required,oneof=sqlite postgres mysql"`
	Dsn             string `validate:"required"`
	BusyTimeout     string `validate:"required"`
	JournalMode     string `validate:"required"`
	SSLMode         string
	MaxOpenConns    int `validate:"gt=0"`
	MaxIdleConns    int `validate:"gte=0"`
	ConnMaxLifetime int `validate:"gte=0"`
	ConnMaxIdleTime int `validate:"gte=0"`
	PingTimeout     int `validate:"gt=0"`
}

type AuthConfig struct {
	JwtSecretKey          string `validate:"required,min=32"`
	JwtAccessTokenTTL     int    `validate:"required,gt=0"`
	JwtIssuer             string `validate:"required"`
	JwtAudience           string `validate:"required"`
	RefreshTokenEnabled   bool
	JwtRefreshTokenTTL    int `validate:"required_if=RefreshTokenEnabled true,gt=0"`
	PasswordMinLength     int `validate:"required,gt=0"`
	PasswordMaxLength     int `validate:"required,gt=0"`
	LoginMaxAttempts      int `validate:"required,gt=0"`
	LoginLockoutDuration  int `validate:"required,gt=0"`
	EmailVerifiedRequired bool
}

type IntegrationConfig struct {
	ResendAPIKey string `validate:"required"`
}

func LoadConfig() (Config, error) {
	environment := env.GetString("APPLICATION_ENVIRONMENT", "development")

	jwtSecret := env.GetString("AUTH_JWT_SECRET_KEY", "")

	// Only allow a fallback secret outside production.
	if strings.TrimSpace(jwtSecret) == "" {
		if strings.EqualFold(environment, "production") {
			return Config{}, fmt.Errorf(
				"AUTH_JWT_SECRET_KEY must be configured in production",
			)
		}

		jwtSecret = "codec-lens-development-only-secret-do-not-use-in-production"
	}

	// Require at least 32 bytes of secret material.
	if len([]byte(jwtSecret)) < 32 {
		return Config{}, fmt.Errorf(
			"AUTH_JWT_SECRET_KEY must contain at least 32 bytes",
		)
	}

	config := Config{
		ApplicationConfig: ApplicationConfig{
			Name:           env.GetString("APPLICATION_NAME", "codec-lens"),
			Version:        env.GetString("APPLICATION_VERSION", "1.0.0"),
			ApiVersion:     env.GetInt("APPLICATION_API_VERSION", 1),
			Environment:    environment,
			ContextTimeout: env.GetInt("APPLICATION_CONTEXT_TIMEOUT", 30),
		},
		BackgroundJobConfig: BackgroundJobConfig{
			BackgroundJobWorkers:   env.GetInt("BACKGROUND_JOB_WORKERS", 5),
			BackgroundJobQueueSize: env.GetInt("BACKGROUND_JOB_QUEUE_SIZE", 100),
		},
		ServerConfig: ServerConfig{
			Port:         env.GetInt("SERVER_HTTP_PORT", 8080),
			ReadTimeout:  env.GetInt("SERVER_READ_TIMEOUT", 30),
			WriteTimeout: env.GetInt("SERVER_WRITE_TIMEOUT", 30),
			IdleTimeout:  env.GetInt("SERVER_IDLE_TIMEOUT", 60),
			CORSAllowedOrigins: env.GetStringSlice(
				"SERVER_CORS_ALLOWED_ORIGINS",
				[]string{"http://localhost:3000"},
			),
		},
		DatabaseConfig: DatabaseConfig{
			Host:            env.GetString("DATABASE_HOST", "localhost"),
			Port:            env.GetInt("DATABASE_PORT", 0),
			Username:        env.GetString("DATABASE_USERNAME", ""),
			Password:        env.GetString("DATABASE_PASSWORD", ""),
			Driver:          env.GetString("DATABASE_DRIVER", "sqlite"),
			Dsn:             env.GetString("DATABASE_DSN", "codec-lens.db"),
			BusyTimeout:     env.GetString("DATABASE_BUSY_TIMEOUT", "5000"),
			JournalMode:     env.GetString("DATABASE_JOURNAL_MODE", "WAL"),
			SSLMode:         env.GetString("DATABASE_SSL_MODE", "disable"),
			MaxOpenConns:    env.GetInt("DATABASE_MAX_OPEN_CONNS", 1),
			MaxIdleConns:    env.GetInt("DATABASE_MAX_IDLE_CONNS", 1),
			ConnMaxLifetime: env.GetInt("DATABASE_CONN_MAX_LIFETIME", 5),
			ConnMaxIdleTime: env.GetInt("DATABASE_CONN_MAX_IDLE_TIME", 30),
			PingTimeout:     env.GetInt("DATABASE_PING_TIMEOUT", 5),
		},
		AuthConfig: AuthConfig{
			JwtSecretKey:          jwtSecret,
			JwtAccessTokenTTL:     env.GetInt("AUTH_JWT_ACCESS_TOKEN_TTL_IN_MINUTES", 15),
			JwtIssuer:             env.GetString("AUTH_JWT_ISSUER", "codec-lens"),
			JwtAudience:           env.GetString("AUTH_JWT_AUDIENCE", "codec-lens-api"),
			RefreshTokenEnabled:   env.GetBool("AUTH_REFRESH_TOKEN_ENABLED", false),
			JwtRefreshTokenTTL:    env.GetInt("AUTH_JWT_REFRESH_TOKEN_TTL_IN_HOURS", 168),
			PasswordMinLength:     env.GetInt("AUTH_PASSWORD_MIN_LENGTH", 8),
			PasswordMaxLength:     env.GetInt("AUTH_PASSWORD_MAX_LENGTH", 72),
			LoginMaxAttempts:      env.GetInt("AUTH_MAX_LOGIN_ATTEMPTS", 5),
			LoginLockoutDuration:  env.GetInt("AUTH_LOGIN_LOCKOUT_DURATION_IN_MINUTES", 15),
			EmailVerifiedRequired: env.GetBool("AUTH_EMAIL_VERIFIED_REQUIRED", false),
		},
		IntegrationConfig: IntegrationConfig{
			ResendAPIKey: env.GetString("INTEGERATION_RESEND_API_KEY", ""),
		},
	}

	validate := validator.New()

	if err := validate.Struct(config); err != nil {
		return Config{}, fmt.Errorf(
			"configuration validation failed: %w",
			err,
		)
	}

	return config, nil
}

func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"file:%s?_pragma=busy_timeout(%s)&_pragma=journal_mode(%s)",
		c.Dsn,
		c.BusyTimeout,
		c.JournalMode,
	)
}
