import { useEffect, useState } from 'react'
import { api, type Order } from '../api/client'
import { money } from '../format'

// Trang Stripe quay về. Trạng thái do webhook cập nhật nên hỏi lại vài lần cho tới khi hết "pending".
export function Result({ orderId, canceled }: { orderId: string; canceled: boolean }) {
  const [order, setOrder] = useState<Order | null>(null)
  const [notFound, setNotFound] = useState(false)
  const [gaveUp, setGaveUp] = useState(false)

  useEffect(() => {
    let tries = 0
    let timer: number | undefined
    let stopped = false
    async function poll() {
      const { data, response } = await api.GET('/api/orders/{id}', { params: { path: { id: orderId } } })
      if (stopped) return
      if (response.status === 404) return setNotFound(true)
      if (data) setOrder(data)
      const pending = !data || data.status === 'pending'
      if (pending && !canceled && ++tries < 15) timer = window.setTimeout(poll, 2000)
      else if (pending && !canceled) setGaveUp(true)
    }
    void poll()
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [orderId, canceled])

  let title = 'Đang xác nhận thanh toán…'
  let tone = 'pending'
  if (notFound) [title, tone] = ['Không tìm thấy đơn hàng', 'expired']
  else if (order?.status === 'paid' || order?.status === 'refunded')
    [title, tone] = [order.mode === 'subscription' ? 'Đăng ký gói thành công' : 'Thanh toán thành công', 'paid']
  else if (order?.status === 'expired') [title, tone] = ['Phiên thanh toán đã hết hạn', 'expired']
  else if (canceled) [title, tone] = ['Bạn đã huỷ thanh toán', 'expired']
  else if (gaveUp) title = 'Chưa nhận được webhook. Kiểm tra cửa sổ stripe listen.'

  const paid = order?.amount_paid ?? order?.amount
  return (
    <section className={`card result ${tone}`}>
      <h2>{title}</h2>
      {order && paid !== undefined && (
        <p>
          {money(paid, order.currency)}
          {order.amount_paid !== null && order.amount_paid < order.amount && <> (giá gốc {money(order.amount, order.currency)})</>} ·{' '}
          {order.description || 'Thanh toán test'}
        </p>
      )}
      <a className="chip" href="/#orders">Đóng</a>
    </section>
  )
}
