package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"backend/internal/database"
	"backend/internal/http/handlers"
	"backend/internal/repository"
	"backend/internal/service"
	"backend/internal/router"
)



func main() {
	godotenv.Load()

    db, err := database.Connect()

	if err != nil {
		log.Fatal(err)
	}

	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Migration/Seeding failed:", err)
	}

	projectRepo := repository.NewProjectRepository(db)
	projectService := service.NewProjectService(projectRepo)
	projectHandler := handlers.NewProjectHandler(projectService)

	r := router.NewRouter(projectHandler)

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}