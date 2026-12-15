
const ordersList = document.getElementById('ordersList')
const ordersMessage = document.getElementById('ordersMessage')

function formatPrice(price) {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(price)
}

function formatDate(dateString) {
  return new Date(dateString.replace(' ', 'T')).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: 'long',
    year: 'numeric',
  })
}

function escapeHTML(value = '') {
  return String(value).replace(/[&<>"']/g, (char) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#039;',
  })[char])
}

function renderOrders(orders) {
  if (!orders.length) {
    ordersMessage.textContent = 'You have no orders yet.'
    ordersList.innerHTML = ''
    return
  }

  ordersMessage.textContent = `${orders.length} order(s) found.`

  ordersList.innerHTML = orders.map((order) => {
    const status = escapeHTML(order.status)
    const statusClass = {
      pending: 'bg-amber-50 text-amber-700',
      processed: 'bg-green-50 text-green-700',
      cancelled: 'bg-red-50 text-red-700',
    }[order.status] || 'bg-gray-100 text-gray-600'

    return `
      <article class="border border-[#e5e2dc] bg-white p-6 md:p-8">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div>
            <p class="text-xs tracking-[2px] text-[#89837b]">ORDER NUMBER</p>
            <h2 class="mt-2 text-sm font-semibold tracking-wide">
              ${escapeHTML(order.order_code)}
            </h2>
            <p class="mt-2 text-xs text-[#89837b]">
              ${formatDate(order.created_at)}
            </p>
          </div>

          <span class="rounded-full px-4 py-2 text-xs font-medium uppercase tracking-wide ${statusClass}">
            ${status}
          </span>
        </div>

        <div class="my-6 border-t border-[#e5e2dc]"></div>

        <div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
          <div>
            <p class="text-xs text-[#89837b]">PAYMENT METHOD</p>
            <p class="mt-2 text-sm font-medium">
              ${order.payment_method === 'credit_card' ? 'Credit Card' : 'Bank Transfer'}
            </p>
          </div>

          <div>
            <p class="text-xs text-[#89837b]">TOTAL</p>
            <p class="mt-2 text-sm font-semibold">
              ${formatPrice(order.total)}
            </p>
          </div>
        </div>

        <div class="mt-6 flex justify-end">
          <a
            href="/order-detail?id=${encodeURIComponent(order.id)}"
            class="text-xs font-semibold tracking-[2px] underline underline-offset-4 hover:text-[#89837b]"
          >
            VIEW DETAILS 
          </a>
        </div>
      </article>
    `
  }).join('')
}

async function loadOrders() {
  try {
    const response = await fetch('/orders', {
      credentials: 'same-origin',
    })

    if (response.status === 401) {
      window.location.href = '/login'
      return
    }

    if (!response.ok) {
      throw new Error('Failed to load orders.')
    }

    const orders = await response.json()
    renderOrders(orders)

  } catch (error) {
    console.error(error)
    ordersMessage.textContent = error.message
  }
}

loadOrders()
