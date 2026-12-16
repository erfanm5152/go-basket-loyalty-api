# Basic Basket API

## Problem and solution

Store a basket with an ID, timestamps, an optional JSON payload and a state. The HTTP handler validates the supplied state, uses `PENDING` as the default on create, and passes model values to the PostgreSQL repository. The repository handles list, lookup, update and delete operations.

Set `BASKET_DATABASE_DSN` to a local PostgreSQL DSN and run `go run .` from this directory. The program migrates the basket table on startup.

| Request | Result |
| --- | --- |
| `GET /basket/` | List baskets |
| `POST /basket/` | Create a basket and return its numeric ID |
| `GET /basket/<id>` | Retrieve a basket |
| `PATCH /basket/<id>` | Update the supplied fields |
| `DELETE /basket/<id>` | Remove the chosen basket |

```bash
curl -i -X POST http://127.0.0.1:8888/basket/ \
  -H 'Content-Type: application/json' -d '{"state":"PENDING"}'
```

A successful create returns HTTP 201 and a JSON number. Use that ID for the later read or update. [Handler](internal/infra/http/handler/basket.go) · [Repository](internal/infra/repository/basketsql/basket.go)
