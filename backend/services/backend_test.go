package services

import (
	"testing"

	"flash/backend/database"
)

func TestProductAndUserServicesUseDatabase(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	productService := NewProductService(db)
	product, err := productService.CreateProduct("  Manzanas ", "Frutas", 8, 2.5)
	if err != nil {
		t.Fatal(err)
	}
	if product.Name != "Manzanas" || product.Category != "Frutas" || product.ID == 0 {
		t.Fatalf("created product = %#v", product)
	}

	products, err := productService.GetProducts()
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 1 || products[0].Amount != 8 || products[0].Total != 2.5 {
		t.Fatalf("products = %#v", products)
	}

	userService := NewUserService(db)
	user, err := userService.CreateUser("Ana", "ana@example.com", "123456", "Calle 1")
	if err != nil {
		t.Fatal(err)
	}
	users, err := userService.GetUsers()
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || users[0].ID != user.ID || users[0].Telephone != "123456" {
		t.Fatalf("users = %#v", users)
	}

	purchaseService := NewPurchaseService(db)
	err = purchaseService.CreatePurchase(
		"Ana", "ana@example.com", "123456", "Calle 1",
		[]PurchaseItem{{ProductID: product.ID, Quantity: 3}},
	)
	if err != nil {
		t.Fatal(err)
	}
	purchases, err := purchaseService.GetPurchases()
	if err != nil {
		t.Fatal(err)
	}
	if len(purchases) != 1 || purchases[0].UserID != user.ID || purchases[0].Total != 2.5 {
		t.Fatalf("purchases = %#v", purchases)
	}
	if err := purchaseService.UpdatePurchaseState(product.ID, user.ID, "En camino"); err != nil {
		t.Fatal(err)
	}
	purchases, err = purchaseService.GetPurchases()
	if err != nil {
		t.Fatal(err)
	}
	if purchases[0].State != "En camino" {
		t.Fatalf("purchase state = %q, want En camino", purchases[0].State)
	}

	var stock int
	if err := db.QueryRow(`SELECT amount FROM Product WHERE id = ?`, product.ID).Scan(&stock); err != nil {
		t.Fatal(err)
	}
	if stock != 5 {
		t.Fatalf("stock = %d, want 5 after purchase", stock)
	}

	stats, err := productService.GetDashboardStats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.ProductCount != 1 || stats.StockUnits != 5 || stats.InventoryValue != 12.5 ||
		stats.CustomerCount != 1 || stats.PurchaseCount != 1 {
		t.Fatalf("dashboard stats = %#v", stats)
	}
}

func TestProductCRUDAndUniqueNames(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	service := NewProductService(db)
	created, err := service.CreateProduct("  Café ", "Bebidas", 10, 4.5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateProduct("café", "Bebidas", 2, 5); err == nil {
		t.Fatal("expected duplicate product name to be rejected")
	}

	updated, err := service.UpdateProduct(created.ID, "Café molido", "Despensa", 6, 5.25)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || updated.Name != "Café molido" ||
		updated.Category != "Despensa" || updated.Amount != 6 || updated.Total != 5.25 {
		t.Fatalf("updated product = %#v", updated)
	}

	if _, err := service.CreateProduct("Leche", "Lácteos", 3, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateProduct(created.ID, "Leche", "Lácteos", 6, 5.25); err == nil {
		t.Fatal("expected update to reject a duplicate product name")
	}

	if err := service.DeleteProduct(created.ID); err != nil {
		t.Fatal(err)
	}
	products, err := service.GetProducts()
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 1 || products[0].Name != "Leche" {
		t.Fatalf("products after delete = %#v", products)
	}
	if err := service.DeleteProduct(created.ID); err == nil {
		t.Fatal("expected deleting a missing product to return an error")
	}
}

func TestCreatePurchaseRejectsInsufficientStockWithoutPartialChanges(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`INSERT INTO Product (name, amount, total) VALUES ('Jugo', 1, 3.25)`)
	if err != nil {
		t.Fatal(err)
	}

	err = NewPurchaseService(db).CreatePurchase(
		"Luz", "luz@example.com", "555123", "Calle 2",
		[]PurchaseItem{{ProductID: 1, Quantity: 2}},
	)
	if err == nil {
		t.Fatal("expected insufficient stock error")
	}

	var stock, users, purchases int
	if err := db.QueryRow(`SELECT amount FROM Product WHERE id = 1`).Scan(&stock); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM User`).Scan(&users); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM "Buy"`).Scan(&purchases); err != nil {
		t.Fatal(err)
	}
	if stock != 1 || users != 0 || purchases != 0 {
		t.Fatalf("failed purchase left stock=%d users=%d purchases=%d", stock, users, purchases)
	}
}
