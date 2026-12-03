
import type { Movement } from '../types'
import type { OrderItemInput } from '../types'
import type { Product } from '../types'
import type { ProductPage } from '../types'
import type { SalesOrder } from '../types'

// API error format
type ErrorBody = {
  error?: {
    code?: string
    message?: string
    sku?: string
    available?: number
  }
}

// Custom API error
export class ApiError extends Error {
  status: number
  code?: string
  sku?: string
  available?: number

  constructor(
    message: string,
    status: number,
    code?: string,
    sku?: string,
    available?: number
  ) {
    super(message)

    // Save error details
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.sku = sku
    this.available = available
  }
}

// API request helper
async function request<T>(
  path: string,
  init?: RequestInit
): Promise<T> {
  // Send request
  const response = await fetch(`/api${path}`, {
    ...init,

    headers: {
      'Content-Type': 'application/json',
      ...init?.headers,
    },
  })

  // Check response
  if (!response.ok) {
    // Read error data
    const body: ErrorBody = await response
      .json()
      .catch(() => ({}))

    const error = body.error

    // Return API error
    throw new ApiError(
      error?.message || `Request failed (${response.status})`,
      response.status,
      error?.code,
      error?.sku,
      error?.available
    )
  }

  // Empty response
  if (response.status === 204) {
    return undefined as T
  }

  // Return JSON data
  return response.json() as Promise<T>
}

// Get products
export async function getProducts(
  search = ''
): Promise<Product[]> {
  const products: Product[] = []

  let page = 1
  let total = 0

  // Fetch each page
  do {
    const result = await request<ProductPage>(
      `/products?search=${encodeURIComponent(search)}&page=${page}&limit=5`
    )

    // Collect products
    products.push(...result.data)
    total = result.total

    // Stop if empty
    if (result.data.length === 0) {
      break
    }

    // Next page
    page++
  } while (products.length < total)

  return products
}

// Create product
export function createProduct(data: {
  sku: string
  name: string
  price: number
}) {
  return request<Product>('/products', {
    method: 'POST',

    body: JSON.stringify(data),
  })
}

// Update product
export function updateProduct(
  id: number,
  data: {
    sku: string
    name: string
    price: number
    is_active: boolean
  }
) {
  return request<Product>(`/products/${id}`, {
    method: 'PUT',

    body: JSON.stringify(data),
  })
}

// Delete product
export function deleteProduct(id: number) {
  return request<void>(`/products/${id}`, {
    method: 'DELETE',
  })
}

// Adjust stock
export function adjustStock(
  id: number,
  data: {
    type: 'in' | 'out'
    qty: number
    note: string
  }
) {
  return request<unknown>(`/products/${id}/stock`, {
    method: 'POST',

    body: JSON.stringify(data),
  })
}

// Get stock history
export async function getMovements(
  id: number
): Promise<Movement[]> {
  // Fetch movements
  const result = await request<{
    data: Movement[]
  }>(`/products/${id}/movements`)

  return result.data
}

// Create sales order
export function createOrder(
  customer: string,
  items: OrderItemInput[]
) {
  return request<SalesOrder>('/orders', {
    method: 'POST',

    body: JSON.stringify({
      customer,
      items,
    }),
  })
}

// Get order detail
export function getOrder(id: number) {
  return request<SalesOrder>(`/orders/${id}`)
}

// Cancel sales order
export function cancelOrder(id: number) {
  return request<unknown>(`/orders/${id}/cancel`, {
    method: 'POST',
  })
}
