
import { useEffect } from 'react'
import { useState } from 'react'
import type { FormEvent } from 'react'
import { adjustStock } from '../services/api'
import { createProduct } from '../services/api'
import { getMovements } from '../services/api'
import { updateProduct } from '../services/api'
import type { Movement } from '../types'
import type { Product } from '../types'
import { errorMessage } from '../utils/format'

type DialogMode = 'add' | 'edit' | 'stock' | 'history'

type Props = {
    mode: DialogMode
    product: Product | null
    onClose: () => void
    onSaved: (message: string) => void
}

function ProductFeature({ mode, product, onClose, onSaved }: Props) {
    // Product fields
    const [sku, setSku] = useState(product?.sku ?? '')
    const [name, setName] = useState(product?.name ?? '')
    const [price, setPrice] = useState(String(product?.price ?? ''))
    const [active, setActive] = useState(product?.is_active ?? true)

    // Stock fields
    const [direction, setDirection] = useState<'in' | 'out'>('in')
    const [qty, setQty] = useState('1')
    const [note, setNote] = useState('')

    // History and errors
    const [movements, setMovements] = useState<Movement[]>([])
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState('')

    // Load stock history
    useEffect(() => {
        if (mode !== 'history' || !product) return

        let mounted = true

        async function loadHistory() {
            setBusy(true)
            setError('')

            try {
                const data = await getMovements(product!.id)
                if (mounted) setMovements(data)
            } catch (cause) {
                if (mounted) setError(errorMessage(cause))
            } finally {
                if (mounted) setBusy(false)
            }
        }

        void loadHistory()

        return () => {
            mounted = false
        }
    }, [mode, product])

    // Save product
    async function saveProduct(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()

        // Validate fields
        if (!sku.trim() || !name.trim() || !/^\d+$/.test(price) || Number(price) > 2147483647) {
            setError('Enter SKU, name, and a valid price.')
            return
        }

        setBusy(true)
        setError('')

        try {
            const input = {
                sku: sku.trim(),
                name: name.trim(),
                price: Number(price),
            }

            // Create or update
            if (mode === 'edit' && product) {
                await updateProduct(product.id, { ...input, is_active: active })
            } else {
                await createProduct(input)
            }

            onSaved('Product saved.')
        } catch (cause) {
            setError(errorMessage(cause))
        } finally {
            setBusy(false)
        }
    }

    // Save stock changes
    async function saveStock(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        if (!product) return

        // Validate quantity
        if (!/^\d+$/.test(qty) || Number(qty) < 1 || Number(qty) > 2147483647) {
            setError('Quantity must be a positive integer.')
            return
        }

        setBusy(true)
        setError('')

        try {
            // Update stock
            await adjustStock(product.id, {
                type: direction,
                qty: Number(qty),
                note: note.trim(),
            })

            onSaved('Stock updated.')
        } catch (cause) {
            setError(errorMessage(cause))
        } finally {
            setBusy(false)
        }
    }

    // Set window title
    const title = mode === 'add'
        ? 'Add Product'
        : mode === 'edit'
            ? 'Edit Product'
            : mode === 'stock'
                ? `Adjust Stock — ${product?.sku}`
                : `Stock History — ${product?.sku}`

    return (
        <div
            className="overlay"
            onMouseDown={(event) => {
                if (event.target === event.currentTarget && !busy) onClose()
            }}
        >
            <div className="modal" role="dialog" aria-modal="true" aria-label={title}>
                {/* Modal header */}
                <div className="modal-header">
                    <h2>{title}</h2>
                    <button type="button" className="close" disabled={busy} onClick={onClose}>
                        ×
                    </button>
                </div>

                {/* Product form */}
                {(mode === 'add' || mode === 'edit') && (
                    <form onSubmit={(event) => void saveProduct(event)}>
                        <label>
                            SKU
                            <input value={sku} onChange={(event) => setSku(event.target.value)} required />
                        </label>

                        <label>
                            Name
                            <input value={name} onChange={(event) => setName(event.target.value)} required />
                        </label>

                        <label>
                            Price (IDR)
                            <input inputMode="numeric" value={price} onChange={(event) => setPrice(event.target.value)} required />
                        </label>

                        {/* Product status */}
                        {mode === 'edit' && (
                            <label className="check">
                                <input type="checkbox" checked={active} onChange={(event) => setActive(event.target.checked)} />
                                Active
                            </label>
                        )}

                        {error && <p className="form-error" role="alert">{error}</p>}

                        <button className="primary" type="submit" disabled={busy}>
                            {busy ? 'Saving...' : 'Save Product'}
                        </button>
                    </form>
                )}

                {/* Stock form */}
                {mode === 'stock' && (
                    <form onSubmit={(event) => void saveStock(event)}>
                        <p className="muted">Available stock: {product?.stock ?? 0}</p>

                        <label>
                            Direction
                            <select value={direction} onChange={(event) => setDirection(event.target.value as 'in' | 'out')}>
                                <option value="in">Stock In</option>
                                <option value="out">Stock Out</option>
                            </select>
                        </label>

                        <label>
                            Quantity
                            <input inputMode="numeric" value={qty} onChange={(event) => setQty(event.target.value)} required />
                        </label>

                        <label>
                            Note
                            <input value={note} onChange={(event) => setNote(event.target.value)} placeholder="Optional note" />
                        </label>

                        {error && <p className="form-error" role="alert">{error}</p>}

                        <button className="primary" type="submit" disabled={busy}>
                            {busy ? 'Saving...' : 'Save Stock'}
                        </button>
                    </form>
                )}

                {/* Stock history */}
                {mode === 'history' && (
                    <div className="history">
                        {busy ? (
                            <p className="muted">Loading movements...</p>
                        ) : error ? (
                            <p className="form-error" role="alert">{error}</p>
                        ) : movements.length === 0 ? (
                            <p className="muted">No movements recorded.</p>
                        ) : (
                            movements.map((movement) => (
                                <div className="detail-item" key={movement.id}>
                                    <span>
                                        {movement.type.toUpperCase()} · {movement.qty}
                                        <small>{movement.note || 'No note'}</small>
                                    </span>
                                    <span>{new Date(movement.created_at).toLocaleString('id-ID')}</span>
                                </div>
                            ))
                        )}
                    </div>
                )}
            </div>
        </div>
    )
}

export default ProductFeature
