package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
)

// ProductStore implements repository.ProductRepository for MySQL
type ProductStore struct {
	db sqlx.ExtContext // Can be *sqlx.DB or *sqlx.Tx
}

// NewProductStore creates a new MySQL product store
func NewProductStore(db *sqlx.DB) *ProductStore {
	return &ProductStore{db: db}
}

// NewProductStoreWithTx creates a new MySQL product store with transaction
func NewProductStoreWithTx(tx *sqlx.Tx) *ProductStore {
	return &ProductStore{db: tx}
}

// Helper methods to abstract GetContext and SelectContext
func (s *ProductStore) getContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	switch db := s.db.(type) {
	case *sqlx.DB:
		return db.GetContext(ctx, dest, query, args...)
	case *sqlx.Tx:
		return db.GetContext(ctx, dest, query, args...)
	default:
		return fmt.Errorf("unsupported db type")
	}
}

func (s *ProductStore) selectContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	switch db := s.db.(type) {
	case *sqlx.DB:
		return db.SelectContext(ctx, dest, query, args...)
	case *sqlx.Tx:
		return db.SelectContext(ctx, dest, query, args...)
	default:
		return fmt.Errorf("unsupported db type")
	}
}

// productRow represents database row structure
type productRow struct {
	ID          string  `db:"id"`
	Name        string  `db:"name"`
	Description string  `db:"description"`
	Price       float64 `db:"price"`
	Currency    string  `db:"currency"`
	Category    string  `db:"category"`
	Stock       int     `db:"stock"`
	Status      string  `db:"status"`
	CreatedAt   string  `db:"created_at"`
	UpdatedAt   string  `db:"updated_at"`
}

// Create inserts a new product
func (s *ProductStore) Create(ctx context.Context, product *model.Product) error {
	query := `
		INSERT INTO products (id, name, description, price, currency, category, stock, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := s.db.ExecContext(ctx, query,
		product.ID,
		product.Name,
		product.Description,
		product.Price.Amount,
		product.Price.Currency,
		product.Category,
		product.Stock,
		product.Status,
		product.CreatedAt,
		product.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}
	return nil
}

// Update updates an existing product
func (s *ProductStore) Update(ctx context.Context, product *model.Product) error {
	query := `
		UPDATE products 
		SET name = ?, description = ?, price = ?, currency = ?, 
		    category = ?, stock = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	result, err := s.db.ExecContext(ctx, query,
		product.Name,
		product.Description,
		product.Price.Amount,
		product.Price.Currency,
		product.Category,
		product.Stock,
		product.Status,
		product.UpdatedAt,
		product.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("product not found: %s", product.ID)
	}

	return nil
}

// Delete removes a product
func (s *ProductStore) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM products WHERE id = ?`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("product not found: %s", id)
	}

	return nil
}

// FindByID retrieves a product by ID
func (s *ProductStore) FindByID(ctx context.Context, id string) (*model.Product, error) {
	query := `
		SELECT id, name, description, price, currency, category, stock, status, created_at, updated_at
		FROM products
		WHERE id = ?
	`
	var row productRow
	err := s.getContext(ctx, &row, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found: %s", id)
		}
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	return rowToProduct(&row)
}

// FindAll retrieves all products with filter
func (s *ProductStore) FindAll(ctx context.Context, filter repository.ProductFilter) ([]*model.Product, error) {
	query := `
		SELECT id, name, description, price, currency, category, stock, status, created_at, updated_at
		FROM products
		WHERE 1=1
	`
	args := []interface{}{}

	if filter.Category != "" {
		query += " AND category = ?"
		args = append(args, filter.Category)
	}
	if filter.Status != "" {
		query += " AND status = ?"
		args = append(args, filter.Status)
	}
	if filter.MinPrice > 0 {
		query += " AND price >= ?"
		args = append(args, filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query += " AND price <= ?"
		args = append(args, filter.MaxPrice)
	}
	if filter.Search != "" {
		query += " AND (name LIKE ? OR description LIKE ?)"
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, filter.Offset)
	}

	var rows []productRow
	err := s.selectContext(ctx, &rows, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to find products: %w", err)
	}

	products := make([]*model.Product, 0, len(rows))
	for _, row := range rows {
		product, err := rowToProduct(&row)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, nil
}

// FindByCategory retrieves products by category
func (s *ProductStore) FindByCategory(ctx context.Context, category string) ([]*model.Product, error) {
	return s.FindAll(ctx, repository.ProductFilter{Category: category})
}

// Count counts products matching filter
func (s *ProductStore) Count(ctx context.Context, filter repository.ProductFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM products WHERE 1=1`
	args := []interface{}{}

	if filter.Category != "" {
		query += " AND category = ?"
		args = append(args, filter.Category)
	}
	if filter.Status != "" {
		query += " AND status = ?"
		args = append(args, filter.Status)
	}

	var count int64
	err := s.getContext(ctx, &count, query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}

	return count, nil
}

// Exists checks if product exists
func (s *ProductStore) Exists(ctx context.Context, id string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM products WHERE id = ?)`
	var exists bool
	err := s.getContext(ctx, &exists, query, id)
	if err != nil {
		return false, fmt.Errorf("failed to check product existence: %w", err)
	}
	return exists, nil
}

// rowToProduct converts database row to domain model
func rowToProduct(row *productRow) (*model.Product, error) {
	// Parse timestamps would go here if needed
	return &model.Product{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		Price: model.Money{
			Amount:   row.Price,
			Currency: row.Currency,
		},
		Category: row.Category,
		Stock:    row.Stock,
		Status:   model.ProductStatus(row.Status),
		// CreatedAt and UpdatedAt would be parsed from row.CreatedAt and row.UpdatedAt
	}, nil
}
