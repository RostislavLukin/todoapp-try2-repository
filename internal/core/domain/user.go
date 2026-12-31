package domain

import (
	"fmt"
	"regexp"
	core_errors "todoapp-try2/internal/core/errors"
)

type User struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func NewUser(
	id int,
	version int,
	fullName string,
	phoneNumber *string,
) User {
	return User{
		ID:          id,
		Version:     version,
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}

func NewUserUninitialized(
	fullName string,
	phoneNumber *string,
) User {
	return NewUser(
		UninitializedUserID,
		UninitializedUserVersion,
		fullName,
		phoneNumber,
	)
}

func (u *User) Validate() error {
	fullNameLength := len([]rune(u.FullName))

	if fullNameLength < 3 || fullNameLength > 100 {
		return fmt.Errorf(
			"'full_name' length=%d: must be between 1 and 100 symbols: %w",
			fullNameLength,
			core_errors.ErrInvalidArgument,
		)
	}

	if u.PhoneNumber != nil {
		phoneNumberLength := len([]rune(*u.PhoneNumber))

		if phoneNumberLength < 10 || phoneNumberLength > 15 {
			return fmt.Errorf(
				"'phone_nubmer' length=%d: must between 10 and 15 symbols: %w",
				phoneNumberLength,
				core_errors.ErrInvalidArgument,
			)
		}

		re := regexp.MustCompile(`^\+[0-9]+$`)

		if !re.MatchString(*u.PhoneNumber) {
			return fmt.Errorf(
				"invalid 'phone_nubmer' format=%s: %w",
				*u.PhoneNumber,
				core_errors.ErrInvalidArgument,
			)
		}
	}

	return nil
}
