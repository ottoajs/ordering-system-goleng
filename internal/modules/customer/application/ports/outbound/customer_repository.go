package outbound

import (
	"context"

	"ordering-system-goleng/internal/modules/customer/domain/entities"
	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"
)

// CustomerRopository define o que a aplicação precisa
// para guardar e consultar clientes.
//
// O context permite cancelar a operação ou limitar o tempo dela.
type CustomerRepository interface {
	// Save grava um cliente novo.
	// Se o e-mail já estiver em uso, deve retornar
	// domain.ErrEmailAlreadyExists.
	Save(ctx context.Context, customer *entities.Customer) error

	// ExistsByEmail informa se já existe um cliente com o e-mail.
	ExistsByEmail(ctx context.Context, email valueobjects.Email) (bool, error)
}