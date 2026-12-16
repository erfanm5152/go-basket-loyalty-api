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

## Follow one basket through completion

```mermaid
flowchart LR
    account["Create account or sign in"] --> token["Receive signed token"]
    token --> create["POST basket · receive numeric ID"]
    create --> pending["PENDING"]
    pending -->|"PATCH data"| pending
    pending -->|"PATCH state to COMPLETED"| completed["COMPLETED"]
    completed -->|"Later PATCH"| blocked["HTTP 403"]
```

Send `{"state":"COMPLETED"}` to `PATCH /basket/<id>` with the same account token. The successful response is HTTP 200 with the basket record, including its ID, username and updated state. The repository only permits updates while the stored state is `PENDING`, so a subsequent patch of that basket returns HTTP 403. This diagram follows the pending-to-completed path. The create endpoint also accepts an explicit valid state.

[Account handler](internal/infra/http/handler/user.go) · [Basket handler](internal/infra/http/handler/basket.go) · [Persistence](internal/infra/repository/basketsql/basket.go)
