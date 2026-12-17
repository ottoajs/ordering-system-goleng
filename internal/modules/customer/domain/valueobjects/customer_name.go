package valueobjects

import (
	"errors"
	"strings"
)

var ErrEmptyCustomerName = errors.New("customer name cannot be empty")

// CustomerName representa o nome de um cliente.
type CustomerName struct {
	value string
}

// NewCustomerName cria um CustomerName válido.
func NewCustomerName(value string) (CustomerName, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return CustomerName{}, ErrEmptyCustomerName
	}

	return CustomerName{
		value: value,
	}, nil
}

// Value retorna o valor do nome.
func (n CustomerName) Value() string {
	return n.value
}
