package tests

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"inventario/internal/repo"
	"inventario/internal/service"
)

type fakeRepo struct {
	p repo.Product
}

func (f *fakeRepo) Tx(ctx context.Context, fn func(tx repo.Tx) error) error { return fn(&fakeTx{f}) }
func (f *fakeRepo) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return []repo.Product{f.p}, nil
}
func (f *fakeRepo) GetProductByID(ctx context.Context, id uuid.UUID) (repo.Product, error) {
	return f.p, nil
}
func (f *fakeRepo) CreateProduct(ctx context.Context, p repo.Product) (uuid.UUID, error) {
	return uuid.New(), nil
}
func (f *fakeRepo) UpdateProduct(ctx context.Context, p repo.Product) error   { return nil }
func (f *fakeRepo) DeleteProduct(ctx context.Context, id uuid.UUID) error     { return nil }
func (f *fakeRepo) InsertMovement(ctx context.Context, m repo.Movement) error { return nil }
func (f *fakeRepo) ListMovementsByProduct(ctx context.Context, productID uuid.UUID) ([]repo.Movement, error) {
	return nil, nil
}
func (f *fakeRepo) UpdateProductStock(ctx context.Context, id uuid.UUID, newStock int) error {
	f.p.Stock = newStock
	return nil
}

type fakeTx struct{ f *fakeRepo }

func (t *fakeTx) InsertMovement(ctx context.Context, m repo.Movement) error { return nil }
func (t *fakeTx) UpdateProductStock(ctx context.Context, id uuid.UUID, newStock int) error {
	t.f.p.Stock = newStock
	return nil
}

func TestRegisterMovement_Out_Insufficient(t *testing.T) {
	f := &fakeRepo{p: repo.Product{ID: uuid.New(), Stock: 5}}
	s := service.New(f)
	err := s.RegisterMovement(context.Background(), service.MovementInput{ProductID: f.p.ID, Type: "OUT", Qty: 10})
	require.ErrorIs(t, err, service.ErrInsufficientStock)
}

func TestRegisterMovement_In_IncreasesStock(t *testing.T) {
	f := &fakeRepo{p: repo.Product{ID: uuid.New(), Stock: 5}}
	s := service.New(f)
	require.NoError(t, s.RegisterMovement(context.Background(), service.MovementInput{ProductID: f.p.ID, Type: "IN", Qty: 7}))
	require.Equal(t, 12, f.p.Stock)
}
