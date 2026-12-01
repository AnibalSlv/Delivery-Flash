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
	ID     int64
	Name   string
	Amount int
	Total  float64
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
	rows, err := p.db.Query(`SELECT id, name, amount, total FROM Product ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("get products: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0)
	for rows.Next() {
		var product Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Amount, &product.Total); err != nil {
			return nil, fmt.Errorf("read products: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}

	return products, nil
}

func (p *ProductService) CreateProduct(name string, amount int, total float64) (Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Product{}, fmt.Errorf("product name is required")
	}
	if amount < 0 {
		return Product{}, fmt.Errorf("product amount cannot be negative")
	}
	if total < 0 {
		return Product{}, fmt.Errorf("product price cannot be negative")
	}

	result, err := p.db.Exec(`INSERT INTO Product (name, amount, total) VALUES (?, ?, ?)`, name, amount, total)
	if err != nil {
		return Product{}, fmt.Errorf("create product: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Product{}, fmt.Errorf("get created product ID: %w", err)
	}

	return Product{ID: id, Name: name, Amount: amount, Total: total}, nil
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
