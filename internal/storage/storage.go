package storage

import "errors"

var (
	ErrURLNotFound = errors.New("url not found")
	ErrAliasTaken  = errors.New("alias already taken")
)
