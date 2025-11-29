package dto

type RegisterRequest struct {
	Name, Email, PhoneNumber, Password string
}

type LoginRequest struct {
	Email, Password string
}