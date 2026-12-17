package usecases_test

import (
	"context"
	"errors"
	"testing"

	"ordering-system-goleng/internal/modules/customer/application/dto/input"
	"ordering-system-goleng/internal/modules/customer/application/usecases"
	"ordering-system-goleng/internal/modules/customer/domain"
	"ordering-system-goleng/internal/modules/customer/domain/entities"
	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRepository imita o banco de dados durante os testes.
type fakeRepository struct {
	exists    bool
	existsErr error
	saveErr   error
	saved     *entities.Customer
}

// ExistsByEmail devolve a resposta configurada no teste.
func (f *fakeRepository) ExistsByEmail(_ context.Context, _ valueobjects.Email) (bool, error) {
	return f.exists, f.existsErr
}

// Save guarda o cliente na memória, se não houver erro configurado.
func (f *fakeRepository) Save(_ context.Context, customer *entities.Customer) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = customer
	return nil
}

// TestCreateCustomer testa o sucesso e as falhas do cadastro.
func TestCreateCustomer(t *testing.T) {
	errDatabase := errors.New("database unavailable")
	valid := input.CreateCustomerInput{
		Name:  "Otto Agnelo",
		Email: "otto@email.com",
		Phone: "12999999999",
	}
	invalid := valid
	invalid.Email = "invalido"

	tests := []struct {
		name    string
		input   input.CreateCustomerInput
		repo    fakeRepository
		wantErr error
	}{
		{name: "success", input: valid},
		{name: "invalid email", input: invalid, wantErr: valueobjects.ErrInvalidEmail},
		{name: "duplicated email", input: valid, repo: fakeRepository{exists: true}, wantErr: domain.ErrEmailAlreadyExists},
		{name: "check fails", input: valid, repo: fakeRepository{existsErr: errDatabase}, wantErr: errDatabase},
		{name: "save fails", input: valid, repo: fakeRepository{saveErr: errDatabase}, wantErr: errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := usecases.NewCreateCustomer(&tt.repo)

			result, err := useCase.Execute(context.Background(), tt.input)

			require.ErrorIs(t, err, tt.wantErr)

			// Em caso de erro, nada pode ter sido salvo.
			if tt.wantErr != nil {
				assert.Nil(t, tt.repo.saved)
				return
			}

			require.NotNil(t, tt.repo.saved)
			assert.Equal(t, tt.repo.saved.ID(), result.ID)
			assert.Equal(t, "+5512999999999", result.Phone)
		})
	}
}