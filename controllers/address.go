package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/golang-ecommerce-store/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func currentUserObjectID(c *gin.Context) (primitive.ObjectID, bool) {
	userID, ok := currentUserID(c)
	if !ok {
		return primitive.NilObjectID, false
	}

	id, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user"})
		return primitive.NilObjectID, false
	}

	return id, true
}

func AddAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		userID, ok := currentUserObjectID(c)
		if !ok {
			return
		}

		var userAddress models.Address

		if err := c.BindJSON(&userAddress); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		userAddress.Address_ID = primitive.NewObjectID()

		var user models.User

		if err := UserCollection.FindOne(ctx, bson.M{"_id": userID}).Decode(&user); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		if len(user.Address_details) > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "User already has an address. Please edit to change your address!"})
			return
		}

		update := bson.M{"$push": bson.M{"address": userAddress}}

		if _, err := UserCollection.UpdateOne(ctx, bson.M{"_id": userID}, update); err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating address"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Address added successfully"})
	}
}

func EditAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		userID, ok := currentUserObjectID(c)
		if !ok {
			return
		}

		var editaddress models.Address

		if err := c.BindJSON(&editaddress); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		filter := bson.M{"_id": userID, "address.0": bson.M{"$exists": true}}

		update := bson.D{{Key: "$set", Value: bson.D{
			{Key: "address.0.house_name", Value: editaddress.House},
			{Key: "address.0.street_name", Value: editaddress.Street},
			{Key: "address.0.city_name", Value: editaddress.City},
			{Key: "address.0.pincode", Value: editaddress.Pincode},
		}}}

		result, err := UserCollection.UpdateOne(ctx, filter, update)

		if err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong"})
			return
		}

		if result.MatchedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "No address to edit. Please add an address first!"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Address updated successfully"})
	}
}

func DeleteAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		userID, ok := currentUserObjectID(c)
		if !ok {
			return
		}

		update := bson.M{"$set": bson.M{"address": make([]models.Address, 0)}}

		if _, err := UserCollection.UpdateOne(ctx, bson.M{"_id": userID}, update); err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete the address"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Successfully deleted the address!"})
	}
}
