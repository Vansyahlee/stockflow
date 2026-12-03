# StockFlow Frontend

Frontend application for StockFlow, built with React, TypeScript, and Vite.

This application provides a simple interface for managing products, inventory, and sales orders.

## Technologies

- React
- TypeScript
- Vite
- CSS
- Fetch API

## Features

**Products**

- View, add, edit, and delete products.
- Search and filter products.
- Adjust stock quantities.
- View stock movement history.
- Display inventory summary.

**Sales Orders**

- Create orders with multiple products.
- Validate product quantities.
- View order details and total prices.
- Cancel orders and restore stock.

The frontend communicates with the Go backend through a shared API service.

Product prices are formatted in Indonesian Rupiah, and stock movement times are displayed in a readable format.

## Running the Frontend

Make sure the Go backend is running first.

Open the frontend directory:

```powershell
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173` in your browser.

## Build

```powershell
npm run build
```

## API Connection

API requests are handled in `src/services/api.ts`.

Vite forwards requests from `/api` to the Go backend at `http://localhost:8080`.

The backend handles product data, stock validation, order totals, and database transactions.
