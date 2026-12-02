package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/golang-ecommerce-store/controllers"
	"github.com/usama1031/golang-ecommerce-store/database"
	"github.com/usama1031/golang-ecommerce-store/middleware"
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

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	routes.UserRoutes(router)

	auth := router.Group("/", middleware.Authenicate())

	auth.POST("/admin/add-product", middleware.RequireAdmin(), controllers.AdminAddProduct())

	auth.POST("/addtocart", app.AddToCart())
	auth.DELETE("/removeitem", app.RemoveItem())
	auth.GET("/viewcart", app.ViewCart())

	auth.POST("/addaddress", controllers.AddAddress())
	auth.PUT("/edithomeaddress", controllers.EditAddress())
	auth.DELETE("/deleteaddresses", controllers.DeleteAddress())

	auth.POST("/cartcheckout", app.BuyFromCart())
	auth.POST("/instantbuy", app.InstantBuy())

	log.Fatal(router.Run(":" + port))

}
