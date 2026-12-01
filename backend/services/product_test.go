package services

import (
	"testing"

	"flash/backend/database"
)

func TestGetProductTopReadsProductsFromDatabase(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		INSERT INTO Product (name, amount, total) VALUES
			('Pan', 4, 25.5),
			('Cafe', 10, 48),
			('Leche', 2, 31);
	`)
	if err != nil {
		t.Fatal(err)
	}

	products, err := NewProductService(db).GetProductTop()
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 3 {
		t.Fatalf("got %d products, want 3", len(products))
	}
	if products[0].Name != "Cafe" || products[0].Price != 48 {
		t.Errorf("first product = %#v, want Cafe at 48", products[0])
	}
	if products[1].Name != "Leche" || products[1].Price != 31 {
		t.Errorf("second product = %#v, want Leche at 31", products[1])
	}
	if products[2].Name != "Pan" || products[2].Price != 25.5 {
		t.Errorf("third product = %#v, want Pan at 25.5", products[2])
	}
}
