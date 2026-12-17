package valueobjects

import (
	"errors"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

// defaultPhoneRegion é o país usado quando o número vem sem "+".
const defaultPhoneRegion = "BR"

// ErrInvalidPhone indica que o telefone não é válido.
var ErrInvalidPhone = errors.New("invalid phone number")

// Phone representa um telefone válido.
type Phone struct {
	value string
}

// NewPhone valida o número e o converte para o padrão internacional E.164.
func NewPhone(value string) (Phone, error) {
	value = strings.TrimSpace(value)

	// Interpreta o texto como telefone.
	number, err := phonenumbers.Parse(value, defaultPhoneRegion)
	if err != nil || !phonenumbers.IsValidNumber(number) {
		return Phone{}, ErrInvalidPhone
	}

	return Phone{value: phonenumbers.Format(number, phonenumbers.E164)}, nil
}

// String retorna o telefone, por exemplo "+5511999998888".
func (p Phone) String() string {
	return p.value
}