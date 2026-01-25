package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/kakebarai/wallet-backend/infrastructure/persistence"
	"github.com/kakebarai/wallet-backend/presentation/http/handlers"
)

func main() {
	dbConfig := persistence.DBConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     5432,
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "kakebarai_wallet"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}

	db, err := persistence.NewDatabase(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	walletRepo := persistence.NewWalletRepository(db)

	r := gin.Default()

	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	walletHandler := handlers.NewWalletHandler(walletRepo)

	api := r.Group("/api/v1")
	{
		api.POST("/wallets", walletHandler.CreateWallet)
		api.GET("/wallets/:id", walletHandler.GetWallet)
		api.GET("/wallets/:id/balance", walletHandler.GetWalletBalance)
	}

	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}