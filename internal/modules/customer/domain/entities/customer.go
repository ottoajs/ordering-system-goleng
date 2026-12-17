package entities

import (
	"time"

	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/google/uuid"
)

// CustomerStatus representa a situação atual de um cliente.
type CustomerStatus string

const (
	// CustomerStatusActive indica que o cliente está ativo.
	CustomerStatusActive CustomerStatus = "active"

	// CustomerStatusInactive indica que o cliente está inativo.
	CustomerStatusInactive CustomerStatus = "inactive"
)

// Customer representa um cliente dentro do domínio do sistema.
type Customer struct {
	ID        string
	Name      valueobjects.CustomerName
	Email     valueobjects.Email
	Phone     valueobjects.Phone
	Status    CustomerStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewCustomer cria uma nova entidade Customer com os dados recebidos.
//
// A função gera um identificador único, define o status inicial
// como ativo e registra as datas de criação e atualização.
//
// Retorna o cliente criado e um erro caso futuramente alguma
// regra de validação impeça sua criação.
func NewCustomer(
	name valueobjects.CustomerName,
	email valueobjects.Email,
	phone valueobjects.Phone,
) (*Customer, error) {

	now := time.Now()

	customer := &Customer{
		ID:        uuid.NewString(),
		Name:      name,
		Email:     email,
		Phone:     phone,
		Status:    CustomerStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return customer, nil
}
