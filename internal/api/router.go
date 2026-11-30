package api

import (
	"net/http"

	"online/internal/api/handler"

	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(
	clientHandler *handler.ClientHandler,
	supplierHandler *handler.SupplierHandler,
	productHandler *handler.ProductHandler,
	imageHandler *handler.ImageHandler,
) http.Handler {
	mux := http.NewServeMux()

	// Swagger UI (будет доступен по http://localhost:{Port}/swagger/index.html)
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	// Клиенты
	mux.HandleFunc("POST /api/v1/clients", clientHandler.Create)
	mux.HandleFunc("DELETE /api/v1/clients/{id}", clientHandler.Delete)
	mux.HandleFunc("GET /api/v1/clients/search", clientHandler.GetByNameAndSurname)
	mux.HandleFunc("GET /api/v1/clients", clientHandler.GetAll)
	mux.HandleFunc("PATCH /api/v1/clients/{id}/address", clientHandler.UpdateAddress)

	// Товары
	mux.HandleFunc("POST /api/v1/products", productHandler.Create)
	mux.HandleFunc("PATCH /api/v1/products/{id}/stock", productHandler.DecreaseStock)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetByID)
	mux.HandleFunc("GET /api/v1/products", productHandler.GetAllAvailable)
	mux.HandleFunc("DELETE /api/v1/products/{id}", productHandler.Delete)

	// Поставщики
	mux.HandleFunc("POST /api/v1/suppliers", supplierHandler.Create)
	mux.HandleFunc("PATCH /api/v1/suppliers/{id}/address", supplierHandler.UpdateAddress)
	mux.HandleFunc("DELETE /api/v1/suppliers/{id}", supplierHandler.Delete)
	mux.HandleFunc("GET /api/v1/suppliers", supplierHandler.GetAll)
	mux.HandleFunc("GET /api/v1/suppliers/{id}", supplierHandler.GetByID)

	// Изображения
	mux.HandleFunc("POST /api/v1/images", imageHandler.AddToProduct)
	mux.HandleFunc("PUT /api/v1/images/{id}", imageHandler.Update)
	mux.HandleFunc("DELETE /api/v1/images/{id}", imageHandler.Delete)
	mux.HandleFunc("GET /api/v1/products/{id}/image", imageHandler.GetByProductID)
	mux.HandleFunc("GET /api/v1/images/{id}", imageHandler.GetByID)

	return mux
}
