package services

import (
	"database/sql"
	"fmt"
	"strings"
)

type PurchaseService struct {
	db *sql.DB
}

type PurchaseItem struct {
	ProductID int64
	Quantity  int
}

type Purchase struct {
	ProductID   int64
	UserID      int64
	ProductName string
	UserName    string
	Email       string
	State       string
	Total       float64
}

func NewPurchaseService(db *sql.DB) *PurchaseService {
	return &PurchaseService{db: db}
}

func (p *PurchaseService) CreatePurchase(name, email, telephone, direction string, items []PurchaseItem) error {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	telephone = strings.TrimSpace(telephone)
	direction = strings.TrimSpace(direction)
	if name == "" || email == "" || telephone == "" || direction == "" {
		return fmt.Errorf("all customer fields are required")
	}
	if len(items) == 0 {
		return fmt.Errorf("the cart is empty")
	}

	tx, err := p.db.Begin()
	if err != nil {
		return fmt.Errorf("start purchase: %w", err)
	}
	defer tx.Rollback()

	var userID int64
	err = tx.QueryRow(`SELECT id FROM User WHERE email = ? COLLATE NOCASE ORDER BY id LIMIT 1`, email).Scan(&userID)
	switch {
	case err == nil:
		if _, err := tx.Exec(
			`UPDATE User SET name = ?, telephone = ?, direction = ? WHERE id = ?`,
			name, telephone, direction, userID,
		); err != nil {
			return fmt.Errorf("update customer: %w", err)
		}
	case err == sql.ErrNoRows:
		result, err := tx.Exec(
			`INSERT INTO User (name, email, telephone, direction) VALUES (?, ?, ?, ?)`,
			name, email, telephone, direction,
		)
		if err != nil {
			return fmt.Errorf("create customer: %w", err)
		}
		userID, err = result.LastInsertId()
		if err != nil {
			return fmt.Errorf("get customer ID: %w", err)
		}
	default:
		return fmt.Errorf("find customer: %w", err)
	}

	for _, item := range items {
		if item.ProductID <= 0 || item.Quantity <= 0 {
			return fmt.Errorf("invalid product or quantity")
		}

		var stock int
		if err := tx.QueryRow(`SELECT amount FROM Product WHERE id = ?`, item.ProductID).Scan(&stock); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("product %d no longer exists", item.ProductID)
			}
			return fmt.Errorf("check product stock: %w", err)
		}
		if stock < item.Quantity {
			return fmt.Errorf("not enough stock for product %d", item.ProductID)
		}

		result, err := tx.Exec(
			`UPDATE Product SET amount = amount - ? WHERE id = ? AND amount >= ?`,
			item.Quantity, item.ProductID, item.Quantity,
		)
		if err != nil {
			return fmt.Errorf("update product stock: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("verify product stock update: %w", err)
		}
		if affected != 1 {
			return fmt.Errorf("not enough stock for product %d", item.ProductID)
		}

		_, err = tx.Exec(`
			INSERT INTO "Buy" (fk_product, fk_user, state) VALUES (?, ?, 'Pendiente')
			ON CONFLICT DO UPDATE SET state = excluded.state
		`, item.ProductID, userID)
		if err != nil {
			return fmt.Errorf("save purchase: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("complete purchase: %w", err)
	}
	return nil
}

func (p *PurchaseService) GetPurchases() ([]Purchase, error) {
	rows, err := p.db.Query(`
		SELECT b.fk_product, b.fk_user, COALESCE(pr.name, ''), COALESCE(u.name, ''),
			COALESCE(u.email, ''), COALESCE(b.state, 'Pendiente'), COALESCE(pr.total, 0)
		FROM "Buy" b
		JOIN Product pr ON pr.id = b.fk_product
		JOIN User u ON u.id = b.fk_user
		ORDER BY b.fk_user DESC, pr.name
	`)
	if err != nil {
		return nil, fmt.Errorf("get purchases: %w", err)
	}
	defer rows.Close()

	purchases := make([]Purchase, 0)
	for rows.Next() {
		var purchase Purchase
		if err := rows.Scan(
			&purchase.ProductID, &purchase.UserID, &purchase.ProductName, &purchase.UserName,
			&purchase.Email, &purchase.State, &purchase.Total,
		); err != nil {
			return nil, fmt.Errorf("read purchases: %w", err)
		}
		purchases = append(purchases, purchase)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read purchases: %w", err)
	}
	return purchases, nil
}

func (p *PurchaseService) UpdatePurchaseState(productID, userID int64, state string) error {
	state = strings.TrimSpace(state)
	switch state {
	case "Pendiente", "Preparando", "En camino", "Entregado", "Cancelado":
	default:
		return fmt.Errorf("invalid purchase state")
	}
	result, err := p.db.Exec(
		`UPDATE "Buy" SET state = ? WHERE fk_product = ? AND fk_user = ?`,
		state, productID, userID,
	)
	if err != nil {
		return fmt.Errorf("update purchase state: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("verify purchase update: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("purchase not found")
	}
	return nil
}
