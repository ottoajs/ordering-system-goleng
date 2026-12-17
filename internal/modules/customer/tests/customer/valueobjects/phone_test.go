package valueobjects

import (
	"testing"

	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewPhone verifica a criação do Value Object Phone,
// garantindo que telefones válidos sejam aceitos e que
// telefones inválidos sejam rejeitados.
func TestNewPhone(t *testing.T) {

	// Define os diferentes cenários que serão utilizados
	// para testar a validação e normalização dos telefones.
	tests := []struct {
		// name identifica o cenário do teste.
		name string

		// input representa o telefone recebido pelo construtor.
		input string

		// expected representa o telefone esperado após
		// a normalização para o formato E.164.
		expected string

		// expectError indica se o cenário deve retornar um erro.
		expectError bool
	}{
		{
			// Verifica a aceitação de um telefone celular brasileiro.
			name:     "valid Brazilian mobile phone",
			input:    "+5511998765432",
			expected: "+5511998765432",
		},
		{
			// Verifica a aceitação de um telefone fixo brasileiro.
			name:     "valid Brazilian landline",
			input:    "+551132345678",
			expected: "+551132345678",
		},
		{
			// Verifica se um celular com máscara é normalizado
			// corretamente para o formato E.164.
			name:     "mobile phone with formatting",
			input:    "+55 (11) 99876-5432",
			expected: "+5511998765432",
		},
		{
			// Verifica se um telefone fixo com máscara é
			// normalizado corretamente para o formato E.164.
			name:     "landline with formatting",
			input:    "+55 (11) 3234-5678",
			expected: "+551132345678",
		},
		{
			// Verifica se o construtor rejeita um telefone vazio.
			name:        "empty phone",
			input:       "",
			expectError: true,
		},
		{
			// Verifica se o construtor rejeita um DDD inexistente.
			name:        "invalid DDD",
			input:       "+5500998765432",
			expectError: true,
		},
		{
			// Verifica se o construtor rejeita um código de país
			// diferente do código internacional brasileiro (+55).
			name:        "invalid country code",
			input:       "+3411998765432",
			expectError: true,
		},
		{
			// Verifica se um celular com quantidade insuficiente
			// de dígitos é rejeitado.
			name:        "incomplete mobile phone",
			input:       "+551198765432",
			expectError: true,
		},
		{
			// Verifica se caracteres alfabéticos são rejeitados
			// durante a validação do telefone.
			name:        "invalid characters",
			input:       "+55 (11) ABCDE-5432",
			expectError: true,
		},
		{
			// Verifica se o construtor rejeita telefones
			// que não possuem o código internacional do país.
			name:        "phone without country code",
			input:       "11998765432",
			expectError: true,
		},
	}

	// Percorre todos os cenários definidos na tabela de testes.
	for _, tt := range tests {

		// Executa cada cenário de forma independente,
		// permitindo identificar exatamente qual teste falhou.
		t.Run(tt.name, func(t *testing.T) {

			// Tenta criar um novo Value Object Phone
			// utilizando o telefone informado no cenário.
			phone, err := valueobjects.NewPhone(tt.input)

			// Verifica se o resultado corresponde ao comportamento
			// esperado para cenários que devem retornar erro.
			if tt.expectError {
				assert.Error(t, err)

				// Encerra este cenário porque não há necessidade
				// de verificar o telefone quando ocorreu o erro esperado.
				return
			}

			// Garante que nenhum erro foi retornado para
			// os telefones considerados válidos.
			require.NoError(t, err)

			// Verifica se o telefone retornado corresponde
			// exatamente ao formato E.164 esperado.
			assert.Equal(t, tt.expected, phone.String())
		})
	}
}
