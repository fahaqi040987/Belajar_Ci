package service

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type CustomerAuthService struct {
	queries *generated.Queries
}

func NewCustomerAuthService(q *generated.Queries) *CustomerAuthService {
	return &CustomerAuthService{queries: q}
}

type CustomerSession struct {
	ID          int32
	Email       string
	NamaLengkap string
}

func (s *CustomerAuthService) Register(ctx context.Context, email, password, namaLengkap, phone string) (int64, error) {
	_, err := s.queries.GetCustomerByEmail(ctx, email)
	if err == nil {
		return 0, fmt.Errorf("email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("hash password: %w", err)
	}

	result, err := s.queries.CreateCustomer(ctx, generated.CreateCustomerParams{
		Email:       email,
		Password:    string(hash),
		NamaLengkap: namaLengkap,
		Phone:       phone,
	})
	if err != nil {
		return 0, fmt.Errorf("create customer: %w", err)
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (s *CustomerAuthService) Login(ctx context.Context, email, password string) (*CustomerSession, error) {
	customer, err := s.queries.GetCustomerByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	return &CustomerSession{
		ID:          customer.ID,
		Email:       customer.Email,
		NamaLengkap: customer.NamaLengkap,
	}, nil
}

func (s *CustomerAuthService) GetProfile(ctx context.Context, id int32) (generated.GetCustomerByIDRow, error) {
	return s.queries.GetCustomerByID(ctx, id)
}

func (s *CustomerAuthService) UpdateProfile(ctx context.Context, id int32, namaLengkap, phone string) error {
	return s.queries.UpdateCustomerProfile(ctx, generated.UpdateCustomerProfileParams{
		NamaLengkap: namaLengkap,
		Phone:       phone,
		ID:          id,
	})
}

func (s *CustomerAuthService) UpdatePassword(ctx context.Context, id int32, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	return s.queries.UpdateCustomerPassword(ctx, generated.UpdateCustomerPasswordParams{
		Password: string(hash),
		ID:       id,
	})
}
