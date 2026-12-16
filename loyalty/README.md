# User-scoped basket API

## Problem and solution

Associate basket operations with a user identity. The account endpoint returns a signed token. The basket handler reads that token from `Authorization`, extracts the username, and passes it to the repository so reads and updates are scoped to that user. The update path rejects a basket that has already reached `COMPLETED`.

Set `BASKET_DATABASE_DSN` and a local `BASKET_JWT_SECRET`, then run `go run .` from this directory. The program migrates the account and basket tables.

1. Send a local demonstration username and password to `POST /user/`.
2. Read the `token` field from its JSON response.
3. Send the token as the value of the `Authorization` header when using `/basket/`. The archived handler expects the token by itself.
4. Create a pending basket, read it by its ID, then patch its state to `COMPLETED` if desired.

```bash
curl -i -H "Authorization: $token" http://127.0.0.1:8888/basket/
```

[Account handler](internal/infra/http/handler/user.go) · [Basket handler](internal/infra/http/handler/basket.go) · [Persistence](internal/infra/repository/basketsql/basket.go)
