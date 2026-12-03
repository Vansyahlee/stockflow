
import { useEffect } from 'react'
import { useState } from 'react'
import { deleteProduct } from '../services/api'
import { getProducts } from '../services/api'
import ProductFeature from '../components/ProductFeature'
import type { Product } from '../types'
import { errorMessage } from '../utils/format'
import { money } from '../utils/format'
import { timeAgo } from '../utils/format'

type Filter = 'all' | 'active' | 'inactive' | 'low'
type Dialog = 'add' | 'edit' | 'stock' | 'history'

function ProductsPage() {
    // Product data
    const [allProducts, setAllProducts] = useState<Product[]>([])
    const [products, setProducts] = useState<Product[]>([])
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState('')
    const [notice, setNotice] = useState('')
    const [revision, setRevision] = useState(0)

    // Search and filters
    const [search, setSearch] = useState('')
    const [query, setQuery] = useState('')
    const [filter, setFilter] = useState<Filter>('all')
    const [page, setPage] = useState(1)
    const [dialog, setDialog] = useState<Dialog | null>(null)
    const [selected, setSelected] = useState<Product | null>(null)

    // Search delay
    useEffect(() => {
        const timer = window.setTimeout(() => setQuery(search.trim()), 350)
        return () => window.clearTimeout(timer)
    }, [search])

    // Load products
    useEffect(() => {
        let mounted = true

        async function loadProducts() {
            setLoading(true)
            setError('')

            try {
                const all = await getProducts()
                const matching = query ? await getProducts(query) : all

                if (mounted) {
                    setAllProducts(all)
                    setProducts(matching)
                }
            } catch (cause) {
                if (mounted) setError(errorMessage(cause))
            } finally {
                if (mounted) setLoading(false)
            }
        }

        void loadProducts()

        return () => {
            mounted = false
        }
    }, [query, revision])

    // Filter products
    const filtered = products.filter((product) => {
        if (filter === 'active') return product.is_active
        if (filter === 'inactive') return !product.is_active
        if (filter === 'low') return product.stock <= 10
        return true
    })

    // Pagination
    const pageSize = 5
    const pageCount = Math.max(1, Math.ceil(filtered.length / pageSize))
    const currentPage = Math.min(page, pageCount)
    const visible = filtered.slice((currentPage - 1) * pageSize, currentPage * pageSize)

    useEffect(() => {
        if (!loading) {
            setPage((current) => Math.min(current, pageCount))
        }
    }, [loading, pageCount])

    // Summary data
    const activeCount = allProducts.filter((product) => product.is_active).length
    const lowCount = allProducts.filter((product) => product.stock <= 10).length
    const totalValue = allProducts.reduce((sum, product) => sum + product.price * product.stock, 0)

    // Open product feature
    function openDialog(mode: Dialog, product: Product | null = null) {
        setSelected(product)
        setDialog(mode)
    }

    // Refresh product list
    function handleSaved(message: string) {
        setDialog(null)
        setNotice(message)
        setRevision((value) => value + 1)
    }

    // Delete product
    async function handleDelete(product: Product) {
        if (!window.confirm(`Delete ${product.name}?`)) return

        try {
            await deleteProduct(product.id)
            handleSaved('Product deleted.')
        } catch (cause) {
            setNotice(errorMessage(cause))
        }
    }

    return (
        <>
            {notice && (
                <div className="notice" role="status">
                    {notice}
                    <button type="button" onClick={() => setNotice('')}>×</button>
                </div>
            )}

            {/* Page header */}
            <header className="page-header">
                <div>
                    <h1>Products</h1>
                    <p>Manage products and warehouse stock.</p>
                </div>

                <button type="button" className="primary" onClick={() => openDialog('add')}>
                    + Add Product
                </button>
            </header>

            {/* Inventory summary */}
            <section className="stats" aria-label="Inventory summary">
                <div className="stat">
                    <span>Total Products</span>
                    <strong>{loading ? '—' : allProducts.length}</strong>
                </div>

                <div className="stat">
                    <span>Active Products</span>
                    <strong>{loading ? '—' : activeCount}</strong>
                </div>

                <div className="stat">
                    <span>Total Stock Value</span>
                    <strong>{loading ? '—' : money(totalValue)}</strong>
                </div>

                <div className="stat">
                    <span>Low Stock (≤ 10)</span>
                    <strong>{loading ? '—' : lowCount}</strong>
                </div>
            </section>

            {/* Product table */}
            <section className="panel">
                <div className="toolbar">
                    <input
                        aria-label="Search products"
                        placeholder="Search products or SKU..."
                        value={search}
                        onChange={(event) => {
                            setSearch(event.target.value)
                            setPage(1)
                        }}
                    />

                    <select
                        aria-label="Filter products"
                        value={filter}
                        onChange={(event) => {
                            setFilter(event.target.value as Filter)
                            setPage(1)
                        }}
                    >
                        <option value="all">All</option>
                        <option value="active">Active</option>
                        <option value="inactive">Inactive</option>
                        <option value="low">Low stock</option>
                    </select>
                </div>

                {/* Loading and errors */}
                {loading ? (
                    <p className="empty">Loading products...</p>
                ) : error ? (
                    <div className="empty" role="alert">
                        {error}
                        <button className="link-button" onClick={() => setRevision((value) => value + 1)}>
                            Retry
                        </button>
                    </div>
                ) : filtered.length === 0 ? (
                    <p className="empty">No products found.</p>
                ) : (
                    <>
                        <div className="table-scroll">
                            <table>
                                <thead>
                                    <tr>
                                        <th>Product</th>
                                        <th>SKU</th>
                                        <th>Price</th>
                                        <th>Stock</th>
                                        <th>Status</th>
                                        <th>Last Movement</th>
                                        <th>Actions</th>
                                    </tr>
                                </thead>

                                <tbody>
                                    {visible.map((product) => (
                                        <tr key={product.id}>
                                            <td className="product-name">{product.name}</td>
                                            <td>{product.sku}</td>
                                            <td>{money(product.price)}</td>
                                            <td>{product.stock}</td>

                                            <td>
                                                <span className={product.is_active ? 'status active-status' : 'status inactive-status'}>
                                                    {product.is_active ? 'Active' : 'Inactive'}
                                                </span>
                                            </td>

                                            <td>{timeAgo(product.last_movement_at)}</td>

                                            <td>
                                                <div className="actions">
                                                    <button onClick={() => openDialog('stock', product)}>Stock</button>
                                                    <button onClick={() => openDialog('edit', product)}>Edit</button>
                                                    <button onClick={() => openDialog('history', product)}>History</button>
                                                    <button onClick={() => void handleDelete(product)}>Delete</button>
                                                </div>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>

                        {/* Pagination */}
                        <div className="pagination">
                            <span>
                                Showing {(currentPage - 1) * pageSize + 1}–
                                {Math.min(currentPage * pageSize, filtered.length)} of {filtered.length}
                            </span>

                            <div>
                                <button disabled={currentPage === 1} onClick={() => setPage(currentPage - 1)}>
                                    Previous
                                </button>

                                <span>Page {currentPage} / {pageCount}</span>

                                <button disabled={currentPage >= pageCount} onClick={() => setPage(currentPage + 1)}>
                                    Next
                                </button>
                            </div>
                        </div>
                    </>
                )}
            </section>

            {/* Product features */}
            {dialog && (
                <ProductFeature
                    key={`${dialog}-${selected?.id ?? 'new'}`}
                    mode={dialog}
                    product={selected}
                    onClose={() => setDialog(null)}
                    onSaved={handleSaved}
                />
            )}
        </>
    )
}

export default ProductsPage
