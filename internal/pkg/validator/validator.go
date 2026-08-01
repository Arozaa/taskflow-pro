// Package validator wraps go-playground/validator to provide:
//   1. JSON body decoding with size limits
//   2. Struct validation with field-level error messages
//   3. Custom validation rules (e.g., hex colors, slug format)
package validator

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
)

const maxBodyBytes = 8 * 1024 * 1024 // 8 MB

// Validator holds the underlying go-playground validator instance.
// We keep it as a singleton (per dependency injection) because it
// caches struct reflection info — creating it repeatedly is expensive.
type Validator struct {
	v *validator.Validate
}

// New creates and configures a Validator instance with custom rules.
func New() *Validator {
	v := validator.New()

	// Use JSON field names ("email") in error messages instead of
	// Go struct field names ("Email") — much better for API clients.
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Custom rule: alphanum_dash allows alphanumeric + hyphens (for slugs)
	_ = v.RegisterValidation("alphanum_dash", func(fl validator.FieldLevel) bool {
		s := fl.Field().String()
		for _, c := range s {
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
		return true
	})

	return &Validator{v: v}
}

// DecodeAndValidate decodes a JSON request body into dst and validates it.
// Returns an AppError so handlers can return it directly.
//
// Go concept: any is the alias for interface{} since Go 1.18.
// dst must be a pointer to a struct.
func (val *Validator) DecodeAndValidate(r *http.Request, dst any) *apperror.AppError {
	// Limit body size to prevent memory exhaustion attacks.
	r.Body = http.MaxBytesReader(nil, r.Body, maxBodyBytes)
	defer r.Body.Close()

	// Decode JSON. We use a strict decoder that returns an error on unknown
	// fields — helps catch typos in request bodies during development.
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		// io.EOF means the body was empty
		if err == io.EOF {
			return apperror.BadRequest("request body is required", nil)
		}
		return apperror.BadRequest(fmt.Sprintf("invalid JSON: %s", err.Error()), err)
	}

	return val.Validate(dst)
}

// Validate runs struct validation rules and returns field-level errors.
func (val *Validator) Validate(dst any) *apperror.AppError {
	if err := val.v.Struct(dst); err != nil {
		// Cast to ValidationErrors to get field-level detail.
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			details := make(map[string]string, len(validationErrors))
			for _, fe := range validationErrors {
				details[fe.Field()] = humanizeError(fe)
			}
			return apperror.Unprocessable("validation failed", details)
		}
		return apperror.BadRequest("invalid input", err)
	}
	return nil
}

// humanizeError converts a validator.FieldError into a readable message.
func humanizeError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("minimum length is %s", fe.Param())
	case "max":
		return fmt.Sprintf("maximum length is %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", strings.ReplaceAll(fe.Param(), " ", ", "))
	case "url":
		return "must be a valid URL"
	case "hexcolor":
		return "must be a valid hex color (e.g., #FF5733)"
	case "alphanum":
		return "must contain only letters and numbers"
	case "alphanum_dash":
		return "must contain only lowercase letters, numbers, and hyphens"
	case "lowercase":
		return "must be lowercase"
	default:
		return fmt.Sprintf("failed validation: %s", fe.Tag())
	}
}
