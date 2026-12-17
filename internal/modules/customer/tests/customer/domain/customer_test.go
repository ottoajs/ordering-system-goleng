package valueobjects

import (
	"testing"
	"time"

	entities "ordering-system-goleng/internal/modules/customer/domain/entities"
	valueobjects "ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCustomer(t *testing.T) {
	// Arrange
	name, err :=valueobjects.NewCustomerName("Otto Agnelo")
	require.NoError(t, err)

	email, err :=valueobjects.NewEmail("otto@email.com")
	require.NoError(t, err)

	phone, err :=valueobjects.NewPhone("+5512999999999")
	require.NoError(t, err)

	// Act
	customer, err := entities.NewCustomer(name, email, phone)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, customer)

	assert.NotEmpty(t, customer.ID)
	assert.True(t, uuid.Validate(customer.ID) == nil)

	assert.Equal(t, "Otto Agnelo", customer.Name.Value())
	assert.Equal(t, "otto@email.com", customer.Email.Value())
	assert.Equal(t, "+5512999999999", customer.Phone.String())
	assert.Equal(t, entities.CustomerStatusActive, customer.Status)

	assert.False(t, customer.CreatedAt.IsZero())
	assert.False(t, customer.UpdatedAt.IsZero())
	assert.WithinDuration(
		t,
		customer.CreatedAt,
		customer.UpdatedAt,
		time.Second,
	)
}
