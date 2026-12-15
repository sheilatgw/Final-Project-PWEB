const paymentForm = document.getElementById('paymentForm')
const creditCardFields = document.getElementById('creditCardFields')
const bankTransferFields = document.getElementById('bankTransferFields')

const paymentItems = document.getElementById('paymentItems')
const paymentSubtotal = document.getElementById('paymentSubtotal')
const paymentTotal = document.getElementById('paymentTotal')
const paymentMessage = document.getElementById('paymentMessage')
const placeOrderButton = document.getElementById('placeOrderButton')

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

// Switch payment method
paymentForm.querySelectorAll('input[name="paymentMethod"]').forEach((radio) => {
  radio.addEventListener('change', () => {
    const isCreditCard = radio.value === 'credit_card' && radio.checked

    if (isCreditCard) {
      creditCardFields.hidden = false
      bankTransferFields.hidden = true
    } else if (radio.value === 'bank_transfer' && radio.checked) {
      creditCardFields.hidden = true
      bankTransferFields.hidden = false
    }
  })
})

function renderPaymentItems(items) {
  if (!items.length) {
    paymentItems.innerHTML = `
      <p class="text-sm text-[#89837b]">Your bag is empty.</p>
    `

    placeOrderButton.disabled = true
    return
  }

  const subtotal = items.reduce(
    (total, item) => total + item.subtotal,
    0
  )

  paymentItems.innerHTML = items.map((item) => `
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

  paymentSubtotal.textContent = formatPrice(subtotal)
  paymentTotal.textContent = formatPrice(subtotal)
}

async function loadPaymentSummary() {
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
    renderPaymentItems(cartItems)

    if (!cartItems.length) {
      paymentMessage.textContent = 'Your bag is empty.'
    }
  } catch (error) {
    console.error(error)
    paymentItems.textContent = 'Failed to load order summary.'
  }
}

  paymentForm.addEventListener('submit', async (event) => {
  event.preventDefault()
  paymentMessage.textContent = ''

  if (!cartItems.length) {
    paymentMessage.textContent = 'Your bag is empty.'
    return
  }

  const selectedPayment = paymentForm.querySelector(
    'input[name="paymentMethod"]:checked'
  )

  if (!selectedPayment) {
    paymentMessage.textContent = 'Please select a payment method.'
    return
  }

  const paymentMethod = selectedPayment.value

  if (paymentMethod === 'credit_card') {
    const cardName = document.getElementById('cardName').value.trim()
    const cardNumber = document.getElementById('cardNumber').value.replace(/\s/g, '')
    const cardExpiry = document.getElementById('cardExpiry').value.trim()
    const cardCvv = document.getElementById('cardCvv').value.trim()

    if (
      !cardName ||
      !/^\d{13,19}$/.test(cardNumber) ||
      !/^(0[1-9]|1[0-2])\/\d{2}$/.test(cardExpiry) ||
      !/^\d{3,4}$/.test(cardCvv)
    ) {
      paymentMessage.textContent = 'Please enter valid demo card details.'
      return
    }
  }

  const shippingAddress = sessionStorage.getItem('checkoutAddress')

  if (!shippingAddress) {
    paymentMessage.textContent =
      'Shipping address not found. Please return to checkout.'
    return
  }

  placeOrderButton.disabled = true
  placeOrderButton.textContent = 'PROCESSING...'

  try {
    const response = await fetch('/orders', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      credentials: 'same-origin',
      body: JSON.stringify({
        payment_method: paymentMethod,
        shipping_address: JSON.parse(shippingAddress),
      }),
    })

    const result = await response.json()

    if (response.status === 401) {
      window.location.href = '/login'
      return
    }

    if (!response.ok) {
      throw new Error(result.error || 'Failed to place order.')
    }

    sessionStorage.removeItem('checkoutAddress')

    window.location.href =
    `/order-success?code=${encodeURIComponent(result.order_code)}`
  } catch (error) {
    console.error(error)
    paymentMessage.textContent = error.message || 'Something went wrong.'
    placeOrderButton.disabled = false
    placeOrderButton.textContent = 'PLACE ORDER'
  }
})

loadPaymentSummary()