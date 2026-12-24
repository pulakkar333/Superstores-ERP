package actions

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// refuse explains to the person why a rule stopped their change.
func refuse(message string) error {
	return invalid("action", message)
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
