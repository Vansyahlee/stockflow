import { useState } from 'react'
import ProductsPage from './page/ProductsPage'
import SalesOrdersPage from './page/SalesOrders'
import './App.css'

function App() {
  const [page, setPage] = useState('products')

  return (
    <div className="layout">
      <aside className="sidebar">
        <h2 className="brand">
          Stock<span className="brand-blue">Flow</span>
        </h2>

        <nav aria-label="Main navigation">
          <button
            className={page === 'products' ? 'nav-link active' : 'nav-link'}
            onClick={() => setPage('products')}
          >
            Products
          </button>

          <button
            className={page === 'orders' ? 'nav-link active' : 'nav-link'}
            onClick={() => setPage('orders')}
          >
            Sales Orders
          </button>
        </nav>
      </aside>

      <main className="content">
        {page === 'products' ? (
          <ProductsPage />
        ) : (
          <SalesOrdersPage />
        )}
      </main>
    </div>
  )
}

export default App
