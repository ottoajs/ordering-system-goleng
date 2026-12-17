package customer_name_test

import (
	"testing"

	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCustomerName(t *testing.T) {
	// Arrange
	value := "Otto Agnelo"

	// Act
	name, err := valueobjects.NewCustomerName(value)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, value, name.Value())
}

func TestNewCustomerNameWithEmptyValue(t *testing.T) {
	// Arange
	value := ""

	// Act
	name, err := valueobjects.NewCustomerName(value)

	// Assert
	require.ErrorIs(t, err, valueobjects.ErrEmptyCustomerName)
	assert.Empty(t, name.Value())
}

func TestNewCustomerNameWithWhitespace(t *testing.T) {
	// Arrange
	value := "  "

	// Act
	name, err := valueobjects.NewCustomerName(value)

	// Assert
	require.ErrorIs(t, err, valueobjects.ErrEmptyCustomerName)
	assert.Empty(t, name.Value())
}

func TestNewCustomerNameTrimsWhitespace(t *testing.T) {
	// Arrange
	value := " Otto Agnelo "
	
	// Act
	name, err := valueobjects.NewCustomerName(value)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "Otto Agnelo", name.Value())
}