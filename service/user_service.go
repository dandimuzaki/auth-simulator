package service

import (
	"errors"

	"github.com/dandimuzaki/auth-simulator/cmd/dto"
	"github.com/dandimuzaki/auth-simulator/model"
	"github.com/dandimuzaki/auth-simulator/utils"
)

type UserService interface {
	Register(req dto.RegisterRequest) (model.User, []error)
	Login(req dto.LoginRequest) (model.User, error)
}

type userService struct{}

func NewUserService() UserService {
	return &userService{}
}

func (u *userService) Register(req dto.RegisterRequest) (model.User, []error) {
	// Validate input field
	var errList []error
	errList = append(errList, utils.ValidateEmail(req.Email)...)
	errList = append(errList, utils.ValidatePhoneNumber(req.PhoneNumber)...)
	errList = append(errList, utils.ValidatePassword(req.Password)...)

	if len(errList) > 0 {
		return model.User{}, errList
	}

	// Read user list from file
	userList, err := utils.ReadUserFromFile()
	if err != nil {
		return model.User{}, []error{err}
	}

	// Check if email is already registered
	for _, u := range userList {
		if u.Email == req.Email {
			return model.User{}, []error{errors.New("email is already registered. please try login instead")}
		}
	}

	// Generate simple ID (max ID + 1)
	newID := uint(1)
	for _, t := range userList {
		if uint(t.ID) >= newID {
			newID = t.ID + 1
		}
	}

	// Create new user
	newUser := model.User{newID, req.Name, req.Email, req.PhoneNumber, req.Password}

	// Add new user to user list
	userList = append(userList, newUser)

	// Write updated user list to file
	errWrite := utils.WriteUserToFile(userList)
	if errWrite != nil {
		return model.User{}, []error{errWrite}
	}

	return newUser, nil
}

func (u *userService) Login(req dto.LoginRequest) (model.User, error) {
	// Read user list from file
	userList, err := utils.ReadUserFromFile()
	if err != nil {
		return model.User{}, err
	}

	// Check if email is already registered
	found := false
	var user model.User
	for _, u := range userList {
		if u.Email == req.Email {
			found = true
			user = u
		}
	}

	if !found {
		return model.User{}, errors.New("account not found. please register first")
	}

	// Check if password is correct
	if req.Password != user.Password {
		return model.User{}, errors.New("password wrong. please try again")
	}

	return user, nil
}