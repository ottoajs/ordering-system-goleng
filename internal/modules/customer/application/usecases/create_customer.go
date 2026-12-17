package usecases

import (
	"context"
	"fmt"

	"ordering-system-goleng/internal/modules/customer/application/dto/input"
	"ordering-system-goleng/internal/modules/customer/application/dto/output"
	"ordering-system-goleng/internal/modules/customer/application/ports/outbound"
	"ordering-system-goleng/internal/modules/customer/domain"
	"ordering-system-goleng/internal/modules/customer/domain/entities"
	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"
)

// CreateCustomer é o caso de uso que cadastra um cliente.
type CreateCustomer struct {
	// repository é a porta: o caso de uso não sabe qual banco existe atrás dela.
	repository outbound.CustomerRepository
}

// NewCreateCustomer cria o caso de uso com o repositório recebido.
func NewCreateCustomer(repository outbound.CustomerRepository) *CreateCustomer {
	return &CreateCustomer{repository: repository}
}

// Execute realiza o cadastro e devolve os dados do cliente criado.
func (uc *CreateCustomer) Execute(
	ctx context.Context,
	in input.CreateCustomerInput,
) (output.CustomerOutput, error) {
	// 1. Valida os dados recebidos.
	name, err := valueobjects.NewCustomerName(in.Name)
	if err != nil {
		return output.CustomerOutput{}, err
	}

	email, err := valueobjects.NewEmail(in.Email)
	if err != nil {
		return output.CustomerOutput{}, err
	}

	phone, err := valueobjects.NewPhone(in.Phone)
	if err != nil {
		return output.CustomerOutput{}, err
	}

	// 2. Confere se o e-mail já está em uso.
	exists, err := uc.repository.ExistsByEmail(ctx, email)
	if err != nil {
		// %w acrescenta contexto e preserva o erro original.
		return output.CustomerOutput{}, fmt.Errorf("check customer email: %w", err)
	}
	if exists {
		return output.CustomerOutput{}, domain.ErrEmailAlreadyExists
	}

	// 3. Cria a entidade.
	customer, err := entities.NewCustomer(name, email, phone)
	if err != nil {
		return output.CustomerOutput{}, err
	}

	// 4. Salva o cliente.
	if err := uc.repository.Save(ctx, customer); err != nil {
		return output.CustomerOutput{}, fmt.Errorf("save customer: %w", err)
	}

	return output.NewCustomerOutput(customer), nil
}