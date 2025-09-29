package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGRepo struct{ pool *pgxpool.Pool }

func NewPG(pool *pgxpool.Pool) *PGRepo { return &PGRepo{pool: pool} }

func (r *PGRepo) Tx(ctx context.Context, fn func(tx Tx) error) error {
	return pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		return fn(&pgTx{tx})
	})
}

type pgTx struct{ tx pgx.Tx }

func (t *pgTx) InsertMovement(ctx context.Context, m Movement) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO stock_movements (id, product_id, type, qty) VALUES ($1,$2,$3,$4)`,
		m.ID, m.ProductID, m.Type, m.Qty)
	return err
}

func (t *pgTx) UpdateProductStock(ctx context.Context, id uuid.UUID, newStock int) error {
	_, err := t.tx.Exec(ctx, `UPDATE products SET stock=$2 WHERE id=$1`, id, newStock)
	return err
}

func (r *PGRepo) ListProducts(ctx context.Context) ([]Product, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, sku, name, price, stock, created_at FROM products ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PGRepo) GetProductByID(ctx context.Context, id uuid.UUID) (Product, error) {
	var p Product
	err := r.pool.QueryRow(ctx, `SELECT id, sku, name, price, stock, created_at FROM products WHERE id=$1`, id).
		Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if err != nil {
		return Product{}, err
	}
	return p, nil
}

func (r *PGRepo) CreateProduct(ctx context.Context, p Product) (uuid.UUID, error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	_, err := r.pool.Exec(ctx, `INSERT INTO products (id, sku, name, price, stock) VALUES ($1,$2,$3,$4,$5)`,
		p.ID, p.SKU, p.Name, p.Price, p.Stock)
	return p.ID, err
}

func (r *PGRepo) UpdateProduct(ctx context.Context, p Product) error {
	ct, err := r.pool.Exec(ctx, `UPDATE products SET sku=$2, name=$3, price=$4 WHERE id=$1`, p.ID, p.SKU, p.Name, p.Price)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *PGRepo) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id=$1`, id)
	return err
}

func (r *PGRepo) InsertMovement(ctx context.Context, m Movement) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO stock_movements (id, product_id, type, qty) VALUES ($1,$2,$3,$4)`,
		m.ID, m.ProductID, m.Type, m.Qty)
	return err
}

func (r *PGRepo) ListMovementsByProduct(ctx context.Context, productID uuid.UUID) ([]Movement, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, product_id, type, qty, created_at FROM stock_movements WHERE product_id=$1 ORDER BY created_at DESC`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Movement
	for rows.Next() {
		var m Movement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.Type, &m.Qty, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *PGRepo) UpdateProductStock(ctx context.Context, id uuid.UUID, newStock int) error {
	_, err := r.pool.Exec(ctx, `UPDATE products SET stock=$2 WHERE id=$1`, id, newStock)
	return err
}
