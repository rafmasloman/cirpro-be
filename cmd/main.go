package main

import (
	"cirpro-be/internal/config"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db := config.NewDatabase()
	route := config.NewRoute()

	setupBootstrap := config.BootstrapConfig{
		DB:  db,
		App: route,
	}

	config.Bootstrap(&setupBootstrap)

	port := os.Getenv("SERVER_PORT")
	fmt.Println("Server running on port : ", port)
}
