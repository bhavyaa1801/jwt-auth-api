package main

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Message string `json:"message,omitempty"`
	Token   string `json:"token,omitempty"`
}

type User struct {
	ID       int
	Username string
	Password string
}

type ProfileResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}