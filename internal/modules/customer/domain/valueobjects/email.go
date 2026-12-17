
package valueobjects

import (
	"errors"
	"net/mail"
	"strings"
)

var (
	ErrEmptyEmail   = errors.New("email cannot be empty")
	ErrInvalidEmail = errors.New("invalid email")
)

// Email representa um endereço de e-mail válido.
type Email struct {
	value string
}

// NewEmail cria um Email após validar seu endereço.
func NewEmail(value string) (Email, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return Email{}, ErrEmptyEmail
	}

	// Um endereço de e-mail não pode ultrapassar 254 bytes.
	if len(value) > 254 {
		return Email{}, ErrInvalidEmail
	}

	// Não permite espaços ou caracteres de controle internos.
	for _, char := range value {
		if char <= 32 || char == 127 {
			return Email{}, ErrInvalidEmail
		}
	}

	// Exige exatamente um caractere @.
	if strings.Count(value, "@") != 1 {
		return Email{}, ErrInvalidEmail
	}

	parts := strings.SplitN(value, "@", 2)
	localPart := parts[0]
	domain := parts[1]

	// A parte local não pode ultrapassar 64 bytes.
	if len(localPart) == 0 || len(localPart) > 64 {
		return Email{}, ErrInvalidEmail
	}

	// Exige um domínio com pelo menos dois segmentos.
	if !strings.Contains(domain, ".") {
		return Email{}, ErrInvalidEmail
	}

	// Valida a estrutura do endereço.
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return Email{}, ErrInvalidEmail
	}

	// Valida os caracteres permitidos na parte local.
	if !isValidLocalPart(localPart) {
		return Email{}, ErrInvalidEmail
	}

	// Valida a estrutura do domínio.
	if !isValidDomain(domain) {
		return Email{}, ErrInvalidEmail
	}

	return Email{
		value: value,
	}, nil
}

// isValidLocalPart valida a parte local do endereço.
func isValidLocalPart(value string) bool {
	if strings.HasPrefix(value, ".") ||
		strings.HasSuffix(value, ".") ||
		strings.Contains(value, "..") {
		return false
	}

	for _, char := range value {
		if char >= 'a' && char <= 'z' {
			continue
		}

		if char >= 'A' && char <= 'Z' {
			continue
		}

		if char >= '0' && char <= '9' {
			continue
		}

		if strings.ContainsRune("!#$%&'*+-/=?^_`{|}~.", char) {
			continue
		}

		return false
	}

	return true
}

// isValidDomain valida os segmentos do domínio.
func isValidDomain(value string) bool {
	if len(value) == 0 || len(value) > 253 {
		return false
	}

	labels := strings.Split(value, ".")

	if len(labels) < 2 {
		return false
	}

	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return false
		}

		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}

		for _, char := range label {
			if (char >= 'a' && char <= 'z') ||
				(char >= 'A' && char <= 'Z') ||
				(char >= '0' && char <= '9') ||
				char == '-' {
				continue
			}

			return false
		}
	}

	return true
}

// Value retorna o endereço de e-mail.
func (e Email) Value() string {
	return e.value
}
