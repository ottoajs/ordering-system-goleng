package valueobjects

import (
	"errors"
	"strings"
)

const (
	// maxEmailLength é o tamanho máximo do e-mail completo.
	maxEmailLength = 254
	// maxLocalPartLength é o máximo do trecho antes do "@".
	maxLocalPartLength = 64
	// maxDomainLabelLength é o máximo de cada trecho do domínio.
	maxDomainLabelLength = 63
)

var (
	// ErrEmptyEmail indica que o e-mail veio vazio.
	ErrEmptyEmail = errors.New("email cannot be empty")
	// ErrInvalidEmail indica que o formato do e-mail é inválido.
	ErrInvalidEmail = errors.New("invalid email")
)

// Email representa um endereço de e-mail válido.
type Email struct {
	value string
}

// NewEmail valida o texto recebido e cria um Email.
func NewEmail(value string) (Email, error) {
	// Remove espaços do começo e do fim.
	value = strings.TrimSpace(value)

	if value == "" {
		return Email{}, ErrEmptyEmail
	}

	if len(value) > maxEmailLength {
		return Email{}, ErrInvalidEmail
	}

	// Divide no primeiro "@". found será false se não houver "@".
	// Um segundo "@" será recusado na validação do domínio.
	localPart, domain, found := strings.Cut(value, "@")
	if !found || !isValidLocalPart(localPart) || !isValidDomain(domain) {
		return Email{}, ErrInvalidEmail
	}

	// O domínio não diferencia maiúsculas, então salvamos em minúsculas.
	return Email{value: localPart + "@" + strings.ToLower(domain)}, nil
}

// String retorna o endereço de e-mail.
func (e Email) String() string {
	return e.value
}

// isValidLocalPart valida o trecho antes do "@".
func isValidLocalPart(value string) bool {
	if value == "" || len(value) > maxLocalPartLength {
		return false
	}

	// Não pode começar ou terminar com ponto, nem ter dois seguidos.
	if strings.HasPrefix(value, ".") ||
		strings.HasSuffix(value, ".") ||
		strings.Contains(value, "..") {
		return false
	}

	// Confere um caractere por vez.
	for _, char := range value {
		if !isASCIILetterOrDigit(char) &&
			!strings.ContainsRune("!#$%&'*+-/=?^_`{|}~.", char) {
			return false
		}
	}

	return true
}

// isValidDomain valida o trecho depois do "@".
func isValidDomain(value string) bool {
	// Separa "empresa.com.br" em "empresa", "com" e "br".
	labels := strings.Split(value, ".")

	// Exige pelo menos dois trechos.
	if len(labels) < 2 {
		return false
	}

	for _, label := range labels {
		if label == "" || len(label) > maxDomainLabelLength {
			return false
		}

		// Um trecho não pode começar ou terminar com hífen.
		if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}

		for _, char := range label {
			if !isASCIILetterOrDigit(char) && char != '-' {
				return false
			}
		}
	}

	return true
}

// isASCIILetterOrDigit informa se é uma letra sem acento ou um número.
func isASCIILetterOrDigit(char rune) bool {
	return (char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z') ||
		(char >= '0' && char <= '9')
}