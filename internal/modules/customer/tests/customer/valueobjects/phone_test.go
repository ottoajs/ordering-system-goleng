package valueobjects_test

import (
	"testing"

	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewPhone testa a validação e a normalização do telefone.
func TestNewPhone(t *testing.T) {
	// Cada item da lista é um cenário de teste.
	tests := []struct {
		name    string // nome do cenário
		input   string // texto recebido
		want    string // telefone esperado
		wantErr error  // erro esperado (nil = sem erro)
	}{
		// Telefones válidos.
		{name: "mobile", input: "+5511998765432", want: "+5511998765432"},
		{name: "landline", input: "+551132345678", want: "+551132345678"},
		{name: "formatted mobile", input: "+55 (11) 99876-5432", want: "+5511998765432"},
		{name: "formatted landline", input: "+55 (11) 3234-5678", want: "+551132345678"},
		{name: "without country code", input: "11998765432", want: "+5511998765432"},
		{name: "surrounding spaces", input: "  11998765432  ", want: "+5511998765432"},

		// Telefones inválidos.
		{name: "empty", input: "", wantErr: valueobjects.ErrInvalidPhone},
		{name: "only spaces", input: "   ", wantErr: valueobjects.ErrInvalidPhone},
		{name: "invalid DDD", input: "+5500998765432", wantErr: valueobjects.ErrInvalidPhone},
		{name: "invalid number for country", input: "+3411998765432", wantErr: valueobjects.ErrInvalidPhone},
		{name: "incomplete mobile", input: "+551198765432", wantErr: valueobjects.ErrInvalidPhone},
		{name: "letters", input: "+55 (11) ABCDE-5432", wantErr: valueobjects.ErrInvalidPhone},
	}

	for _, tt := range tests {
		// t.Run executa cada cenário separadamente.
		t.Run(tt.name, func(t *testing.T) {
			phone, err := valueobjects.NewPhone(tt.input)

			// Confere se veio o erro esperado.
			require.ErrorIs(t, err, tt.wantErr)

			// Quando há erro, o telefone deve estar vazio.
			assert.Equal(t, tt.want, phone.String())
		})
	}
}