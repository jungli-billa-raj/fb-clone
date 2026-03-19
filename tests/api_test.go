package tests

import (
	"bytes"
	"encoding/json"
	"fb-clone/handlers"
	"fb-clone/models"
	"fb-clone/repository"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSignupEndpoint(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Prepare request body
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	body, _ := json.Marshal(userReq)
	req := httptest.NewRequest("POST", "/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handlers.SignupHandler(w, req)

	if status := w.Code; status != http.StatusCreated {
		t.Errorf("Expected status code %v, got %v", http.StatusCreated, status)
	}

	var user models.User
	err := json.Unmarshal(w.Body.Bytes(), &user)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}

	if user.Name != userReq.Name {
		t.Errorf("Expected name %q, got %q", userReq.Name, user.Name)
	}

	if user.Email != userReq.Email {
		t.Errorf("Expected email %q, got %q", userReq.Email, user.Email)
	}

	if user.PasswordHash != "" {
		t.Error("Password hash should not be exposed in response")
	}
}

func TestSignupDuplicateEmail(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create first user
	userReq1 := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	body1, _ := json.Marshal(userReq1)
	req1 := httptest.NewRequest("POST", "/signup", bytes.NewBuffer(body1))
	req1.Header.Set("Content-Type", "application/json")

	w1 := httptest.NewRecorder()
	handlers.SignupHandler(w1, req1)

	if status := w1.Code; status != http.StatusCreated {
		t.Errorf("Expected first request to succeed with status %v, got %v", http.StatusCreated, status)
	}

	// Try to create user with same email
	userReq2 := models.CreateUserRequest{
		Name:     "Jane Doe",
		Email:    "john@example.com",
		Password: "password456",
	}

	body2, _ := json.Marshal(userReq2)
	req2 := httptest.NewRequest("POST", "/signup", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")

	w2 := httptest.NewRecorder()
	handlers.SignupHandler(w2, req2)

	if status := w2.Code; status != http.StatusConflict {
		t.Errorf("Expected status code %v for duplicate email, got %v", http.StatusConflict, status)
	}
}

func TestLoginEndpoint(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	_, err := repository.CreateUser(userReq)
	if err != nil {
		t.Errorf("Expected no error creating user, got %v", err)
		return
	}

	// Prepare login request
	loginReq := models.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}

	body, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handlers.LoginHandler(w, req)

	if status := w.Code; status != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, status)
	}

	var user models.User
	err = json.Unmarshal(w.Body.Bytes(), &user)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}

	if user.Email != loginReq.Email {
		t.Errorf("Expected email %q, got %q", loginReq.Email, user.Email)
	}

	if user.PasswordHash != "" {
		t.Error("Password hash should not be exposed in response")
	}
}

func TestLoginEndpointWrongPassword(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	_, err := repository.CreateUser(userReq)
	if err != nil {
		t.Errorf("Expected no error creating user, got %v", err)
		return
	}

	// Prepare login request with wrong password
	loginReq := models.LoginRequest{
		Email:    "john@example.com",
		Password: "wrongpassword",
	}

	body, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handlers.LoginHandler(w, req)

	if status := w.Code; status != http.StatusUnauthorized {
		t.Errorf("Expected status code %v for wrong password, got %v", http.StatusUnauthorized, status)
	}
}
