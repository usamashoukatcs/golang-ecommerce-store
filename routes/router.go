package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/usama1031/golang-ecommerce-store/controllers"
	"github.com/usama1031/golang-ecommerce-store/middleware"
)

func NewRouter(app *controllers.Application) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	UserRoutes(router)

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

	return router
}
