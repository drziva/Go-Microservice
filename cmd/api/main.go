package main

import (
	"log"
	"microservice/internal/config"
	"microservice/internal/router"
	"os"
)

func main() {
	err := config.LoadEnv()
	if err != nil {
		log.Fatal("Failed to load environment variable")
	}

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("Default Port not defined")
	}

	r := router.SetupRouter()

	r.Run(":" + port)
}
