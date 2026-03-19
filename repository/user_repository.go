package repository

import (
	"fb-clone/models"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// In-memory storage for testing (will be replaced with real DB later)
var existingEmails = make(map[string]bool)
var usersByEmail = make(map[string]*models.User)
var nextUserID = 1

func CreateUser(req models.CreateUserRequest) (*models.User, error) {
	// Check for duplicate email
	if existingEmails[req.Email] {
		return nil, fmt.Errorf("email already exists")
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &models.User{
		ID:           nextUserID,
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}

	// Store user
	existingEmails[req.Email] = true
	usersByEmail[req.Email] = user
	nextUserID++

	return user, nil
}

func Login(req models.LoginRequest) (*models.User, error) {
	// Check if user exists
	user, exists := usersByEmail[req.Email]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	// Check password
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("invalid password")
	}

	return user, nil
}

// ResetTestStorage clears in-memory storage for tests
func ResetTestStorage() {
	existingEmails = make(map[string]bool)
	usersByEmail = make(map[string]*models.User)
	posts = make(map[int]*models.Post)
	follows = make(map[string]*models.Follow)
	likes = make(map[string]*models.Like)
	comments = make(map[int]*models.Comment)
	notifications = make(map[int]*models.Notification)
	nextUserID = 1
	nextPostID = 1
	nextCommentID = 1
	nextNotificationID = 1
}
