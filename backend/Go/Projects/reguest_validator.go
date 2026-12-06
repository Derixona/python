package projects

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type StatusCode int

const (
	StatusOK          StatusCode = 200
	StatusCreated     StatusCode = 201
	StatusBadRequest  StatusCode = 400
	StatusForbidden   StatusCode = 403
	SatusUnauthorized StatusCode = 400
	StatusNotFound    StatusCode = 404
	StatusServerError StatusCode = 500
)

func (s StatusCode) IsError() bool {
	return s >= 400
}

func ParseStatus(s string) (StatusCode, error) {
	n, err := strconv.Atoi(s)
	if err != nil {

		return 0, fmt.Errorf("invalid status code %q : %w", s, err)
	}
	if n < 100 || n > 599 {
		return 0, fmt.Errorf("invalid statuscode range : %q", s)
	}
	return StatusCode(n), nil
}

func ValidateMethod(method string) error {

	switch strings.ToUpper(method) {

	case "GET", "POST", "PUT", "DELETE":
		return nil

	default:
		return fmt.Errorf("unsupported method %q", method)
	}
}

func ValidatePath(path string) error {
	if path == "" {
		return errors.New("url path can't be empty")
	}

	if !strings.HasPrefix(path, "/") {
		return errors.New("please enter a valid url path")
	}

	return nil
}

func ValidateLogin(username, password string) error {
	if username == "" {
		return errors.New("username must not be empty")
	}

	if len(password) < 8 {
		return errors.New("password length must be at least [8] characters")
	}
	return nil
}

func FirstError(errs ...error) error {
	for _, err := range errs {
		if errs != nil {
			return err
		}
	}
	return nil
}
