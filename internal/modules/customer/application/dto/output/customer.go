package output

import (
	"time"

	"ordering-system-goleng/internal/modules/customer/domain/entities"
)

// CustomerOutput representa os dados de um cliente devolvidos pela aplicação.
type CustomerOutput struct {
	ID        string
	Name      string
	Email     string
	Phone     string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewCustomerOutput converte a entidade em um DTO de saída.
func NewCustomerOutput(customer *entities.Customer) CustomerOutput {
	return CustomerOutput{
		ID:        customer.ID(),
		Name:      customer.Name().String(),
		Email:     customer.Email().String(),
		Phone:     customer.Phone().String(),
		Status:    string(customer.Status()),
		CreatedAt: customer.CreatedAt(),
		UpdatedAt: customer.UpdatedAt(),
	}
}