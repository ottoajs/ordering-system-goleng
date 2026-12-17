package entities_test

import (
	"testing"

	"ordering-system-goleng/internal/modules/customer/domain/entities"
	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newValidCustomer cria um cliente para ser usado nos testes.
func newValidCustomer(t *testing.T) *entities.Customer {
	// Helper faz o erro apontar para o teste que chamou a função.
	t.Helper()

	name, err := valueobjects.NewCustomerName("Otto Agnelo")
	require.NoError(t, err)

	email, err := valueobjects.NewEmail("otto@email.com")
	require.NoError(t, err)

	phone, err := valueobjects.NewPhone("+5512999999999")
	require.NoError(t, err)

	customer, err := entities.NewCustomer(name, email, phone)
	require.NoError(t, err)
	require.NotNil(t, customer)

	return customer
}

// TestNewCustomer confere os dados de um cliente recém-criado.
func TestNewCustomer(t *testing.T) {
	customer := newValidCustomer(t)

	assert.NoError(t, uuid.Validate(customer.ID()))
	assert.Equal(t, "Otto Agnelo", customer.Name().String())
	assert.Equal(t, "otto@email.com", customer.Email().String())
	assert.Equal(t, "+5512999999999", customer.Phone().String())
	assert.Equal(t, entities.CustomerStatusActive, customer.Status())
	assert.False(t, customer.CreatedAt().IsZero())
	assert.Equal(t, customer.CreatedAt(), customer.UpdatedAt())
}

// TestNewCustomerWithEmptyData garante que dados vazios são recusados.
func TestNewCustomerWithEmptyData(t *testing.T) {
	customer, err := entities.NewCustomer(
		valueobjects.CustomerName{},
		valueobjects.Email{},
		valueobjects.Phone{},
	)

	require.ErrorIs(t, err, entities.ErrIncompleteCustomer)
	assert.Nil(t, customer)
}

// TestCustomerStatusChange testa desativar e reativar o cliente.
func TestCustomerStatusChange(t *testing.T) {
	customer := newValidCustomer(t)

	customer.Deactivate()
	assert.Equal(t, entities.CustomerStatusInactive, customer.Status())

	customer.Activate()
	assert.Equal(t, entities.CustomerStatusActive, customer.Status())
}