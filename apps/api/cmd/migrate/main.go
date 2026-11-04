package main

import (
	"log"

	"euromillones/internal/platform/config"
	"euromillones/internal/platform/database"
	"euromillones/internal/repositories"
)

func main() {
	config.Load()

	db, err := database.Open(config.Current.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := repositories.SeedDraws(db, config.Current.DrawsDataDir); err != nil {
		log.Fatal(err)
	}
	if err := repositories.NewAuthRepository(db).EnsureAdmin(config.Current.AdminEmail, config.Current.AdminPassword); err != nil {
		log.Fatal(err)
	}
	log.Println("PostgreSQL migrado e inicializado")
}
