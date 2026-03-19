package tests

import (
	"fb-clone/models"
	"fb-clone/repository"
	"testing"
)

func TestCreateUser(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// This test will fail until we implement the user repository
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	user, err := repository.CreateUser(userReq)

	if err != nil {
		t.Errorf("Expected no error creating user, got %v", err)
		return
	}

	if user == nil {
		t.Error("Expected non-nil user")
		return
	}

	if user.Name != userReq.Name {
		t.Errorf("Expected name %q, got %q", userReq.Name, user.Name)
	}

	if user.Email != userReq.Email {
		t.Errorf("Expected email %q, got %q", userReq.Email, user.Email)
	}

	if user.ID <= 0 {
		t.Errorf("Expected positive ID, got %d", user.ID)
	}

	if user.PasswordHash == "" {
		t.Error("Expected password hash to be set")
	}

	if user.PasswordHash == userReq.Password {
		t.Error("Password should be hashed, not stored in plain text")
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create first user
	userReq1 := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	_, err := repository.CreateUser(userReq1)
	if err != nil {
		t.Errorf("Expected no error creating first user, got %v", err)
		return
	}

	// Try to create user with same email
	userReq2 := models.CreateUserRequest{
		Name:     "Jane Doe",
		Email:    "john@example.com", // Same email
		Password: "password456",
	}

	user, err := repository.CreateUser(userReq2)

	// Should fail with duplicate email error
	if err == nil {
		t.Error("Expected error creating user with duplicate email")
		return
	}

	if user != nil {
		t.Error("Expected nil user when duplicate email error occurs")
	}
}

func TestLoginCorrectCredentials(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	createdUser, err := repository.CreateUser(userReq)
	if err != nil {
		t.Errorf("Expected no error creating user, got %v", err)
		return
	}

	// Try to login with correct credentials
	loginReq := models.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}

	user, err := repository.Login(loginReq)

	if err != nil {
		t.Errorf("Expected no error logging in, got %v", err)
		return
	}

	if user == nil {
		t.Error("Expected non-nil user on successful login")
		return
	}

	if user.ID != createdUser.ID {
		t.Errorf("Expected user ID %d, got %d", createdUser.ID, user.ID)
	}

	if user.Email != loginReq.Email {
		t.Errorf("Expected email %q, got %q", loginReq.Email, user.Email)
	}
}

func TestLoginWrongPassword(t *testing.T) {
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

	// Try to login with wrong password
	loginReq := models.LoginRequest{
		Email:    "john@example.com",
		Password: "wrongpassword",
	}

	user, err := repository.Login(loginReq)

	// Should fail with wrong password error
	if err == nil {
		t.Error("Expected error logging in with wrong password")
		return
	}

	if user != nil {
		t.Error("Expected nil user when login fails")
	}
}
