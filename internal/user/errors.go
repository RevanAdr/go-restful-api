package user

import "errors"

var ErrNotFound error = errors.New("user not found")
var ErrWrongPassword error = errors.New("wrong password")
var ErrEmailTaken error = errors.New("email already used")
var ErrTokenFailed error = errors.New("could not create token")
