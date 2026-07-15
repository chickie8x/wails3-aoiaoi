package services

import (
	"aoi/model"
	"aoi/utils"
	"database/sql"
	"errors"
)

type AuthService struct {
	db *sql.DB
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

var currentUser *model.UserResponse

const PASSCODE = "12345678"

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{
		db: db,
	}
}

func (a *AuthService) Login(username, password string) (*model.UserResponse, error) {
	// Check if the username exists
	row := a.db.QueryRow("SELECT id, username, role, password, created_at FROM users WHERE username = ?", username)
	var user model.User
	err := row.Scan(&user.ID, &user.Username, &user.Role, &user.Password, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// Verify password
	passwordMatch := utils.CheckPasswordHash(password, user.Password)
	if !passwordMatch {
		return nil, errors.New("invalid password")
	}

	userResponse := &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
	currentUser = userResponse
	return userResponse, nil
}

func (a *AuthService) CreateUser(username, password, role string) (*model.UserResponse, error) {

	//check if username already exists
	var count int
	err := a.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("username already exists")
	}

	// Hash the password
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	// Insert the user into the database
	_, err = a.db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", username, hashedPassword, role)
	if err != nil {
		return nil, err
	}

	// Get the user from the database
	row := a.db.QueryRow("SELECT id, username, role, password, created_at FROM users WHERE username = ?", username)
	var user model.User
	err = row.Scan(&user.ID, &user.Username, &user.Role, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	userResponse := &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
	currentUser = userResponse
	return userResponse, nil
}

func (a *AuthService) Logout() *AuthResponse {
	currentUser = nil
	return &AuthResponse{
		Success: true,
		Message: "Logged out successfully",
	}
}

func (a *AuthService) FirstRun() bool {
	var count int
	err := a.db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if err != nil {
		return false
	}
	if count == 0 {
		return true
	}
	return false
}

func (a *AuthService) GetCurrentUser() *model.UserResponse {
	if currentUser == nil {
		return nil
	}
	return currentUser
}

func (a *AuthService) CheckFirstRun() bool {
	var count int
	err := a.db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if err != nil {
		return false
	}
	if count == 0 {
		return true
	}
	return false
}

func (a *AuthService) VerifyPasscode(passcode string) bool {
	return passcode == PASSCODE
}

func (a *AuthService) Initialize(username, password string) (*model.UserResponse, error) {
	return a.CreateUser(username, password, "admin")
}
