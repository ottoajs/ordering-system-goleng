package valueobjects

import (
	"errors"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

var ErrInvalidPhone = errors.New("invalid phone number")

// Phone representa um número telefônico válido.
type Phone struct {
	value string
}

// NewPhone cria um novo Value Object Phone,
// validando e normalizando o número para E.164.
func NewPhone(value string) (Phone, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return Phone{}, ErrInvalidPhone
	}

	// Analisa o telefone utilizando a biblioteca.
	number, err := phonenumbers.Parse(value, "")
	if err != nil {
		return Phone{}, ErrInvalidPhone
	}

	// Valida o número telefônico.
	if !phonenumbers.IsValidNumber(number) {
		return Phone{}, ErrInvalidPhone
	}

	// Normaliza para o formato internacional E.164.
	formatted := phonenumbers.Format(
		number,
		phonenumbers.E164,
	)

	return Phone{
		value: formatted,
	}, nil
}

// String retorna o telefone no formato E.164.
func (p Phone) String() string {
	return p.value
}
