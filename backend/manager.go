package backend

import (
	"database/sql"
	"flash/backend/database"
	"flash/backend/services"
)

type BackendManager struct {
	Product  *services.ProductService
	User     *services.UserService
	Purchase *services.PurchaseService
	db       *sql.DB
}

func NewBackendManager() (*BackendManager, error) {
	db, err := database.Open("backend/database/eccoflash_db")
	if err != nil {
		return nil, err
	}

	return &BackendManager{
		Product:  services.NewProductService(db),
		User:     services.NewUserService(db),
		Purchase: services.NewPurchaseService(db),
		db:       db,
	}, nil
}

func (m *BackendManager) Close() error {
	return m.db.Close()
}
