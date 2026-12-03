package routes_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/usama1031/golang-ecommerce-store/controllers"
	"github.com/usama1031/golang-ecommerce-store/helper"
	"github.com/usama1031/golang-ecommerce-store/models"
	"github.com/usama1031/golang-ecommerce-store/routes"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const testSecret = "test-secret-key-that-is-at-least-32-chars"

var client *mongo.Client

func TestMain(m *testing.M) {
	url := os.Getenv("MONGODB_URL")
	if url == "" {
		url = "mongodb://127.0.0.1:27017"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(url))
	if err == nil {
		err = client.Ping(ctx, nil)
	}
	if err != nil {
		fmt.Println("these tests need MongoDB: docker run --rm -p 127.0.0.1:27017:27017 mongo:7")
		fmt.Println(err)
		os.Exit(1)
	}

	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	os.Exit(m.Run())
}

type testEnv struct {
	router   *gin.Engine
	users    *mongo.Collection
	products *mongo.Collection
}

func setup(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("SECRET_KEY", testSecret)
	t.Setenv("ADMIN_EMAILS", "admin@example.com")

	db := client.Database(fmt.Sprintf("ecommerce_test_%d", time.Now().UnixNano()))
	t.Cleanup(func() { db.Drop(context.Background()) })

	env := &testEnv{users: db.Collection("users"), products: db.Collection("products")}

	controllers.UserCollection = env.users
	controllers.ProductCollection = env.products
	helper.UserCollection = env.users

	env.router = routes.NewRouter(controllers.NewApplication(env.products, env.users))
	return env
}

func (env *testEnv) createUser(t *testing.T, email string) models.User {
	t.Helper()
	first, last, phone := "Test", "User", email
	password := controllers.HashPassword("password123")
	u := models.User{
		ID: primitive.NewObjectID(), Email: &email, First_name: &first, Last_name: &last,
		Phone: &phone, Password: &password,
		UserCart: []models.ProductUser{}, Address_details: []models.Address{}, Order_status: []models.Order{},
	}
	u.User_id = u.ID.Hex()
	if _, err := env.users.InsertOne(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	return u
}

func (env *testEnv) createProduct(t *testing.T, name string) primitive.ObjectID {
	t.Helper()
	price := uint64(100)
	p := models.Product{Product_ID: primitive.NewObjectID(), Product_name: &name, Price: &price}
	if _, err := env.products.InsertOne(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	return p.Product_ID
}

func (env *testEnv) reload(t *testing.T, u models.User) models.User {
	t.Helper()
	var fresh models.User
	if err := env.users.FindOne(context.Background(), bson.M{"_id": u.ID}).Decode(&fresh); err != nil {
		t.Fatal(err)
	}
	return fresh
}

func tokenFor(t *testing.T, u models.User) string {
	t.Helper()
	token, _, err := helper.GenerateToken(*u.Email, *u.First_name, *u.Last_name, u.User_id)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func signToken(t *testing.T, key string, claims jwt.Claims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func send(router *gin.Engine, method, path, token string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "token", Value: token})
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestRequestsWithoutAValidTokenAreRejected(t *testing.T) {
	env := setup(t)
	victim := env.createUser(t, "alice@example.com")

	claimsFor := func(expires time.Time) *helper.SignedDetails {
		return &helper.SignedDetails{
			Email: *victim.Email, Uid: victim.User_id,
			RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expires)},
		}
	}

	noneToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claimsFor(time.Now().Add(time.Hour))).
		SignedString(jwt.UnsafeAllowNoneSignatureType)

	bob := env.createUser(t, "bob@example.com")
	valid := tokenFor(t, bob)
	parts := strings.Split(valid, ".")
	payload, _ := base64.RawURLEncoding.DecodeString(parts[1])
	payload = bytes.Replace(payload, []byte(bob.User_id), []byte(victim.User_id), 1)
	tampered := parts[0] + "." + base64.RawURLEncoding.EncodeToString(payload) + "." + parts[2]

	cases := map[string]string{
		"no token":                      "",
		"garbage token":                 "not-a-jwt",
		"signed with the wrong key":     signToken(t, "attacker-guessed-key-attacker-guessed", claimsFor(time.Now().Add(time.Hour))),
		"signed with an empty key":      signToken(t, "", claimsFor(time.Now().Add(time.Hour))),
		"alg none (no signature)":       noneToken,
		"expired":                       signToken(t, testSecret, claimsFor(time.Now().Add(-time.Minute))),
		"no expiry claim":               signToken(t, testSecret, &helper.SignedDetails{Uid: victim.User_id}),
		"user id swapped after signing": tampered,
	}

	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			rec := send(env.router, http.MethodGet, "/viewcart", token, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body)
			}
		})
	}

	t.Run("a correctly signed token is accepted", func(t *testing.T) {
		rec := send(env.router, http.MethodGet, "/viewcart", valid, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
		}
	})
}

func TestUserCannotTouchAnotherUsersCartOrAddress(t *testing.T) {
	env := setup(t)
	alice := env.createUser(t, "alice@example.com")
	bob := env.createUser(t, "bob@example.com")
	laptop := env.createProduct(t, "Alice's laptop")

	if rec := send(env.router, http.MethodPost, "/addtocart?id="+laptop.Hex(), tokenFor(t, alice), nil); rec.Code != http.StatusOK {
		t.Fatalf("alice could not add to her cart: %d", rec.Code)
	}
	if rec := send(env.router, http.MethodPost, "/addaddress", tokenFor(t, alice), map[string]string{"city_name": "Lisbon"}); rec.Code != http.StatusOK {
		t.Fatalf("alice could not add her address: %d", rec.Code)
	}

	bobToken := tokenFor(t, bob)
	aliceID := alice.User_id

	t.Run("bob cannot view alice's cart by passing her id", func(t *testing.T) {
		rec := send(env.router, http.MethodGet, "/viewcart?userID="+aliceID+"&id="+aliceID, bobToken, nil)
		if strings.Contains(rec.Body.String(), "Alice's laptop") {
			t.Fatalf("bob saw alice's cart: %s", rec.Body)
		}
	})

	t.Run("bob cannot remove items from alice's cart", func(t *testing.T) {
		send(env.router, http.MethodDelete, "/removeitem?id="+laptop.Hex()+"&userID="+aliceID, bobToken, nil)
		if len(env.reload(t, alice).UserCart) != 1 {
			t.Fatal("bob removed an item from alice's cart")
		}
	})

	t.Run("bob cannot check out alice's cart", func(t *testing.T) {
		rec := send(env.router, http.MethodPost, "/cartcheckout?userID="+aliceID, bobToken, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 (bob's own cart is empty), got %d", rec.Code)
		}
		if a := env.reload(t, alice); len(a.UserCart) != 1 || len(a.Order_status) != 0 {
			t.Fatal("alice's cart was checked out by bob")
		}
	})

	t.Run("bob cannot edit alice's address", func(t *testing.T) {
		rec := send(env.router, http.MethodPut, "/edithomeaddress?id="+aliceID, bobToken, map[string]string{"city_name": "Hacked"})
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 (bob has no address), got %d", rec.Code)
		}
		if city := *env.reload(t, alice).Address_details[0].City; city != "Lisbon" {
			t.Fatalf("alice's city changed to %q", city)
		}
	})

	t.Run("bob cannot delete alice's address", func(t *testing.T) {
		send(env.router, http.MethodDelete, "/deleteaddresses?id="+aliceID, bobToken, nil)
		if len(env.reload(t, alice).Address_details) != 1 {
			t.Fatal("bob deleted alice's address")
		}
	})
}

func TestSignupCannotChooseIdsOrBecomeAdmin(t *testing.T) {
	env := setup(t)
	alice := env.createUser(t, "alice@example.com")
	chosenID := primitive.NewObjectID()

	rec := send(env.router, http.MethodPost, "/users/signup", "", map[string]any{
		"first_name": "Mallory",
		"last_name":  "Attacker",
		"email":      "mallory@example.com",
		"Password":   "password123",
		"phone":      "555-0100",
		"ID":         chosenID,
		"user_id":    alice.User_id,
		"usercart":   []map[string]any{{"product_name": "free tv", "price": 0}},
		"orders":     []map[string]any{{"price": 0}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup failed: %d %s", rec.Code, rec.Body)
	}

	var mallory models.User
	env.users.FindOne(context.Background(), bson.M{"email": "mallory@example.com"}).Decode(&mallory)

	if mallory.ID == chosenID || mallory.User_id == alice.User_id {
		t.Error("client chose its own id")
	}
	if len(mallory.UserCart) != 0 || len(mallory.Order_status) != 0 {
		t.Error("client pre-filled its cart or order history")
	}

	product := map[string]any{"product_name": "Phone", "price": 10}

	t.Run("a normal user cannot add products", func(t *testing.T) {
		rec := send(env.router, http.MethodPost, "/admin/add-product", tokenFor(t, mallory), product)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})

	t.Run("a user listed in ADMIN_EMAILS can", func(t *testing.T) {
		admin := env.createUser(t, "admin@example.com")
		rec := send(env.router, http.MethodPost, "/admin/add-product", tokenFor(t, admin), product)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}
	})
}

func TestStateChangingRoutesRejectGET(t *testing.T) {
	env := setup(t)
	alice := env.createUser(t, "alice@example.com")
	token := tokenFor(t, alice)
	laptop := env.createProduct(t, "Laptop")
	send(env.router, http.MethodPost, "/addaddress", token, map[string]string{"city_name": "Lisbon"})

	for _, path := range []string{
		"/addtocart?id=" + laptop.Hex(),
		"/removeitem?id=" + laptop.Hex(),
		"/cartcheckout",
		"/instantbuy?id=" + laptop.Hex(),
		"/addaddress",
		"/edithomeaddress",
		"/deleteaddresses",
		"/admin/add-product",
	} {
		t.Run(path, func(t *testing.T) {
			rec := send(env.router, http.MethodGet, path, token, nil)
			if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("GET %s returned %d", path, rec.Code)
			}
		})
	}

	a := env.reload(t, alice)
	if len(a.UserCart) != 0 || len(a.Order_status) != 0 || len(a.Address_details) != 1 {
		t.Fatal("a GET request changed alice's data")
	}
}

func TestLoginCookieIsNotSentCrossSite(t *testing.T) {
	env := setup(t)
	env.createUser(t, "alice@example.com")

	rec := send(env.router, http.MethodPost, "/users/login", "", map[string]string{
		"email": "alice@example.com", "Password": "password123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body)
	}

	cookie := rec.Header().Get("Set-Cookie")
	for _, attr := range []string{"token=", "HttpOnly", "Secure", "SameSite=Strict"} {
		if !strings.Contains(cookie, attr) {
			t.Errorf("cookie is missing %s: %s", attr, cookie)
		}
	}
}
