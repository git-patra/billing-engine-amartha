package main

import (
	"database/sql"
	"log"
	"net/http"

	delivery "BillingEngineAmartha/delivery/http"
	"BillingEngineAmartha/domain"
	"BillingEngineAmartha/infrastructure/config"
	redisclient "BillingEngineAmartha/infrastructure/redis"
	mysqlrepo "BillingEngineAmartha/infrastructure/repository/mysql"
	"BillingEngineAmartha/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// Config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Database
	db, err := sql.Open("mysql", cfg.DB.DSN())
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}
	log.Println("Connected to MySQL")

	// Redis
	redisClient, err := redisclient.NewClient(cfg.Redis.Addr(), cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("Connected to Redis")

	// Infrastructure
	loanRepo := mysqlrepo.NewLoanRepository(db)
	tokenRepo := redisclient.NewPaymentTokenRepository(redisClient)

	// Clock
	clock := domain.SystemClock{}

	// Application
	loanUC := usecase.NewLoanUsecase(loanRepo, clock)
	tokenUC := usecase.NewPaymentTokenUsecase(loanRepo, tokenRepo, clock)

	// Delivery
	handler := delivery.NewHandlerWithToken(loanUC, tokenUC)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	handler.RegisterRoutes(r)

	addr := ":" + cfg.Server.Port
	log.Printf("Billing Engine started on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
