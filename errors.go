package main

import "fmt"

const (
	NotFoundCode = 400
)

type KeyNotFoundError struct {
	Msg string
}

func (err KeyNotFoundError) Error() string {
	return fmt.Sprintf("[Error %d]: key '%s' not found in store", NotFoundCode, err.Msg)
}
