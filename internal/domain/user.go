package domain

import "errors"

var ErrValidation = errors.New("некорректные данные")

type User struct {
	ID        int64
	Username  string
	FirstName string
}
