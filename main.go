package main

import (
	"log"
	"os"

	"github.com/usama1031/golang-ecommerce-store/controllers"
	"github.com/usama1031/golang-ecommerce-store/database"
	"github.com/usama1031/golang-ecommerce-store/routes"
)

func main() {
	if len(os.Getenv("SECRET_KEY")) < 32 {
		log.Fatal("SECRET_KEY must be set and at least 32 characters long")
	}

	port := os.Getenv("PORT")

	if port == "" {
		port = "8000"
	}

	app := controllers.NewApplication(database.ProductData(database.Client, "products"), database.UserData(database.Client, "users"))

	router := routes.NewRouter(app)

	log.Fatal(router.Run(":" + port))

}
