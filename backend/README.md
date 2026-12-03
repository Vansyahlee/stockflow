# StockFlow Backend

Backend API for the StockFlow inventory and sales order management system.

Built with Go and PostgreSQL to manage products, stock movements, and sales orders.

## Technologies

- Go (net/http)
- PostgreSQL
- pgxpool
- Docker Compose

## Features

- Add, update, and delete products.
- Search products with pagination.
- Adjust stock using Stock In and Stock Out.
- Record stock movement history.
- Create sales orders with multiple products.
- Validate stock before processing orders.
- Cancel orders and restore stock.

Stock updates and order processing use database transactions to keep the data consistent.

## Running the Backend

Start PostgreSQL from the project root:

```powershell
docker compose up -d
```

Open the backend directory:

```powershell
cd backend
go run ./cmd/api
```

The API runs at `http://localhost:8080`.

Make sure the database is configured and migrations have been applied.

## API Endpoints

**Products**

- `GET /api/products` — List products.
- `POST /api/products` — Add product.
- `PUT /api/products/{id}` — Update product.
- `DELETE /api/products/{id}` — Delete product.
- `POST /api/products/{id}/stock` — Adjust stock.
- `GET /api/products/{id}/movements` — Stock history.

**Sales Orders**

- `POST /api/orders` — Create order.
- `GET /api/orders/{id}` — Order detail.
- `POST /api/orders/{id}/cancel` — Cancel order.

## Testing

Run the Go test command:

```powershell
go test ./...
```

The frontend is developed separately using React and TypeScript.
