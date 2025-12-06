package repository

import (
	"database/sql"
	"time"

	"github.com/Godthnw/crm-backend-go/internal/domain"

	"github.com/google/uuid"
)

type PostgresCustomerRepository struct {
	db *sql.DB
}

func NewPostgresCustomerRepository(db *sql.DB) *PostgresCustomerRepository {
	return &PostgresCustomerRepository{db: db}
}

func (r *PostgresCustomerRepository) Create(customer *domain.Customer) error {
	customer.ID = uuid.New().String()
	customer.CreatedAt = time.Now()
	customer.UpdatedAt = time.Now()

	query := `INSERT INTO customers (id, name, email, phone, company, status, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(query, customer.ID, customer.Name, customer.Email,
		customer.Phone, customer.Company, customer.Status, customer.CreatedAt, customer.UpdatedAt)

	return err
}

func (r *PostgresCustomerRepository) GetByID(id string) (*domain.Customer, error) {
	customer := &domain.Customer{}
	query := `SELECT id, name, email, phone, company, status, created_at, updated_at
			  FROM customers WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(&customer.ID, &customer.Name, &customer.Email,
		&customer.Phone, &customer.Company, &customer.Status, &customer.CreatedAt, &customer.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return customer, err
}

func (r *PostgresCustomerRepository) GetAll(limit, offset int) ([]*domain.Customer, error) {
	query := `SELECT id, name, email, phone, company, status, created_at, updated_at
			  FROM customers ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []*domain.Customer
	for rows.Next() {
		customer := &domain.Customer{}
		err := rows.Scan(&customer.ID, &customer.Name, &customer.Email,
			&customer.Phone, &customer.Company, &customer.Status, &customer.CreatedAt, &customer.UpdatedAt)
		if err != nil {
			return nil, err
		}
		customers = append(customers, customer)
	}

	return customers, nil
}

func (r *PostgresCustomerRepository) Update(customer *domain.Customer) error {
	customer.UpdatedAt = time.Now()
	query := `UPDATE customers SET name=$1, email=$2, phone=$3, company=$4, status=$5, updated_at=$6
			  WHERE id=$7`

	_, err := r.db.Exec(query, customer.Name, customer.Email, customer.Phone,
		customer.Company, customer.Status, customer.UpdatedAt, customer.ID)

	return err
}

func (r *PostgresCustomerRepository) Delete(id string) error {
	query := `DELETE FROM customers WHERE id=$1`
	_, err := r.db.Exec(query, id)
	return err
}
