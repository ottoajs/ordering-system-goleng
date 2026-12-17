package valueobjects_test

import (
	"strings"
	"testing"

	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewEmail testa a criação e a validação do e-mail.
func TestNewEmail(t *testing.T) {
	// strings.Repeat repete um texto várias vezes.
	label := strings.Repeat("a", 63)
	maxLocal := strings.Repeat("a", 64)
	// Este e-mail tem exatamente 254 bytes.
	maxEmail := maxLocal + "@" + label + "." + label + "." + strings.Repeat("c", 61)

	// E-mails válidos: o texto recebido e o resultado esperado.
	valid := []struct {
		name  string
		input string
		want  string
	}{
		{"simple", "john@example.com", "john@example.com"},
		{"lowercases only the domain", "John@Example.COM", "John@example.com"},
		{"numbers", "john123@example.com", "john123@example.com"},
		{"dot", "john.doe@example.com", "john.doe@example.com"},
		{"hyphen", "john-doe@example.com", "john-doe@example.com"},
		{"plus alias", "john+orders@example.com", "john+orders@example.com"},
		{"subdomain", "john@mail.example.com", "john@mail.example.com"},
		{"special characters", "a_!#$%&'*+-/=?^`{|}~@example.com", "a_!#$%&'*+-/=?^`{|}~@example.com"},
		{"maximum local part", maxLocal + "@example.com", maxLocal + "@example.com"},
		{"maximum address", maxEmail, maxEmail},
		{"surrounding spaces", "   john@example.com   ", "john@example.com"},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			email, err := valueobjects.NewEmail(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.want, email.String())
		})
	}

	// E-mails inválidos: o nome do cenário e o texto recebido.
	invalid := map[string]string{
		"no at":                  "johnexample.com",
		"no local part":          "@example.com",
		"no domain":              "john@",
		"two ats":                "john@@example.com",
		"domain without dot":     "john@example",
		"domain ends with dot":   "john@example.",
		"domain starts with dot": "john@.example.com",
		"domain double dot":      "john@example..com",
		"label starts hyphen":    "john@-example.com",
		"label ends hyphen":      "john@example-.com",
		"underscore in domain":   "john@exa_mple.com",
		"internal space":         "john doe@example.com",
		"display name":           "John Doe <john@example.com>",
		"two addresses":          "john@example.com,jane@example.com",
		"comment":                "john(comment)@example.com",
		"accent":                 "josé@example.com",
		"newline":                "john\n@example.com",
		"tab":                    "john\t@example.com",
		"local starts with dot":  ".john@example.com",
		"local ends with dot":    "john.@example.com",
		"local double dot":       "john..doe@example.com",
		"quotes":                 `"john"@example.com`,
		"local too long":         maxLocal + "a@example.com",
		"address too long":       maxEmail + "c",
		"label too long":         "john@" + label + "a.com",
	}

	for name, input := range invalid {
		t.Run(name, func(t *testing.T) {
			email, err := valueobjects.NewEmail(input)

			require.ErrorIs(t, err, valueobjects.ErrInvalidEmail)
			assert.Empty(t, email.String())
		})
	}

	// E-mails vazios têm um erro próprio.
	for _, input := range []string{"", "     "} {
		t.Run("empty", func(t *testing.T) {
			_, err := valueobjects.NewEmail(input)

			require.ErrorIs(t, err, valueobjects.ErrEmptyEmail)
		})
	}
}