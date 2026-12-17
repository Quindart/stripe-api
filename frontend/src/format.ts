// Stripe tính tiền theo đơn vị nhỏ nhất; các tiền tệ này không có số lẻ (VND: amount = số đồng).
const ZERO_DECIMAL = new Set(['bif', 'clp', 'djf', 'gnf', 'jpy', 'kmf', 'krw', 'mga', 'pyg', 'rwf', 'ugx', 'vnd', 'vuv', 'xaf', 'xof', 'xpf'])

export function money(amount: number, currency = 'vnd'): string {
  const c = currency.toLowerCase()
  const value = ZERO_DECIMAL.has(c) ? amount : amount / 100
  return new Intl.NumberFormat('vi-VN', { style: 'currency', currency: c.toUpperCase() }).format(value)
}

export const dateTime = (iso: string) => new Date(iso).toLocaleString('vi-VN')
export const date = (iso: string) => new Date(iso).toLocaleDateString('vi-VN')

export const INTERVAL_LABEL: Record<string, string> = { day: 'ngày', week: 'tuần', month: 'tháng', year: 'năm' }

// Ô nhập tiền VND: giữ chữ số, tối đa 8 chữ số.
export const parseVnd = (s: string) => Number(s.replace(/\D/g, '').slice(0, 8)) || 0
export const showVnd = (n: number) => (n ? n.toLocaleString('vi-VN') : '')
