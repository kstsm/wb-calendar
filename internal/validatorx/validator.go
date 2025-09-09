package validatorx

import "github.com/go-playground/validator/v10"

// ValidatorI интерфейс для валидации структур.
type ValidatorI interface {
	Struct(s interface{}) error
}

// Validator структура-обёртка для validator.Validate.
type Validator struct {
	validate *validator.Validate
}

// NewValidator возвращает новый объект ValidatorI.
func NewValidator() ValidatorI {
	return &Validator{
		validate: validator.New(),
	}
}

// Struct проверяет переданную структуру на соответствие тегам validate.
func (d *Validator) Struct(s interface{}) error {
	return d.validate.Struct(s)
}
