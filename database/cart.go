package database

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/usama1031/golang-ecommerce-store/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrCannotFindProduct        = errors.New("cannot find the product")
	ErrCannotDecodeProducts     = errors.New("cannot find the product")
	ErrUserIdIsNotValid         = errors.New("this user is not valid")
	ErrCannotUpdateUser         = errors.New("cannot add this product to the cart")
	ErrCannotRemoveItemFromCart = errors.New("cannot remove this item from the cart")
	ErrCannotGetItem            = errors.New("unable to get the item from cart")
	ErrCannotBuyCartItem        = errors.New("cannot update the purchase")
	ErrCartIsEmpty              = errors.New("the cart is empty")
)

func AddProductToCart(ctx context.Context, prodCollection, userCollection *mongo.Collection, productID primitive.ObjectID, userID string) error {
	var product models.ProductUser

	err := prodCollection.FindOne(ctx, bson.M{"_id": productID}).Decode(&product)

	if err != nil {
		log.Println("Product not found:", err)
		return ErrCannotFindProduct
	}

	id, err := primitive.ObjectIDFromHex(userID)

	if err != nil {
		log.Println("Invalid user id:", err)
		return ErrUserIdIsNotValid
	}

	filter := bson.D{{Key: "_id", Value: id}}

	update := bson.D{{Key: "$push", Value: bson.D{
		{Key: "usercart", Value: bson.D{
			{Key: "$each", Value: []models.ProductUser{product}},
		}},
	}}}

	_, err = userCollection.UpdateOne(ctx, filter, update)

	if err != nil {
		log.Println("Error updating the user cart:", err)
		return ErrCannotUpdateUser
	}

	return nil

}

func RemoveItemFromCart(ctx context.Context, prodCollection, userCollection *mongo.Collection, productID primitive.ObjectID, userID string) error {
	id, err := primitive.ObjectIDFromHex(userID)

	if err != nil {
		log.Println(err)
		return ErrUserIdIsNotValid
	}

	filter := bson.D{{Key: "_id", Value: id}}

	update := bson.M{"$pull": bson.M{"usercart": bson.M{"_id": productID}}}

	_, err = userCollection.UpdateMany(ctx, filter, update)

	if err != nil {
		return ErrCannotRemoveItemFromCart
	}

	return nil
}

func BuyItemFromCart(ctx context.Context, userCollection *mongo.Collection, userID string) error {

	id, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Println(err)
		return ErrUserIdIsNotValid
	}

	var user models.User

	if err := userCollection.FindOne(ctx, bson.M{"_id": id}).Decode(&user); err != nil {
		log.Println(err)
		return ErrUserIdIsNotValid
	}

	if len(user.UserCart) == 0 {
		return ErrCartIsEmpty
	}

	var orderCart models.Order

	orderCart.Order_ID = primitive.NewObjectID()
	orderCart.Ordered_at = time.Now()
	orderCart.Order_cart = user.UserCart
	orderCart.Payment_method.COD = true

	for _, item := range user.UserCart {
		orderCart.Price += item.Price
	}

	update := bson.M{
		"$push": bson.M{"orders": orderCart},
		"$set":  bson.M{"usercart": make([]models.ProductUser, 0)},
	}

	if _, err := userCollection.UpdateOne(ctx, bson.M{"_id": id}, update); err != nil {
		log.Println(err)
		return ErrCannotBuyCartItem
	}

	return nil
}

// func InstantBuyer(ctx context.Context, userCollection, prodCollection *mongo.Collection, productID primitive.ObjectID, userID string) error {

// 	id, err := primitive.ObjectIDFromHex(userID)

// 	if err != nil {
// 		log.Println(err)
// 		return ErrUserIdIsNotValid
// 	}

// 	var product_details models.ProductUser
// 	var order_details models.Order

// 	order_details.Order_ID = primitive.NewObjectID()

// 	order_details.Ordered_at = time.Now()
// 	order_details.Order_cart = make([]models.ProductUser, 0)
// 	order_details.Payment_method.COD = true

// 	err = prodCollection.FindOne(ctx, bson.D{{Key: "_id", Value: productID}}).Decode(&product_details)

// 	if err != nil {
// 		log.Println("Product not found", err)
// 		return ErrCannotFindProduct
// 	}

// 	order_details.Order_cart = append(order_details.Order_cart, product_details)

// 	order_details.Price = product_details.Price

// 	filter := bson.D{{Key: "_id", Value: id}}

// 	update := bson.D{{Key: "$push", Value: bson.D{{Key: "orders", Value: order_details}}}}

// 	_, err = userCollection.UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		log.Println("Error updating user collection", err)
// 		return err
// 	}

// 	filter1 := bson.D{{Key: "_id", Value: id}}

// 	update1 := bson.M{"$push": bson.M{"orders.$[].order_list": product_details}}

// 	_, err = userCollection.UpdateOne(ctx, filter1, update1)
// 	if err != nil {
// 		log.Println(err)
// 	}
// 	return nil

// }

func InstantBuyer(ctx context.Context, userCollection, prodCollection *mongo.Collection, productID primitive.ObjectID, userID string) error {

	log.Println("Using prodCollection:", prodCollection.Name())

	id, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Println(err)
		return ErrUserIdIsNotValid
	}

	log.Println("Got this product ID from controllers:", productID)

	var product_details models.ProductUser
	err = prodCollection.FindOne(ctx, bson.M{"_id": productID}).Decode(&product_details)

	if err != nil {
		log.Println("Product not found", err)
		log.Println(product_details)
		return ErrCannotFindProduct
	}

	// Retrieve the user's current cart from the user collection
	var user_details models.User
	err = userCollection.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&user_details)
	if err != nil {
		log.Println("User not found", err)
		return ErrUserIdIsNotValid
	}

	// Prepare the order details
	var order_details models.Order
	order_details.Order_ID = primitive.NewObjectID()
	order_details.Ordered_at = time.Now()
	order_details.Payment_method.COD = true
	order_details.Price = product_details.Price

	// If the user already has products in their cart, include them in the order
	order_details.Order_cart = append(user_details.UserCart, product_details)

	// Calculate the total price for the order (sum of all products in the cart)
	totalPrice := 0
	for _, item := range order_details.Order_cart {
		totalPrice += item.Price
	}
	order_details.Price = totalPrice

	// Push the new order into the user's orders
	filter := bson.D{{Key: "_id", Value: id}}
	update := bson.D{{Key: "$push", Value: bson.D{{Key: "orders", Value: order_details}}}}

	_, err = userCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		log.Println("Error updating user collection", err)
		return err
	}

	// empty_cart := make([]models.ProductUser, 0)

	filter1 := bson.D{{Key: "_id", Value: id}}

	update1 := bson.D{{Key: "$set", Value: bson.D{
		{Key: "usercart", Value: bson.A{}},
	}}}

	_, err = userCollection.UpdateOne(ctx, filter1, update1)

	if err != nil {
		log.Println("Error emptying the cart after placing the instant order", err)
		return err
	}
	return nil
}
