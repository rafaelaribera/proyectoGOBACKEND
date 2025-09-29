package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"inventario/internal/repo"
)

var (
	ErrInvalidType       = errors.New("invalid type")
	ErrInvalidQty        = errors.New("invalid qty")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type Service struct{ repo repo.Repository }

func New(r repo.Repository) *Service { return &Service{repo: r} }

func (s *Service) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *Service) GetProductByID(ctx context.Context, id uuid.UUID) (repo.Product, error) {
	return s.repo.GetProductByID(ctx, id)
}

func (s *Service) CreateProduct(ctx context.Context, sku, name string, price float64, stock int) (uuid.UUID, error) {
	p := repo.Product{SKU: sku, Name: name, Price: price, Stock: stock}
	return s.repo.CreateProduct(ctx, p)
}

func (s *Service) UpdateProduct(ctx context.Context, id uuid.UUID, sku, name string, price float64) error {
	p := repo.Product{ID: id, SKU: sku, Name: name, Price: price}
	return s.repo.UpdateProduct(ctx, p)
}

func (s *Service) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteProduct(ctx, id)
}

type MovementInput struct {
	ProductID uuid.UUID
	Type      string
	Qty       int
}

func (s *Service) RegisterMovement(ctx context.Context, in MovementInput) error {
	if in.Type != "IN" && in.Type != "OUT" {
		return ErrInvalidType
	}
	if in.Qty <= 0 {
		return ErrInvalidQty
	}

	p, err := s.repo.GetProductByID(ctx, in.ProductID)
	if err != nil {
		return err
	}

	newStock := p.Stock
	if in.Type == "OUT" {
		if p.Stock < in.Qty {
			return ErrInsufficientStock
		}
		newStock -= in.Qty
	} else {
		newStock += in.Qty
	}

	m := repo.Movement{ID: uuid.New(), ProductID: in.ProductID, Type: in.Type, Qty: in.Qty}
	return s.repo.Tx(ctx, func(tx repo.Tx) error {
		if err := tx.InsertMovement(ctx, m); err != nil {
			return err
		}
		return tx.UpdateProductStock(ctx, in.ProductID, newStock)
	})
}

func (s *Service) ListKardex(ctx context.Context, productID uuid.UUID) ([]repo.Movement, error) {
	return s.repo.ListMovementsByProduct(ctx, productID)
}
