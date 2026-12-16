
const cartItems = document.getElementById('cartItems')
const cartSubtotal = document.getElementById('cartSubtotal')
const cartTotal = document.getElementById('cartTotal')
const cartMessage = document.getElementById('cartMessage')
const checkoutButton = document.getElementById('checkoutButton')

const formatRupiah = (price) => {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(price)
}

const escapeHTML = (value = '') => {
  return String(value).replace(/[&<>"']/g, (char) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#039;',
  })[char])
}

async function loadCart() {
  try {
    cartMessage.textContent = ''

    const response = await fetch('/cart', {
      credentials: 'same-origin',
    })

    if (response.status === 401) {
      window.location.href = '/login'
      return
    }

    if (!response.ok) {
      throw new Error('Failed to load cart')
    }

    const items = await response.json()
    renderCart(items)
  } catch (error) {
    cartItems.innerHTML = ''
    cartMessage.textContent = error.message
  }
}

function renderCart(items) {
  if (!items.length) {
    cartItems.innerHTML = `
      <div class="bg-white p-10 text-center">
        <p class="text-lg font-semibold">Your bag is empty</p>
        <p class="mt-2 text-sm text-[#777]">
          Looks like you haven't added anything yet.
        </p>
        <a href="/" class="mt-5 inline-block text-sm underline">
          Continue Shopping
        </a>
      </div>
    `

    cartSubtotal.textContent = formatRupiah(0)
    cartTotal.textContent = formatRupiah(0)
    checkoutButton.classList.add('pointer-events-none', 'opacity-40')
    return
  }

  checkoutButton.classList.remove('pointer-events-none', 'opacity-40')

  cartItems.innerHTML = items.map((item) => `
    <article class="flex gap-5 border-b border-[#e5e2de] bg-white p-4">
      <img
        src="${escapeHTML(item.image_url || '')}"
        alt="${escapeHTML(item.name)}"
        class="h-32 w-28 bg-[#f1efeb] object-cover"
        onerror="this.style.display='none'"
      >

      <div class="flex min-w-0 flex-1 flex-col justify-between">
        <div>
          <p class="text-xs uppercase tracking-wider text-[#888]">
            ${escapeHTML(item.brand || 'SEPH0RA')}
          </p>
          <h3 class="mt-1 font-medium">${escapeHTML(item.name)}</h3>
          <p class="mt-2 text-sm">${formatRupiah(item.price)}</p>
        </div>

        <div class="mt-4 flex items-center justify-between gap-3">
          <div class="flex items-center border border-[#ddd]">
            <button
              type="button"
              data-action="decrease"
              data-id="${item.id}"
              data-quantity="${item.quantity}"
              class="px-3 py-1"
              aria-label="Decrease quantity"
            >−</button>

            <span class="px-3 text-sm">${item.quantity}</span>

            <button
              type="button"
              data-action="increase"
              data-id="${item.id}"
              data-quantity="${item.quantity}"
              data-stock="${item.stock}"
              class="px-3 py-1"
              aria-label="Increase quantity"
            >+</button>
          </div>

          <button
            type="button"
            data-action="delete"
            data-id="${item.id}"
            class="text-xs text-[#888] underline"
          >
            Remove
          </button>
        </div>
      </div>

      <p class="whitespace-nowrap text-sm font-semibold">
        ${formatRupiah(item.subtotal)}
      </p>
    </article>
  `).join('')

  const total = items.reduce((sum, item) => sum + item.subtotal, 0)

  cartSubtotal.textContent = formatRupiah(total)
  cartTotal.textContent = formatRupiah(total)
}

cartItems.addEventListener('click', async (event) => {
  const button = event.target.closest('button[data-action]')
  if (!button) return

  const { action, id, quantity, stock } = button.dataset

  try {
    cartMessage.textContent = ''

    if (action === 'delete') {
      const response = await window.secureFetch(`/cart/items/${id}`, {
        method: 'DELETE',
        credentials: 'same-origin',
      })

      if (!response.ok) {
          const data = await response.json()
          throw new Error(data.error || 'Failed to update quantity')
      }
    }

    if (action === 'increase' || action === 'decrease') {
      const currentQuantity = Number(quantity)
      const newQuantity = action === 'increase'
        ? currentQuantity + 1
        : currentQuantity - 1

      if (newQuantity < 1) return

      if (newQuantity > Number(stock)) {
        throw new Error('Maximum available stock reached')
      }

      const response = await window.secureFetch(`/cart/items/${id}`, {
        method: 'PATCH',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'same-origin',
        body: JSON.stringify({ quantity: newQuantity }),
      })

      if (!response.ok) {
          const data = await response.json()
          throw new Error(data.error || 'Failed to update quantity')
      }
    }

    await loadCart()
  } catch (error) {
    cartMessage.textContent = error.message
  }
})

loadCart()
