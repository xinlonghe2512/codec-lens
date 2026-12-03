package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	errs "github.com/xinlonghe2512/codec-lens/internal/errs"
)

type Validatable interface {
	Validate() error
}

type CustomValidationError struct {
	Field   string
	Message string
}

type CustomValidationErrors []CustomValidationError

func (c CustomValidationErrors) Error() string {
	return "Validation failed"
}

// BindAndValidate decodes the JSON request body and validates the payload.
func BindAndValidate(r *http.Request, payload Validatable) error {
	if err := json.NewDecoder(r.Body).Decode(payload); err != nil {
		return errs.NewBadRequestError(
			"Invalid request body",
			false,
			nil,
			nil,
			nil,
		)
	}

	if msg, fieldErrors := validateStruct(payload); fieldErrors != nil {
		return errs.NewBadRequestError(
			msg,
			true,
			nil,
			fieldErrors,
			nil,
		)
	}

	return nil
}

func validateStruct(v Validatable) (string, []errs.FieldError) {
	if err := v.Validate(); err != nil {
		return extractValidationErrors(err)
	}

	return "", nil
}

func extractValidationErrors(err error) (string, []errs.FieldError) {
	var fieldErrors []errs.FieldError

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		for _, fieldErr := range validationErrors {
			field := strings.ToLower(fieldErr.Field())
			var msg string

			switch fieldErr.Tag() {
			case "required":
				msg = "is required"
			case "min":
				if fieldErr.Type().Kind() == reflect.String {
					msg = fmt.Sprintf("must be at least %s characters", fieldErr.Param())
				} else {
					msg = fmt.Sprintf("must be at least %s", fieldErr.Param())
				}
			case "max":
				if fieldErr.Type().Kind() == reflect.String {
					msg = fmt.Sprintf("must not exceed %s characters", fieldErr.Param())
				} else {
					msg = fmt.Sprintf("must not exceed %s", fieldErr.Param())
				}
			case "oneof":
				msg = fmt.Sprintf("must be one of: %s", fieldErr.Param())
			case "email":
				msg = "must be a valid email address"
			case "e164":
				msg = "must be a valid phone number with country code"
			case "uuid":
				msg = "must be a valid UUID"
			case "uuidList":
				msg = "must be a comma-separated list of valid UUIDs"
			case "dive":
				msg = "some items are invalid"
			default:
				msg = fmt.Sprintf("%s: %s", field, fieldErr.Tag())
			}

			fieldErrors = append(fieldErrors, errs.FieldError{
				Field: field,
				Error: msg,
			})
		}

		return "Validation failed", fieldErrors
	}

	var customErrors CustomValidationErrors
	if errors.As(err, &customErrors) {
		for _, customErr := range customErrors {
			fieldErrors = append(fieldErrors, errs.FieldError{
				Field: strings.ToLower(customErr.Field),
				Error: customErr.Message,
			})
		}

		return "Validation failed", fieldErrors
	}

	return err.Error(), nil
}

func isCustomValidationErrors(err error) bool {
	_, ok := err.(CustomValidationErrors)
	return ok
}

var uuidRegex = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

func IsValidUUID(uuid string) bool {
	return uuidRegex.MatchString(uuid)
}
