# Go Basket and Loyalty API

Two versions of a Web Programming coursework API. The [basic version](basic/) manages baskets in PostgreSQL. The [second version](loyalty/) adds user registration, signed tokens and user-scoped basket operations.

## Problem and solution

Expose a small HTTP API for creating a basket, reading it by ID, updating its state and deleting it. In the second stage, relate the basket to a signed-in user's identity. Echo handlers parse the requests, the domain repository interface exposes basket operations, and the GORM implementation persists records. Each stage is a separate Go module and starts on `127.0.0.1:8888`.

```mermaid
flowchart LR
    request["HTTP request"] --> handler["Echo handler"]
    handler --> domain["Validate data and state"]
    domain --> store["GORM repository"]
    store --> database["PostgreSQL"]
    database --> reply["HTTP response"]
```
