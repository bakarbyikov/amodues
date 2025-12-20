package userService

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/Domenick1991/students/internal/models"
)

func (s *UserService) validateInfo(userInfo []*models.UserInfo) error {
	for _, info := range userInfo {
		if !s.isValidEmail(info.Email) {
			return fmt.Errorf("Email %v is not correct", info.Email)
		}
		if len(info.Name) < s.minNameLen || len(info.Name) > s.maxNameLen {
			return fmt.Errorf(
				"Name length must be between %v and %v characters",
				s.minNameLen,
				s.maxNameLen,
			)
		}
	}
	return nil
}

func (s *UserService) isValidEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	if len(parts[1]) == 0 || len(parts[1]) > 253 {
		return false
	}

	return true
}
