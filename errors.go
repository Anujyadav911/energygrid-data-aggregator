package main

import "errors"

var (
	ErrRateLimit      = errors.New("rate limit exceeded")
	ErrAuth           = errors.New("authentication failed")
	ErrInvalidRequest = errors.New("invalid request")
	ErrServer         = errors.New("internal server error")
)
