package main

import (
	"context"
	"log"
	"net/http"
	"os"

	_ "online/docs"
	"online/internal/api"
	"online/internal/api/handler"
	"online/internal/infrastructure/db"
	"online/internal/infrastructure/repository"
	"online/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

// @title           Online Shop REST API
// @version         1.0
// @description     REST API для управления клиентами, поставщиками, товарами и изображениями.
// @host            localhost:8080
// @BasePath        /
func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/online_shop?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 1. Подключение к БД и загрузка SQL-запросов
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("ошибка подключения к БД: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("БД недоступна: %v", err)
	}

	queryStore, err := db.NewQueryStore()
	if err != nil {
		log.Fatalf("ошибка загрузки SQL-запросов: %v", err)
	}

	// 2. Инициализация репозиториев (infrastructure)
	clientRepo := repository.NewClientRepo(pool, queryStore)
	supplierRepo := repository.NewSupplierRepo(pool, queryStore)
	productRepo := repository.NewProductRepo(pool, queryStore)
	imageRepo := repository.NewImageRepo(pool, queryStore)
	addressRepo := repository.NewAddressRepo(pool, queryStore)
	categoryRepo := repository.NewCategoryRepo(pool, queryStore)

	// 3. Инициализация сервисов (service)
	clientService := service.NewClientService(clientRepo, addressRepo)
	supplierService := service.NewSupplierService(supplierRepo, addressRepo)
	productService := service.NewProductService(productRepo, categoryRepo, supplierRepo)
	imageService := service.NewImageService(imageRepo, productRepo)

	// 4. Инициализация HTTP-хендлеров и роутера (api)
	clientHandler := handler.NewClientHandler(clientService)
	supplierHandler := handler.NewSupplierHandler(supplierService)
	productHandler := handler.NewProductHandler(productService)
	imageHandler := handler.NewImageHandler(imageService)

	router := api.NewRouter(clientHandler, supplierHandler, productHandler, imageHandler)

	log.Printf("Сервер запущен на порту :%s. Swagger: http://localhost:%s/swagger/index.html", port, port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("ошибка запуска HTTP-сервера: %v", err)
	}
}
