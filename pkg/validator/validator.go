package validator

import (
	"errors"
	"fibo/internal/common"
	"fmt"
	"github.com/go-playground/validator/v10"
	"reflect"
	"strings"
)

type ValidationErrors struct {
	Errors []common.FieldError
}

func (v *ValidationErrors) Error() string {
	parts := make([]string, 0, len(v.Errors))
	for _, e := range v.Errors {
		parts = append(parts, e.Field+": "+e.Message)
	}
	return "validation error: " + strings.Join(parts, ", ")
}

// Validator is the public interface used by the app.
type Validator interface {
	Validate(i interface{}) error
}

type DefaultValidator struct {
	validate *validator.Validate
}

// NewValidator creates and configures a validator instance.
func NewValidator() Validator {
	v := validator.New()

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := fld.Tag.Get("json")
		if name == "" {
			return fld.Name
		}

		if idx := strings.Index(name, ","); idx != -1 {
			name = name[:idx]
		}
		return name
	})

	// add custom validations di sini bila perlu
	// v.RegisterValidation("password", passwordValidationFunc)

	return &DefaultValidator{validate: v}
}

func (v *DefaultValidator) Validate(i interface{}) error {
	if i == nil {
		return nil
	}

	if err := v.validate.Struct(i); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			fieldErrors := make([]common.FieldError, 0, len(ve))
			// fe.Field() will be mapped to JSON tag because of RegisterTagNameFunc
			for _, fe := range ve {
				// build human friendly message (you can localize this later)
				fieldErrors = append(fieldErrors, common.FieldError{
					Field:     fe.Field(),
					Message:   buildErrorMessage(fe),
					Condition: fe.Tag(),
				})
			}
			return &ValidationErrors{Errors: fieldErrors}
		}
		return fmt.Errorf("validation failed: %w", err)
	}
	return nil
}

// buildErrorMessage creates a readable message from a response.FieldError.
// Customize messages per tag if you need i18n/translation.
func buildErrorMessage(fe validator.FieldError) string {
	field := fe.Field()
	switch fe.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email address"
	case "min":
		return field + " must be at least " + fe.Param() + " characters"
	case "max":
		return field + " must be at most " + fe.Param() + " characters"
	case "gte":
		return field + " must be greater than or equal to " + fe.Param()
	case "lte":
		return field + " must be less than or equal to " + fe.Param()
	case "oneof":
		return field + " must be one of: " + fe.Param()
	case "uuid":
		return field + " must be a valid UUID"
	case "url":
		return field + " must be a valid URL"
	default:
		return field + " is invalid"
	}
}
