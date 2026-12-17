package valueobjects

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// maxCustomerNameLength é o máximo de caracteres do nome.
const maxCustomerNameLength = 150

var (
	// ErrEmptyCustomerName indica que o nome veio vazio.
	ErrEmptyCustomerName = errors.New("customer name cannot be empty")
	// ErrCustomerNameTooLong indica que o nome passou do limite.
	ErrCustomerNameTooLong = errors.New("customer name is too long")
)

// CustomerName representa o nome de um cliente.
type CustomerName struct {
	value string
}

// NewCustomerName cria um nome válido.
func NewCustomerName(value string) (CustomerName, error) {
	// Remove espaços do começo e do fim.
	value = strings.TrimSpace(value)

	if value == "" {
		return CustomerName{}, ErrEmptyCustomerName
	}

	// Conta caracteres, não bytes: "ã" conta como um só.
	if utf8.RuneCountInString(value) > maxCustomerNameLength {
		return CustomerName{}, ErrCustomerNameTooLong
	}

	return CustomerName{value: value}, nil
}

// String retorna o nome como texto.
func (n CustomerName) String() string {
	return n.value
}