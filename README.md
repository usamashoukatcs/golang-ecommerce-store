# Go E-commerce Store API

An e-commerce backend in Go with Gin and MongoDB: user accounts, product catalogue, cart, address and orders.

## Features

- Sign up and log in. Passwords are hashed with bcrypt, and a JWT is issued in an HttpOnly cookie.
- Product catalogue with listing and case-insensitive search by name. Only admins can add products.
- Cart: add and remove items, view the cart with its total.
- Checkout: order the whole cart, or "instant buy" a product (cash on delivery).
- One saved delivery address per user, which can be added, edited and deleted.

## Tech stack

Go · Gin · MongoDB (official Go driver) · golang-jwt v5 · bcrypt · go-playground/validator · Docker Compose

## Structure

```
main.go         startup, route groups, secret check
routes/         public routes (signup, login, products, search)
controllers/    handlers for users, products, cart and address
database/       MongoDB connection and cart/order logic
middleware/     JWT cookie authentication and admin check
helper/         token creation and validation
models/         data models
```

## API

| Method | Path | Auth |
|---|---|---|
| POST | `/users/signup`, `/users/login` | – |
| GET | `/users/product-view`, `/users/search?name=` | – |
| POST | `/admin/add-product` | admin |
| POST / DELETE | `/addtocart?id=<product>`, `/removeitem?id=<product>` | cookie |
| GET | `/viewcart` | cookie |
| POST | `/cartcheckout`, `/instantbuy?id=<product>` | cookie |
| POST / PUT / DELETE | `/addaddress`, `/edithomeaddress`, `/deleteaddresses` | cookie |

Cart, order and address routes always act on the logged-in user.

## Setup

```bash
cp .env.example .env        # fill in the values
docker compose up -d        # MongoDB + mongo-express on localhost only
go run .                    # API on PORT (default 8000)
```

`SECRET_KEY` must be at least 32 random characters. `ADMIN_EMAILS` lists the accounts that may add products. For local development over plain http, set `COOKIE_SECURE=false`.

## Security

- Passwords are hashed with bcrypt (cost 14) and never returned by the API.
- JWTs are signed with HS256, and validation accepts only HS256 and requires an expiry. The server refuses to start unless `SECRET_KEY` is at least 32 characters.
- The session cookie is `HttpOnly`, `SameSite=Strict`, and `Secure` by default. State-changing routes use POST, PUT or DELETE, not GET.
- Authorisation: the user ID comes only from the token, so users can't read or change another user's cart, orders or address. Adding products needs an admin account.
- Login returns the same error for an unknown email and a wrong password.
- Search input is escaped before it's used in a MongoDB regex, and is limited to 100 characters.
- Input validation on signup (email format, lengths, required fields), on product creation and on all IDs.
- MongoDB and mongo-express only listen on localhost in Docker Compose, use credentials from `.env`, and mongo-express needs a login.
- No known vulnerabilities in the dependencies (govulncheck, December 2026).

## Limitations and future work

- No payment integration (orders are cash on delivery) and no stock tracking.
- There is no refresh endpoint. The refresh token is created but not used, and both tokens are stored in the database in plain text.
- No rate limiting.
- No automated tests.

## Credits

The structure (cart, address, instant-buy and order flows on MongoDB) follows a popular Go + Gin + MongoDB e-commerce tutorial. This version fixes its authorisation and checkout bugs and adds the security measures above.
