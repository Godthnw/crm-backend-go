package domain

import "time"

type Customer struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name" validate:"required"`
	Email     string    `json:"email" db:"email" validate:"required,email"`
	Phone     string    `json:"phone" db:"phone"`
	Company   string    `json:"company" db:"company"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CustomerRepository interface {
	Create(customer *Customer) error
	GetByID(id string) (*Customer, error)
	GetAll(limit, offset int) ([]*Customer, error)
	Update(customer *Customer) error
	Delete(id string) error
}
