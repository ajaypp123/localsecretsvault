package main

import (
	"crypto/rand"
	"log"
	"os"

	"localsecretsvault/crypto"
	"localsecretsvault/handlers"
	_ "localsecretsvault/store" // ensure store is initialized

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.DebugMode)
	log.Println("Server running in debug mode.")

	secretKey := os.Getenv("SECRET_KEY")
	if len(secretKey) != 32 {
		log.Fatalf("SECRET_KEY must be 32 bytes, got %d bytes", len(secretKey))
	}
	crypto.SetKey([]byte(secretKey))
	log.Println("Encryption key set successfully.")
}

func main() {
	// Load SECRET_KEY from environment or generate a random 32-byte key
	secretKey := os.Getenv("SECRET_KEY")
	if len(secretKey) != 32 {
		// Generate random 32 bytes and warn
		keyBytes := make([]byte, 32)
		_, err := rand.Read(keyBytes)
		if err != nil {
			log.Fatalf("failed to generate random SECRET_KEY: %v", err)
		}
		secretKey = string(keyBytes)
		log.Println("WARNING: SECRET_KEY env not set or invalid. Using a generated random key.")
	}
	crypto.SetKey([]byte(secretKey))

	router := gin.New()
	// Simple logging middleware
	router.Use(gin.Logger(), gin.Recovery())

	handlers.SetupRoutes(router)

	log.Println("Server running on port 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
