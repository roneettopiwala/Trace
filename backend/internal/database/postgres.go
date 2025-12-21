package database

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect() (*gorm.DB, error){

	godotenv.Load()

	//get connection string

	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Fatal("URL NOT SET")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	log.Println("connected to database")

	return db, nil
}