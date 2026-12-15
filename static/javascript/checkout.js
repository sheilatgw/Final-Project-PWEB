const checkoutForm = document.getElementById('checkoutForm')
const checkoutItems = document.getElementById('checkoutItems')
const checkoutSubtotal = document.getElementById('checkoutSubtotal')
const checkoutTotal = document.getElementById('checkoutTotal')
const checkoutMessage = document.getElementById('checkoutMessage')
const continueButton = document.getElementById('continueButton')

let cartItems = []

function formatPrice(price) {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(price)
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

function renderCheckout(items) {
  if (!items.length) {
    checkoutItems.innerHTML = `
      <p class="text-sm text-[#89837b]">
        Your bag is empty.
      </p>
    `

    continueButton.disabled = true
    checkoutSubtotal.textContent = formatPrice(0)
    checkoutTotal.textContent = formatPrice(0)
    return
  }

  const subtotal = items.reduce(
    (total, item) => total + item.subtotal,
    0
  )

  checkoutItems.innerHTML = items.map((item) => `
    <div class="flex gap-4">
      <img
        src="${escapeHTML(item.image_url || '')}"
        alt="${escapeHTML(item.name)}"
        class="h-20 w-16 bg-[#eeeae3] object-cover"
      >

      <div class="min-w-0 flex-1">
        <p class="text-xs text-[#89837b]">
          ${escapeHTML(item.brand || '')}
        </p>

        <h3 class="mt-1 text-sm font-medium">
          ${escapeHTML(item.name)}
        </h3>

        <p class="mt-2 text-xs text-[#89837b]">
          Qty: ${item.quantity}
        </p>
      </div>

      <p class="text-sm font-medium">
        ${formatPrice(item.subtotal)}
      </p>
    </div>
  `).join('')

  checkoutSubtotal.textContent = formatPrice(subtotal)
  checkoutTotal.textContent = formatPrice(subtotal)
}

async function loadCheckout() {
  try {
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

    cartItems = await response.json()
    renderCheckout(cartItems)

    if (!cartItems.length) {
      checkoutMessage.textContent = 'Your bag is empty.'
    }
  } catch (error) {
    console.error(error)
    checkoutItems.textContent = 'Failed to load your order summary.'
  }
}

checkoutForm.addEventListener('submit', (event) => {
  event.preventDefault()

  if (!cartItems.length) {
    checkoutMessage.textContent = 'Your bag is empty.'
    return
  }

  const formData = new FormData(checkoutForm)

  const shippingAddress = {
    full_name: formData.get('fullName').trim(),
    phone: formData.get('phone').trim(),
    province: formData.get('province').trim(),
    city: formData.get('city').trim(),
    district: formData.get('district').trim(),
    postal_code: formData.get('postalCode').trim(),
    address: formData.get('address').trim(),
  }

  sessionStorage.setItem(
    'checkoutAddress',
    JSON.stringify(shippingAddress)
  )

  window.location.href = '/payment-page'
})

loadCheckout()