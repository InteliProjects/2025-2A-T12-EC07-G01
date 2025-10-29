package main

import (
	"backend/database"
	"backend/utils"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load("../../../.env")

	utils.InitClerk()

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.PopulateAll(db); err != nil {
		log.Fatalf("Failed to populate database: %v", err)
	}

	log.Println("Database seeding completed successfully!")
}
