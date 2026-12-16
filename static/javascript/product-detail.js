
const productImage = document.getElementById('productImage')
const productBrand = document.getElementById('productBrand')
const productName = document.getElementById('productName')
const productPrice = document.getElementById('productPrice')
const productDescription = document.getElementById('productDescription')
const productStock = document.getElementById('productStock')
const productContent = document.getElementById('productContent')
const loading = document.getElementById('loading')
const errorMessage = document.getElementById('errorMessage')
const addToBagButton = document.getElementById('addToBagButton')
const actionMessage = document.getElementById('actionMessage')
const bagCount = document.getElementById('bagCount')

const productID = window.location.pathname.split('/').pop()

let currentProduct = null

function showActionToast(message) {
    if (!actionMessage) return

    actionMessage.textContent = message
    actionMessage.classList.remove('opacity-0', 'invisible')
    actionMessage.classList.add('opacity-100', 'visible')

    clearTimeout(actionMessage.timeout)

    actionMessage.timeout = setTimeout(() => {
        actionMessage.classList.remove('opacity-100', 'visible')
        actionMessage.classList.add('opacity-0', 'invisible')
    }, 2500)
}

function formatPrice(price) {
    return new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        maximumFractionDigits: 0
    }).format(price)
}

async function loadBagCount() {
    try {
        const response = await fetch('/cart', {
            credentials: 'same-origin'
        })

        if (!response.ok) return

        const items = await response.json()

        bagCount.textContent = items.reduce(
            (total, item) => total + item.quantity,
            0
        )
    } catch (error) {
        console.error(error)
    }
}

async function loadProduct() {
    try {
        const response = await fetch(`/api/products/${encodeURIComponent(productID)}`)

        if (!response.ok) {
            throw new Error('Product not found')
        }

        const product = await response.json()
        currentProduct = product

        productBrand.textContent = product.brand || 'SEPH0RA'
        productName.textContent = product.name
        productPrice.textContent = formatPrice(product.price)
        productDescription.textContent =
            product.description || 'No description available.'

        productStock.textContent = product.stock > 0
            ? `${product.stock} available`
            : 'Out of stock'

        productImage.src = product.image_url || ''
        productImage.alt = product.name

        if (!product.image_url) {
            productImage.classList.add('hidden')
        }

        if (product.stock <= 0) {
            addToBagButton.disabled = true
            addToBagButton.textContent = 'OUT OF STOCK'
        }

        loading.classList.add('hidden')
        productContent.classList.remove('hidden')
        productContent.classList.add('grid')

    } catch (error) {
        console.error(error)
        loading.classList.add('hidden')
        errorMessage.classList.remove('hidden')
    }
}

addToBagButton.addEventListener('click', async () => {
    if (!currentProduct || currentProduct.stock <= 0) return

    addToBagButton.disabled = true
    addToBagButton.textContent = 'ADDING...'
    showActionToast('')

    try {
        const response = await window.secureFetch('/cart/items', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            credentials: 'same-origin',
            body: JSON.stringify({
                product_id: currentProduct.id
            })
        })

        const data = await response.json()

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (!response.ok) {
            throw new Error(data.error || 'Failed to add product')
        }

        showActionToast('Product successfully added to your bag.')
        await loadBagCount()

    } catch (error) {
        showActionToast(error.message)
    } finally {
        addToBagButton.disabled = currentProduct.stock <= 0
        addToBagButton.textContent = 'ADD TO BAG'
    }
})

document.getElementById('bagButton').addEventListener('click', () => {
    window.location.href = '/cart-page'
})

loadProduct()
loadBagCount()
