(() => {
const bagCount = document.getElementById('bagCount')
const bagButton = document.getElementById('bagButton')
const toast = document.getElementById('toast')

let toastTimer

function showCartToast(message) {
  if (!toast) return

  toast.textContent = message
  toast.classList.add('show')

  clearTimeout(toastTimer)

  toastTimer = setTimeout(() => {
    toast.classList.remove('show')
  }, 2200)
}

async function loadBagCount() {
  try {
    const response = await fetch('/cart', {
      credentials: 'same-origin',
    })

    if (!response.ok) {
      if (response.status === 401 && bagCount) {
        bagCount.textContent = '0'
      }
      return
    }

    const items = await response.json()

    const totalItems = items.reduce(
      (total, item) => total + item.quantity,
      0
    )

    if (bagCount) {
      bagCount.textContent = totalItems
    }
  } catch (error) {
    console.error('Failed to load bag:', error)
  }
}

async function addToBag(productId, productName) {
  try {
    const response = await window.secureFetch('/cart/items', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      credentials: 'same-origin',
      body: JSON.stringify({
        product_id: Number(productId),
      }),
    })

    const data = await response.json()

    if (response.status === 401) {
      showCartToast('Please login to add products to your bag')
      return
    }

    if (!response.ok) {
      throw new Error(data.error || 'Failed to add product')
    }

    await loadBagCount()
    showCartToast(`${productName} added to your bag`)
  } catch (error) {
    console.error('Add to bag error:', error)
    showCartToast(error.message)
  }
}

if (bagButton) {
  bagButton.addEventListener('click', () => {
    window.location.href = '/cart-page'
  })
}

const productGrid = document.getElementById('productGrid')

if (productGrid) {
  productGrid.addEventListener('click', async (event) => {
    const button = event.target.closest('.quick-add')

    if (!button) return

    event.stopPropagation()

    const productId = button.dataset.productId
    const productName = button.dataset.product

    const card = button.closest('.product-card')

    if (!productId || Number(card.dataset.stock) <= 0) {
      showCartToast('Product is out of stock')
      return
    }

    button.disabled = true

    try {
      await addToBag(productId, productName)
    } finally {
      button.disabled = false
    }
  })
}

loadBagCount()
})()
