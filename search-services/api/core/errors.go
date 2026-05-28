package core

import "errors"

var ErrBadArguments = errors.New("arguments are not acceptable")
var ErrAlreadyExists = errors.New("resource or task already exists")
var ErrPhraseTooLarge = errors.New("phrase too large")
var ErrAlreadyRunning = errors.New("update already running")
var ErrServiceUnavailable = errors.New("service unavailable")
var ErrUpdateAccepted = errors.New("update accepted")
