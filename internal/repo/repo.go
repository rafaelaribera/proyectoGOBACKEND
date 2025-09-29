package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID        uuid.UUID `json:"id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
}

type Movement struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	Type      string    `json:"type"` // IN | OUT
	Qty       int       `json:"qty"`
	CreatedAt time.Time `json:"created_at"`
}

type Tx interface {
	InsertMovement(ctx context.Context, m Movement) error
	UpdateProductStock(ctx context.Context, id uuid.UUID, newStock int) error
}

type Repository interface {
	Tx(ctx context.Context, fn func(tx Tx) error) error
	ListProducts(ctx context.Context) ([]Product, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (Product, error)
	CreateProduct(ctx context.Context, p Product) (uuid.UUID, error)
	UpdateProduct(ctx context.Context, p Product) error
	DeleteProduct(ctx context.Context, id uuid.UUID) error

	InsertMovement(ctx context.Context, m Movement) error
	ListMovementsByProduct(ctx context.Context, productID uuid.UUID) ([]Movement, error)
	UpdateProductStock(ctx context.Context, id uuid.UUID, newStock int) error
}
