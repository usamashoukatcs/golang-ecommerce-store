package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/golang-ecommerce-store/database"
	"github.com/usama1031/golang-ecommerce-store/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Application struct {
	prodCollection *mongo.Collection
	userCollection *mongo.Collection
}

func NewApplication(prodCollection, userCollection *mongo.Collection) *Application {
	return &Application{
		prodCollection: prodCollection,
		userCollection: userCollection,
	}
}

func currentUserID(c *gin.Context) (string, bool) {
	uid := c.GetString("uid")
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization required"})
		return "", false
	}
	return uid, true
}

func productIDFromQuery(c *gin.Context) (primitive.ObjectID, bool) {
	productID, err := primitive.ObjectIDFromHex(c.Query("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product id"})
		return primitive.NilObjectID, false
	}
	return productID, true
}

func (app *Application) AddToCart() gin.HandlerFunc {
	return func(c *gin.Context) {
		productID, ok := productIDFromQuery(c)
		if !ok {
			return
		}

		userID, ok := currentUserID(c)
		if !ok {
			return
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := database.AddProductToCart(ctx, app.prodCollection, app.userCollection, productID, userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Successfully added to the cart!"})
	}
}

func (app *Application) RemoveItem() gin.HandlerFunc {
	return func(c *gin.Context) {
		productID, ok := productIDFromQuery(c)
		if !ok {
			return
		}

		userID, ok := currentUserID(c)
		if !ok {
			return
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := database.RemoveItemFromCart(ctx, app.prodCollection, app.userCollection, productID, userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Successfully removed item from cart!"})
	}
}

func (app *Application) ViewCart() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := currentUserID(c)
		if !ok {
			return
		}

		id, err := primitive.ObjectIDFromHex(userID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user"})
			return
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		var filledCart models.User
		if err := app.userCollection.FindOne(ctx, bson.M{"_id": id}).Decode(&filledCart); err != nil {
			log.Println(err)
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		total := 0
		for _, item := range filledCart.UserCart {
			total += item.Price
		}

		c.JSON(http.StatusOK, gin.H{
			"user_cart": filledCart.UserCart,
			"total":     total,
		})
	}
}

func (app *Application) BuyFromCart() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := currentUserID(c)
		if !ok {
			return
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := database.BuyItemFromCart(ctx, app.userCollection, userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Successfully placed the order!"})
	}
}

func (app *Application) InstantBuy() gin.HandlerFunc {
	return func(c *gin.Context) {
		productID, ok := productIDFromQuery(c)
		if !ok {
			return
		}

		userID, ok := currentUserID(c)
		if !ok {
			return
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := database.InstantBuyer(ctx, app.userCollection, app.prodCollection, productID, userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Successfully placed the order!"})
	}
}
