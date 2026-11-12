package domain

import "errors"

var ErrValidation = errors.New("некорректные данные")

type User struct {
	ID        int64
	Username  string
	FirstName string
}

type UserStats struct {
	Total, New7, PreviousNew7             int64
	ActiveToday, Active7, PreviousActive7 int64
	Places7, Dishes7, Ratings7            int64
	Sources                               []SourceCount
}

type SourceCount struct {
	Name  string
	Users int64
}
