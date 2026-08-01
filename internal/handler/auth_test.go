package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Arozaa/taskflow-pro/internal/handler"
	"github.com/Arozaa/taskflow-pro/internal/pkg/validator"
)

// TestRenderJSON verifies that the JSON helper writes the correct status and body.
func TestRenderJSON(t *testing.T) {
	w := httptest.NewRecorder()

	payload := map[string]string{"message": "hello"}
	handler.JSON(w, http.StatusOK, payload)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if body["message"] != "hello" {
		t.Errorf("expected body message 'hello', got %q", body["message"])
	}
}

// TestValidatorDecodeInvalidJSON verifies the validator rejects malformed JSON.
func TestValidatorDecodeInvalidJSON(t *testing.T) {
	val := validator.New()

	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{invalid json`))
	r.Header.Set("Content-Type", "application/json")

	var dst struct {
		Name string `json:"name" validate:"required"`
	}

	appErr := val.DecodeAndValidate(r, &dst)
	if appErr == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

// TestValidatorMissingRequiredField verifies validation catches missing required fields.
func TestValidatorMissingRequiredField(t *testing.T) {
	val := validator.New()

	// Empty body — "name" is required
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{}`))
	r.Header.Set("Content-Type", "application/json")

	var dst struct {
		Name string `json:"name" validate:"required"`
	}

	appErr := val.DecodeAndValidate(r, &dst)
	if appErr == nil {
		t.Fatal("expected validation error, got nil")
	}
	if appErr.Code != "UNPROCESSABLE_ENTITY" {
		t.Errorf("expected UNPROCESSABLE_ENTITY, got %q", appErr.Code)
	}
}

// TestValidatorEmailFormat verifies email validation works.
func TestValidatorEmailFormat(t *testing.T) {
	val := validator.New()

	body := `{"email": "not-an-email", "password": "pass12345", "username": "user1", "full_name": "Test User"}`
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	r.Header.Set("Content-Type", "application/json")

	type Req struct {
		Email    string `json:"email"     validate:"required,email"`
		Password string `json:"password"  validate:"required,min=8"`
		Username string `json:"username"  validate:"required"`
		FullName string `json:"full_name" validate:"required"`
	}
	var dst Req

	appErr := val.DecodeAndValidate(r, &dst)
	if appErr == nil {
		t.Fatal("expected error for invalid email format, got nil")
	}
}
