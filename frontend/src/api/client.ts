import createClient from 'openapi-fetch'
import type { components, paths } from './schema'

// Kiểu dữ liệu sinh từ ../spec.yml (npm run gen:api). Đổi API thì sửa spec.yml trước.
export const api = createClient<paths>({ baseUrl: '' })

type S = components['schemas']
export type Order = S['Order']
export type Customer = S['Customer']
export type Product = S['Product']
export type PaymentDetail = S['PaymentDetail']
export type Subscription = S['Subscription']
export type Coupon = S['Coupon']
export type Balance = S['Balance']
export type CheckoutRequest = S['CheckoutRequest']

export function errorText(error: unknown): string {
  if (error && typeof error === 'object' && 'error' in error && typeof error.error === 'string') return error.error
  return 'Không gọi được backend (đã chạy backend chưa?)'
}
