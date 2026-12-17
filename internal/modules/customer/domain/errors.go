package domain

import "errors"

// ErrEmailAlreadyExists indica que já há um cliente com este e-mail.
var ErrEmailAlreadyExists = errors.New("email already exists")