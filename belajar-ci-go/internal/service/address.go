package service

import (
	"context"
	"fmt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type AddressService struct {
	queries *generated.Queries
}

func NewAddressService(q *generated.Queries) *AddressService {
	return &AddressService{queries: q}
}

func (s *AddressService) Create(ctx context.Context, params generated.CreateAddressParams) (int64, error) {
	result, err := s.queries.CreateAddress(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("create address: %w", err)
	}
	id, _ := result.LastInsertId()
	return id, nil
}

func (s *AddressService) List(ctx context.Context, customerID int32) ([]generated.Address, error) {
	return s.queries.ListAddressesByCustomer(ctx, customerID)
}

func (s *AddressService) Get(ctx context.Context, id, customerID int32) (generated.Address, error) {
	return s.queries.GetAddress(ctx, generated.GetAddressParams{
		ID:         id,
		CustomerID: customerID,
	})
}

func (s *AddressService) Update(ctx context.Context, params generated.UpdateAddressParams) error {
	return s.queries.UpdateAddress(ctx, params)
}

func (s *AddressService) Delete(ctx context.Context, id, customerID int32) error {
	return s.queries.DeleteAddress(ctx, generated.DeleteAddressParams{
		ID:         id,
		CustomerID: customerID,
	})
}

func (s *AddressService) SetDefault(ctx context.Context, id, customerID int32) error {
	if err := s.queries.ClearDefaultAddress(ctx, customerID); err != nil {
		return fmt.Errorf("clear default address: %w", err)
	}
	return s.queries.SetDefaultAddress(ctx, generated.SetDefaultAddressParams{
		ID:         id,
		CustomerID: customerID,
	})
}
