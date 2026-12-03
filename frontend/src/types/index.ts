
// Product database fields
export type Product = {
  id: number
  sku: string
  name: string
  price: number
  stock: number
  is_active: boolean
  created_at: string
  last_movement_at: string | null
}

// Product list response
export type ProductPage = {
  data: Product[]
  page: number
  limit: number
  total: number
}

// Stock movement data
export type Movement = {
  id: number
  product_id: number
  type: 'in' | 'out'
  qty: number
  note: string
  created_at: string
}

// Product input for sales orders
export type OrderItemInput = {
  sku: string
  qty: number
}

// Saved sales order item
export type OrderItem = {
  sku: string
  qty: number
  unit_price: number
}

// Sales order details
export type SalesOrder = {
  id: number
  customer: string
  status: 'CREATED' | 'CANCELLED'
  total: number
  created_at: string
  cancelled_at: string | null
  items: OrderItem[]
}