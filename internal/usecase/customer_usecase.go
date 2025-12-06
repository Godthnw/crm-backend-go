package usecase

import (
	"errors"

	"github.com/Godthnw/crm-backend-go/internal/domain"
)

type CustomerUseCase struct {
	repo domain.CustomerRepository
}

func NewCustomerUseCase(repo domain.CustomerRepository) *CustomerUseCase {
	return &CustomerUseCase{repo: repo}
}

func (uc *CustomerUseCase) CreateCustomer(customer *domain.Customer) error {
	if customer.Name == "" || customer.Email == "" {
		return errors.New("name and email are required")
	}
	return uc.repo.Create(customer)
}

func (uc *CustomerUseCase) GetCustomer(id string) (*domain.Customer, error) {
	return uc.repo.GetByID(id)
}

func (uc *CustomerUseCase) ListCustomers(limit, offset int) ([]*domain.Customer, error) {
	return uc.repo.GetAll(limit, offset)
}

func (uc *CustomerUseCase) UpdateCustomer(customer *domain.Customer) error {
	existing, err := uc.repo.GetByID(customer.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("customer not found")
	}
	return uc.repo.Update(customer)
}

func (uc *CustomerUseCase) DeleteCustomer(id string) error {
	return uc.repo.Delete(id)
}
