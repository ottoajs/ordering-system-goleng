package valueobjects_test

import (
	"strings"
	"testing"

	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewCustomerName testa a criação do nome em vários cenários.
func TestNewCustomerName(t *testing.T) {
	// "ã" ocupa 2 bytes, mas deve contar como 1 caractere.
	maxName := strings.Repeat("ã", 150)

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "valid name", input: "Otto Agnelo", want: "Otto Agnelo"},
		{name: "trims spaces", input: " Otto Agnelo ", want: "Otto Agnelo"},
		{name: "maximum length", input: maxName, want: maxName},
		{name: "empty", input: "", wantErr: valueobjects.ErrEmptyCustomerName},
		{name: "only spaces", input: "  ", wantErr: valueobjects.ErrEmptyCustomerName},
		{name: "too long", input: maxName + "a", wantErr: valueobjects.ErrCustomerNameTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, err := valueobjects.NewCustomerName(tt.input)

			// Quando wantErr é nil, confirma que não houve erro.
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, name.String())
		})
	}
}