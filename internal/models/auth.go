package models

// RegisterRequest is submitted to create a new account
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// LoginRequest is submitted to authenticate an existing account
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse is returned after a successful register/login
type AuthResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}