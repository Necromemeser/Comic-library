package core

import "errors"

var ErrBadArguments = errors.New("arguments are not acceptable")
var ErrAlreadyExists = errors.New("resource or task already exists")
var ErrNotFound = errors.New("resource is not found")
var ErrPhraseTooLarge = errors.New("phrase too large")
var ErrAlreadyRunning = errors.New("update already running")
