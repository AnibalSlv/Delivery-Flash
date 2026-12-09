package services

import (
	"database/sql"
	"fmt"
	"strings"
)

type ProductService struct {
	db *sql.DB
}

func NewProductService(db *sql.DB) *ProductService {
	return &ProductService{
		db: db,
	}
}

type TopProduct struct {
	Name  string
	Price float64
}

type Product struct {
	ID       int64
	Name     string
	Category string
	Amount   int
	Total    float64
}

type DashboardStats struct {
	ProductCount   int
	StockUnits     int
	InventoryValue float64
	CustomerCount  int
	PurchaseCount  int
}

func (p *ProductService) GetProductTop() ([]TopProduct, error) {
	rows, err := p.db.Query(`SELECT name, total FROM Product ORDER BY total DESC LIMIT 10`)
	if err != nil {
		return nil, fmt.Errorf("get top products: %w", err)
	}
	defer rows.Close()

	products := make([]TopProduct, 0)
	for rows.Next() {
		var product TopProduct
		if err := rows.Scan(&product.Name, &product.Price); err != nil {
			return nil, fmt.Errorf("read top products: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read top products: %w", err)
	}

	return products, nil
}

func (p *ProductService) GetProducts() ([]Product, error) {
	rows, err := p.db.Query(`SELECT id, name, category, amount, total FROM Product ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("get products: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0)
	for rows.Next() {
		var product Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Category, &product.Amount, &product.Total); err != nil {
			return nil, fmt.Errorf("read products: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}

	return products, nil
}

func (p *ProductService) CreateProduct(name, category string, amount int, total float64) (Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Product{}, fmt.Errorf("product name is required")
	}
	category = strings.TrimSpace(category)
	if category == "" {
		return Product{}, fmt.Errorf("product category is required")
	}
	if amount < 0 {
		return Product{}, fmt.Errorf("product amount cannot be negative")
	}
	if total < 0 {
		return Product{}, fmt.Errorf("product price cannot be negative")
	}
	if err := p.ensureUniqueName(name, 0); err != nil {
		return Product{}, err
	}

	result, err := p.db.Exec(`INSERT INTO Product (name, category, amount, total) VALUES (?, ?, ?, ?)`, name, category, amount, total)
	if err != nil {
		return Product{}, fmt.Errorf("create product: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Product{}, fmt.Errorf("get created product ID: %w", err)
	}

	return Product{ID: id, Name: name, Category: category, Amount: amount, Total: total}, nil
}

func (p *ProductService) UpdateProduct(id int64, name, category string, amount int, total float64) (Product, error) {
	if id <= 0 {
		return Product{}, fmt.Errorf("product ID must be positive")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Product{}, fmt.Errorf("product name is required")
	}
	category = strings.TrimSpace(category)
	if category == "" {
		return Product{}, fmt.Errorf("product category is required")
	}
	if amount < 0 {
		return Product{}, fmt.Errorf("product amount cannot be negative")
	}
	if total < 0 {
		return Product{}, fmt.Errorf("product price cannot be negative")
	}

	var currentName string
	if err := p.db.QueryRow(`SELECT name FROM Product WHERE id = ?`, id).Scan(&currentName); err != nil {
		return Product{}, fmt.Errorf("get product to update: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(currentName), name) {
		if err := p.ensureUniqueName(name, id); err != nil {
			return Product{}, err
		}
	}

	result, err := p.db.Exec(`
		UPDATE Product SET name = ?, category = ?, amount = ?, total = ?
		WHERE id = ?
	`, name, category, amount, total, id)
	if err != nil {
		return Product{}, fmt.Errorf("update product: %w", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return Product{}, fmt.Errorf("check updated product: %w", err)
	}
	if updated == 0 {
		return Product{}, fmt.Errorf("product %d not found", id)
	}

	return Product{ID: id, Name: name, Category: category, Amount: amount, Total: total}, nil
}

func (p *ProductService) DeleteProduct(id int64) error {
	if id <= 0 {
		return fmt.Errorf("product ID must be positive")
	}
	result, err := p.db.Exec(`DELETE FROM Product WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted product: %w", err)
	}
	if deleted == 0 {
		return fmt.Errorf("product %d not found", id)
	}
	return nil
}

func (p *ProductService) ensureUniqueName(name string, exceptID int64) error {
	var exists bool
	if err := p.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM Product
			WHERE trim(name) = trim(?) COLLATE NOCASE AND id != ?
		)
	`, name, exceptID).Scan(&exists); err != nil {
		return fmt.Errorf("check product name: %w", err)
	}
	if exists {
		return fmt.Errorf("a product named %q already exists", name)
	}
	return nil
}

func (p *ProductService) GetDashboardStats() (DashboardStats, error) {
	var stats DashboardStats
	err := p.db.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(amount), 0), COALESCE(SUM(amount * total), 0),
			(SELECT COUNT(*) FROM User), (SELECT COUNT(*) FROM Buy)
		FROM Product
	`).Scan(
		&stats.ProductCount,
		&stats.StockUnits,
		&stats.InventoryValue,
		&stats.CustomerCount,
		&stats.PurchaseCount,
	)
	if err != nil {
		return DashboardStats{}, fmt.Errorf("get dashboard stats: %w", err)
	}

	return stats, nil
}
