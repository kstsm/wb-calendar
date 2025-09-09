package apperrors

import "errors"

// ErrEventAlreadyExists возвращается при попытке создать событие, которое уже существует.
var ErrEventAlreadyExists = errors.New("event already exists")

// ErrEventNotFound возвращается, если событие не найдено.
var ErrEventNotFound = errors.New("event not found")
