
import { useEffect } from 'react'
import { useState } from 'react'
import { ApiError } from '../services/api'
import { cancelOrder } from '../services/api'
import { createOrder } from '../services/api'
import { getProducts } from '../services/api'
import type { Product } from '../types'
import type { SalesOrder } from '../types'
import { errorMessage } from '../utils/format'
import { money } from '../utils/format'

type OrderLine = {
    sku: string
    qty: string
}

function SalesOrdersPage() {
    // Product data
    const [products, setProducts] = useState<Product[]>([])
    const [loading, setLoading] = useState(true)
    const [loadError, setLoadError] = useState('')
    const [retry, setRetry] = useState(0)

    // Order form
    const [customer, setCustomer] = useState('')
    const [items, setItems] = useState<OrderLine[]>([{ sku: '', qty: '1' }])
    const [order, setOrder] = useState<SalesOrder | null>(null)
    const [error, setError] = useState('')
    const [errorSku, setErrorSku] = useState('')
    const [notice, setNotice] = useState('')
    const [busy, setBusy] = useState(false)

    // Load products
    useEffect(() => {
        let mounted = true

        async function loadProducts() {
            setLoading(true)
            setLoadError('')

            try {
                const data = await getProducts()
                if (mounted) setProducts(data)
            } catch (cause) {
                if (mounted) setLoadError(errorMessage(cause))
            } finally {
                if (mounted) setLoading(false)
            }
        }

        void loadProducts()

        return () => {
            mounted = false
        }
    }, [retry])

    // Update order item
    function updateItem(index: number, field: keyof OrderLine, value: string) {
        setItems((current) => current.map((item, position) => (
            position === index ? { ...item, [field]: value } : item
        )))
    }

    // Create order
    async function handleCreate() {
        setError('')
        setErrorSku('')
        setNotice('')

        // Validate items
        const invalidItem = items.some((item) => (
            !item.sku ||
            !/^\d+$/.test(item.qty) ||
            Number(item.qty) < 1 ||
            Number(item.qty) > 2147483647
        ))

        if (!customer.trim() || invalidItem) {
            setError('Enter a customer, product, and valid quantity.')
            return
        }

        // Check duplicate SKU
        if (new Set(items.map((item) => item.sku)).size !== items.length) {
            setError('Do not select the same SKU twice.')
            return
        }

        setBusy(true)

        try {
            // Save order
            const created = await createOrder(
                customer.trim(),
                items.map((item) => ({
                    sku: item.sku,
                    qty: Number(item.qty),
                }))
            )

            setOrder(created)
            setCustomer('')
            setItems([{ sku: '', qty: '1' }])
            setNotice(`Order #${created.id} created.`)
        } catch (cause) {
            setError(errorMessage(cause))
            if (cause instanceof ApiError) setErrorSku(cause.sku ?? '')
        } finally {
            setBusy(false)
        }
    }

    // Cancel order
    async function handleCancel() {
        if (!order || !window.confirm(`Cancel order #${order.id}?`)) return

        setBusy(true)
        setError('')

        try {
            await cancelOrder(order.id)
            setNotice(`Order #${order.id} cancelled. Stock restored.`)
            setOrder(null)
            setCustomer('')
            setItems([{ sku: '', qty: '1' }])
        } catch (cause) {
            setError(errorMessage(cause))
        } finally {
            setBusy(false)
        }
    }

    return (
        <>
            {/* Order message */}
            {notice && (
                <div className="notice" role="status">
                    {notice}
                    <button type="button" onClick={() => setNotice('')}>×</button>
                </div>
            )}

            {/* Page header */}
            <header className="page-header">
                <div>
                    <h1>Sales Orders</h1>
                    <p>Create an order and view its details.</p>
                </div>
            </header>

            <section className="order-grid">
                {/* Create order form */}
                <form
                    className="panel form-panel"
                    onSubmit={(event) => {
                        event.preventDefault()
                        void handleCreate()
                    }}
                >
                    <h2>Create Order</h2>

                    <label>
                        Customer
                        <input
                            placeholder="Customer name"
                            value={customer}
                            onChange={(event) => setCustomer(event.target.value)}
                            required
                        />
                    </label>

                    {/* Select products */}
                    {loading ? (
                        <p className="muted">Loading products...</p>
                    ) : loadError ? (
                        <div role="alert">
                            <p className="form-error">{loadError}</p>
                            <button className="secondary" type="button" onClick={() => setRetry((value) => value + 1)}>
                                Retry
                            </button>
                        </div>
                    ) : (
                        items.map((item, index) => (
                            <div className="order-line" key={index}>
                                <label>
                                    Product
                                    <select
                                        value={item.sku}
                                        aria-invalid={errorSku !== '' && errorSku === item.sku}
                                        onChange={(event) => updateItem(index, 'sku', event.target.value)}
                                        required
                                    >
                                        <option value="">Choose SKU</option>
                                        {products.filter((product) => product.is_active).map((product) => (
                                            <option key={product.id} value={product.sku}>
                                                {product.sku} — {product.name}
                                            </option>
                                        ))}
                                    </select>
                                </label>

                                <label>
                                    Qty
                                    <input
                                        inputMode="numeric"
                                        value={item.qty}
                                        onChange={(event) => updateItem(index, 'qty', event.target.value)}
                                        required
                                    />
                                </label>

                                {items.length > 1 && (
                                    <button
                                        className="secondary small"
                                        type="button"
                                        onClick={() => setItems((current) => current.filter((_, position) => position !== index))}
                                    >
                                        Remove
                                    </button>
                                )}
                            </div>
                        ))
                    )}

                    {/* Add order item */}
                    <button
                        className="secondary"
                        type="button"
                        disabled={busy || loading || Boolean(loadError)}
                        onClick={() => setItems((current) => [...current, { sku: '', qty: '1' }])}
                    >
                        + Add Item
                    </button>

                    {error && <p className="form-error" role="alert">{error}</p>}

                    {/* Submit order */}
                    <button className="primary" type="submit" disabled={busy || loading || Boolean(loadError)}>
                        {busy ? 'Saving...' : 'Create Order'}
                    </button>
                </form>

                {/* Order detail */}
                <section className="panel form-panel">
                    <h2>Order Detail</h2>

                    {order ? (
                        <div className="order-detail">
                            <p>
                                <b>Order #{order.id}</b>
                                <span className="status active-status">{order.status}</span>
                            </p>

                            <p>Customer: {order.customer}</p>

                            {/* Ordered items */}
                            {order.items.map((item) => {
                                const name = products.find((product) => product.sku === item.sku)?.name

                                return (
                                    <div className="detail-item" key={item.sku}>
                                        <span>
                                            {name ?? item.sku} × {item.qty}
                                            {name && <small>{item.sku}</small>}
                                        </span>
                                        <span>{money(item.unit_price * item.qty)}</span>
                                    </div>
                                )
                            })}

                            {/* Order total */}
                            <div className="detail-total">
                                <strong>Total</strong>
                                <strong>{money(order.total)}</strong>
                            </div>

                            <button
                                className="secondary"
                                type="button"
                                disabled={busy}
                                onClick={() => void handleCancel()}
                            >
                                Cancel Order
                            </button>
                        </div>
                    ) : (
                        <p className="muted">Order details will appear here after creation.</p>
                    )}
                </section>
            </section>
        </>
    )
}

export default SalesOrdersPage
