
import { ApiError } from '../services/api'

// Format Rupiah
export function money(value: number) {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value)
}

// Format movement time
export function timeAgo(value: string | null) {
  // No history
  if (!value) {
    return 'Never'
  }

  // Calculate minutes
  const minutes = Math.max(
    0,
    Math.floor(
      (Date.now() - new Date(value).getTime()) / 60000
    )
  )

  // Less than a minute
  if (minutes < 1) {
    return 'Just now'
  }

  // Minutes ago
  if (minutes < 60) {
    return `${minutes}m ago`
  }

  // Hours ago
  if (minutes < 1440) {
    return `${Math.floor(minutes / 60)}h ago`
  }

  // Days ago
  return `${Math.floor(minutes / 1440)}d ago`
}

// Format API errors
export function errorMessage(error: unknown) {
  if (error instanceof ApiError) {
    // Insufficient stock
    if (error.code === 'INSUFFICIENT_STOCK') {
      const sku = error.sku
        ? ` for ${error.sku}`
        : ''

      return `Not enough stock${sku}. Available: ${error.available ?? 0}`
    }

    // Product has history
    if (error.code === 'PRODUCT_HAS_HISTORY') {
      return 'Product cannot be deleted because it has stock or order history.'
    }

    // Order already cancelled
    if (error.code === 'ALREADY_CANCELLED') {
      return 'This order was already cancelled.'
    }

    // Other API errors
    return error.message
  }

  // General errors
  if (error instanceof Error) {
    return error.message
  }

  return 'Something went wrong'
}
