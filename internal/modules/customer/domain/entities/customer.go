package entities

import (
	"errors"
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

// ErrIncompleteCustomer indica que faltou um dado obrigatório.
var ErrIncompleteCustomer = errors.New("customer name, email and phone are required")

// Customer representa um cliente.
// Os campos em minúsculo só podem ser alterados dentro deste pacote.
type Customer struct {
	id        string
	name      valueobjects.CustomerName
	email     valueobjects.Email
	phone     valueobjects.Phone
	status    CustomerStatus
	createdAt time.Time
	updatedAt time.Time
}

// NewCustomer cria um cliente ativo, recusando dados vazios.
func NewCustomer(
	name valueobjects.CustomerName,
	email valueobjects.Email,
	phone valueobjects.Phone,
) (*Customer, error) {
	// Compara cada valor com sua versão vazia.
	if name == (valueobjects.CustomerName{}) ||
		email == (valueobjects.Email{}) ||
		phone == (valueobjects.Phone{}) {
		return nil, ErrIncompleteCustomer
	}

	// UTC evita confusão com fusos horários.
	now := time.Now().UTC()

	return &Customer{
		id:        uuid.NewString(),
		name:      name,
		email:     email,
		phone:     phone,
		status:    CustomerStatusActive,
		createdAt: now,
		updatedAt: now,
	}, nil
}

// ID retorna o identificador do cliente.
func (c *Customer) ID() string { return c.id }

// Name retorna o nome.
func (c *Customer) Name() valueobjects.CustomerName { return c.name }

// Email retorna o e-mail.
func (c *Customer) Email() valueobjects.Email { return c.email }

// Phone retorna o telefone.
func (c *Customer) Phone() valueobjects.Phone { return c.phone }

// Status retorna a situação atual.
func (c *Customer) Status() CustomerStatus { return c.status }

// CreatedAt retorna a data de criação.
func (c *Customer) CreatedAt() time.Time { return c.createdAt }

// UpdatedAt retorna a data da última alteração.
func (c *Customer) UpdatedAt() time.Time { return c.updatedAt }

// Activate ativa o cliente.
func (c *Customer) Activate() { c.changeStatus(CustomerStatusActive) }

// Deactivate desativa o cliente.
func (c *Customer) Deactivate() { c.changeStatus(CustomerStatusInactive) }

// changeStatus muda a situação e registra quando isso aconteceu.
func (c *Customer) changeStatus(status CustomerStatus) {
	// Se nada mudou, mantém a data anterior.
	if c.status == status {
		return
	}

	c.status = status
	c.updatedAt = time.Now().UTC()
}