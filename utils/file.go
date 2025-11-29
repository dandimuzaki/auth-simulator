package utils

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/dandimuzaki/auth-simulator/model"
)

const userFilePath = "data/user.json"

// Check directory and file
func EnsureUserFile() error {
	_, err := os.Stat(userFilePath)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll("data", 0755); err != nil {
			return err
		}
		return os.WriteFile(userFilePath, []byte("[]"), 0644)
	}
	return nil
}

// Read file
func ReadUserFromFile() ([]model.User, error) {
	if err := EnsureUserFile(); err != nil {
		return nil, err
	}

	bytes, err := os.ReadFile(userFilePath)
	if err != nil {
		return nil, err
	}

	var userList []model.User
	if err := json.Unmarshal(bytes, &userList); err != nil {
		return nil, err
	}

	return userList, nil
}

// Write file
func WriteUserToFile(userList []model.User) error {
	bytes, err := json.MarshalIndent(userList, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(userFilePath, bytes, 0644)
}
