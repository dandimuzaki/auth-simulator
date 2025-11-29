package handler

import (
	"fmt"

	"github.com/dandimuzaki/auth-simulator/cmd/dto"
	"github.com/dandimuzaki/auth-simulator/service"
)

type UserHandler interface {
	Register(req dto.RegisterRequest) string
	Login(req dto.LoginRequest) string
}

type userHandler struct {
	service service.UserService
}

func NewUserHandler(s service.UserService) UserHandler {
	return &userHandler{s}
}

func (h *userHandler) Register(req dto.RegisterRequest) string {
	_, errList := h.service.Register(req)
	if errList != nil {
		msg := "\033[31m[FAILED] Account is failed to register: \n"
		for _, e := range errList {
			msg = msg + "- " + fmt.Sprintf("%v", e) + "\n"
		}
		return msg + "\033[0m"
	}

	return "\033[32m[SUCCESS] Account successfully registered\033[0m"
}

func (h *userHandler) Login(req dto.LoginRequest) string {
	_, err := h.service.Login(req)
	if err != nil {
		msg := "\033[31m[FAILED] Failed to login: "
		msg = msg + fmt.Sprintf("%v", err) + "\n\033[0m"
		return msg
	}

	return "\033[32m[SUCCESS] Account successfully logged in\033[0m"
}