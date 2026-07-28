# Go Save JSON to PostgreSQL

REST API for saving and retrieving JSON data to/from PostgreSQL using Go, Echo framework, sqlc, and oapi-codegen.

## 📁 Project Structure

```go-save-json-postgresql/
├── api/
│ ├── cfg.yaml # oapi-codegen configuration
│ └── openapi.yaml # OpenAPI 3.0 specification
├── cmd/
│ └── main.go # Application entry point
├── internal/
│ ├── api/
│ │ └── server.gen.go # Auto-generated OpenAPI code
│ ├── config/
│ │ └── config.go # Configuration loader
│ ├── db/
│ │ ├── db.go # Auto-generated database interface
│ │ ├── models.go # Auto-generated database models
│ │ └── transaction_order_product.sql.go # Auto-generated queries
│ ├── handler/
│ │ ├── server.go # Server handler (delegates to specific handlers)
│ │ └── transaction_order.go # Transaction order product handler
│ └── store/
│ └── store.go # Database store (connection & queries)
├── db/
│ ├── migrations/
│ │ ├── 000001_create_table.up.sql # Create table migration
│ │ └── 000001_create_table.down.sql # Drop table migration
│ ├── queries/
│ │ └── transaction_order_product.sql # SQL queries for sqlc
│ └── sqlc.yaml # sqlc configuration
├── config-development.yml # Development configuration
├── .gitignore # Git ignore file
├── go.mod # Go module file
├── go.sum # Go dependencies checksum
├── Makefile # Build automation
└── README.md # Project documentation```


## 🚀 Quick Start

### Prerequisites

- Go 1.22 or higher
- Docker (for PostgreSQL)
- golang-migrate CLI
- sqlc CLI
- oapi-codegen CLI

### 1. Clone the Repository

```bash
git clone https://github.com/satriaardiperdana-2020/go-save-json-postgresql.git
cd go-save-json-postgresql

### 2. DDL PostgreSQL Database

CREATE TABLE public.tb_transaction_order_product (
	tbtop_id bigserial NOT NULL,
	tbtop_note json NOT NULL,
	CONSTRAINT tb_transaction_order_product_pk PRIMARY KEY (tbtop_id)
);

### 3. generate sqlc code

```bash
sqlc generate

### 4. generate oapi-codegen code

```bash
oapi-codegen -config generate.yaml openapi.yaml

### 5. Run the Application

```bash
go run cmd/main.go

TEST

🔌 API Endpoints
Base URL: http://localhost:8080/api/v1

bash
```
# Simple product
curl -X POST http://localhost:8080/api/v1/transaction-order-products \
  -H "Content-Type: application/json" \
  -d '{
    "tbtop_note": {
      "product_name": "Laptop",
      "quantity": 2,
      "price": 15000000
    }
  }'

# Complex JSON
curl -X POST http://localhost:8080/api/v1/transaction-order-products \
  -H "Content-Type: application/json" \
  -d '{
    "tbtop_note": {
      "order_id": "ORD-001",
      "customer": {
        "name": "John Doe",
        "email": "john@example.com",
        "phone": "08123456789"
      },
      "items": [
        {"name": "Item 1", "qty": 2, "price": 100000},
        {"name": "Item 2", "qty": 1, "price": 200000}
      ],
      "total": 400000,
      "payment_method": "transfer",
      "shipping_address": "Jl. Sudirman No. 123, Jakarta"
    }
  }'

# Array data
curl -X POST http://localhost:8080/api/v1/transaction-order-products \
  -H "Content-Type: application/json" \
  -d '{
    "tbtop_note": {
      "tags": ["electronics", "laptop", "sale"],
      "categories": ["tech", "computers"]
    }
  }' ```


Get by ID (GET)
bash

# Get product with ID 1
curl http://localhost:8080/api/v1/transaction-order-products/1

# Pretty print with jq
curl -s http://localhost:8080/api/v1/transaction-order-products/1 | jq

# Get non-existent product (404)
curl http://localhost:8080/api/v1/transaction-order-products/99999