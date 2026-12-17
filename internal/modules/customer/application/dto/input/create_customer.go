package input

// CreateCustomerInput reúne os dados recebidos para cadastrar um cliente.
// São textos simples: a validação é feita pelos value objects.

type CreateCustomerInput struct {
	Name  string
	Email string
	Phone string
}