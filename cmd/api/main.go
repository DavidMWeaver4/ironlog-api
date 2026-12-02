package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/DavidMWeaver4/ironlog-api/internal/database"
	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file was found!")
	}
	//If you don't want to use defaults, please make a .env like the .env.example file
	//
	//These defaults are only so that the repo can be cloned and immediately run
	//This would not be used in real deployment, only added for ease of use
	//so that potential employers can easily run the repo and test

	envPlatform := os.Getenv("PLATFORM")
	if envPlatform == "" {
		envPlatform = "dev"
	}
	var dbUrl string
	if envPlatform == "docker" {
		// Intentionally hardcoded so the project runs immediately after cloning.
		// #nosec G101 -- development fallback
		dbUrl = "postgres://postgres:12345@db:5432/ironlog?sslmode=disable"
	} else {
		dbUrl = os.Getenv("DB_URL")
		if dbUrl == "" {
			// Intentionally hardcoded so the project runs immediately after cloning.
			// #nosec G101 -- development fallback
			dbUrl = "postgres://postgres:12345@localhost:5432/ironlog?sslmode=disable"
		}
	}
	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		// Intentionally hardcoded so the project runs immediately after cloning.
		// #nosec G101 -- development fallback
		secretKey = "yVTDARmVD4TMfYTg1kWWtbjwxyVB8wXafOogY+IHrC0="
	}

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("Cannot reach database: ", err)
	}
	data := database.New(db)

	const port = "8080"
	apiCfg := apiConfig{
		db:        data,
		platform:  envPlatform,
		jwtSecret: secretKey,
	}

	myServer := http.Server{
		Addr:              ":" + port,
		Handler:           newRouter(&apiCfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("Serving on port: %s\n", port)
	log.Fatal(myServer.ListenAndServe())
}
