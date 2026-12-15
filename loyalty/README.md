# Basket and Loyalty Points

The second version adds user accounts and loyalty behavior to the basket’s domain model.

Set `BASKET_DATABASE_DSN` in the environment to your local PostgreSQL connection string. For the version that signs user tokens, also set `BASKET_JWT_SECRET`. Run `go run .` from this directory. Use `go test ./...` to compile and check all packages.
