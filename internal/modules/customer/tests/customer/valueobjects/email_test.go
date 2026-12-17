package valueobjects_test

import (
	"errors"
	"strings"
	"testing"

	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"
)

// TestNewEmail testa todos os cenários de criação e validação do Email.
func TestNewEmail(t *testing.T) {
	maxLengthDomain := strings.Repeat("a", 63) + "." +
		strings.Repeat("b", 63) + "." +
		strings.Repeat("c", 61)

	maxLengthEmail := strings.Repeat("a", 64) + "@" + maxLengthDomain

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		// CENÁRIOS DE E-MAILS VÁLIDOS.

		{
			// Deve criar um e-mail convencional.
			name:  "ShouldCreateEmailWithValidAddress",
			input: "john@example.com",
			want:  "john@example.com",
		},
		{
			// Deve aceitar letras maiúsculas e minúsculas.
			name:  "ShouldCreateEmailWithUppercaseLetters",
			input: "John@Example.com",
			want:  "John@Example.com",
		},
		{
			// Deve aceitar números na parte local.
			name:  "ShouldCreateEmailWithNumbers",
			input: "john123@example.com",
			want:  "john123@example.com",
		},
		{
			// Deve aceitar pontos na parte local.
			name:  "ShouldCreateEmailWithDots",
			input: "john.doe@example.com",
			want:  "john.doe@example.com",
		},
		{
			// Deve aceitar hífens na parte local.
			name:  "ShouldCreateEmailWithHyphen",
			input: "john-doe@example.com",
			want:  "john-doe@example.com",
		},
		{
			// Deve aceitar aliases com +.
			name:  "ShouldCreateEmailWithPlusAlias",
			input: "john+orders@example.com",
			want:  "john+orders@example.com",
		},
		{
			// Deve aceitar subdomínios.
			name:  "ShouldCreateEmailWithSubdomain",
			input: "john@mail.example.com",
			want:  "john@mail.example.com",
		},
		{
			// Deve aceitar caracteres especiais permitidos.
			name:  "ShouldCreateEmailWithAllowedSpecialCharacters",
			input: "john_doe!#$%&'*+-/=?^_`{|}~@example.com",
			want:  "john_doe!#$%&'*+-/=?^_`{|}~@example.com",
		},
		{
			// Deve aceitar uma parte local com exatamente 64 bytes.
			name:  "ShouldCreateEmailWithMaximumLocalPartLength",
			input: strings.Repeat("a", 64) + "@example.com",
			want:  strings.Repeat("a", 64) + "@example.com",
		},
		{
			// Deve aceitar um endereço com exatamente 254 bytes.
			name:  "ShouldCreateEmailWithMaximumAddressLength",
			input: maxLengthEmail,
			want:  maxLengthEmail,
		},

		// CENÁRIOS DE NORMALIZAÇÃO.

		{
			// Deve remover espaços antes do endereço.
			name:  "ShouldTrimLeadingSpaces",
			input: "   john@example.com",
			want:  "john@example.com",
		},
		{
			// Deve remover espaços depois do endereço.
			name:  "ShouldTrimTrailingSpaces",
			input: "john@example.com   ",
			want:  "john@example.com",
		},
		{
			// Deve remover espaços antes e depois do endereço.
			name:  "ShouldTrimLeadingAndTrailingSpaces",
			input: "   john@example.com   ",
			want:  "john@example.com",
		},

		// CENÁRIOS DE E-MAILS VAZIOS.

		{
			// Deve retornar erro quando o e-mail estiver vazio.
			name:    "ShouldReturnErrorWhenEmailIsEmpty",
			input:   "",
			wantErr: valueobjects.ErrEmptyEmail,
		},
		{
			// Deve retornar erro quando houver apenas espaços.
			name:    "ShouldReturnErrorWhenEmailContainsOnlySpaces",
			input:   "     ",
			wantErr: valueobjects.ErrEmptyEmail,
		},

		// CENÁRIOS DE FORMATOS INVÁLIDOS.

		{
			// Deve rejeitar um endereço sem @.
			name:    "ShouldReturnErrorWhenEmailHasNoAt",
			input:   "johnexample.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar um endereço sem usuário.
			name:    "ShouldReturnErrorWhenEmailHasNoLocalPart",
			input:   "@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar um endereço sem domínio.
			name:    "ShouldReturnErrorWhenEmailHasNoDomain",
			input:   "john@",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar múltiplos caracteres @.
			name:    "ShouldReturnErrorWhenEmailHasMultipleAt",
			input:   "john@@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar domínio sem ponto.
			name:    "ShouldReturnErrorWhenDomainHasNoDot",
			input:   "john@example",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar domínio sem extensão.
			name:    "ShouldReturnErrorWhenDomainHasNoExtension",
			input:   "john@example.",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar domínio iniciado com ponto.
			name:    "ShouldReturnErrorWhenDomainStartsWithDot",
			input:   "john@.example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar pontos consecutivos no domínio.
			name:    "ShouldReturnErrorWhenDomainHasConsecutiveDots",
			input:   "john@example..com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar hífen no início do segmento do domínio.
			name:    "ShouldReturnErrorWhenDomainLabelStartsWithHyphen",
			input:   "john@-example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar hífen no final do segmento do domínio.
			name:    "ShouldReturnErrorWhenDomainLabelEndsWithHyphen",
			input:   "john@example-.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar caracteres inválidos no domínio.
			name:    "ShouldReturnErrorWhenDomainHasInvalidCharacters",
			input:   "john@exa_mple.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar espaços internos.
			name:    "ShouldReturnErrorWhenEmailHasInternalSpaces",
			input:   "john doe@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar nomes de exibição.
			name:    "ShouldReturnErrorWhenEmailHasDisplayName",
			input:   "John Doe <john@example.com>",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar múltiplos endereços.
			name:    "ShouldReturnErrorWhenEmailHasMultipleAddresses",
			input:   "john@example.com,jane@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar comentários.
			name:    "ShouldReturnErrorWhenEmailHasComment",
			input:   "john(comment)@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar caracteres Unicode nesta política ASCII.
			name:    "ShouldReturnErrorWhenEmailHasUnicodeCharacters",
			input:   "josé@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar quebras de linha.
			name:    "ShouldReturnErrorWhenEmailHasNewline",
			input:   "john\n@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar tabulações.
			name:    "ShouldReturnErrorWhenEmailHasTab",
			input:   "john\t@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar ponto no início da parte local.
			name:    "ShouldReturnErrorWhenLocalPartStartsWithDot",
			input:   ".john@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar ponto no final da parte local.
			name:    "ShouldReturnErrorWhenLocalPartEndsWithDot",
			input:   "john.@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar pontos consecutivos na parte local.
			name:    "ShouldReturnErrorWhenLocalPartHasConsecutiveDots",
			input:   "john..doe@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar aspas na parte local.
			name:    "ShouldReturnErrorWhenLocalPartHasQuotes",
			input:   "\"john\"@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},

		// CENÁRIOS DE LIMITES.

		{
			// Deve rejeitar uma parte local com mais de 64 bytes.
			name:    "ShouldReturnErrorWhenLocalPartExceedsMaximumLength",
			input:   strings.Repeat("a", 65) + "@example.com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar um endereço com mais de 254 bytes.
			name:    "ShouldReturnErrorWhenEmailExceedsMaximumLength",
			input:   strings.Repeat("a", 64) + "@" + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 63) + "." + strings.Repeat("e", 1),
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar um segmento de domínio com mais de 63 bytes.
			name:    "ShouldReturnErrorWhenDomainLabelExceedsMaximumLength",
			input:   "john@" + strings.Repeat("a", 64) + ".com",
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			// Deve rejeitar um domínio com mais de 253 bytes.
			name:    "ShouldReturnErrorWhenDomainExceedsMaximumLength",
			input:   "john@" + strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 63),
			wantErr: valueobjects.ErrInvalidEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, err := valueobjects.NewEmail(tt.input)

			// Verifica se o erro retornado corresponde ao esperado.
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			// Encerra o teste quando a criação retorna erro.
			if err != nil {
				return
			}

			// Verifica se o valor criado corresponde ao esperado.
			if email.Value() != tt.want {
				t.Errorf("expected email %q, got %q", tt.want, email.Value())
			}
		})
	}
}
