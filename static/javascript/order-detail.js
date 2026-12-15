const detailMessage = document.getElementById('detailMessage')
const orderDetail = document.getElementById('orderDetail')

const orderCode = document.getElementById('orderCode')
const orderStatus = document.getElementById('orderStatus')
const orderDate = document.getElementById('orderDate')
const paymentMethod = document.getElementById('paymentMethod')
const orderItems = document.getElementById('orderItems')
const orderTotal = document.getElementById('orderTotal')
const shippingAddress = document.getElementById('shippingAddress')

const params = new URLSearchParams(window.location.search)
const orderID = params.get('id')

function formatPrice(price) {
    return new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        maximumFractionDigits: 0
    }).format(price)
}

function formatDate(date) {
    return new Date(date.replace(' ', 'T')).toLocaleString('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    })
}

function showMessage(message) {
    detailMessage.textContent = message
    detailMessage.classList.remove('hidden')
    orderDetail.classList.add('hidden')
}

function renderStatus(status) {
    const styles = {
        pending: 'bg-amber-100 text-amber-700',
        processed: 'bg-green-100 text-green-700',
        cancelled: 'bg-red-100 text-red-700'
    }

    orderStatus.textContent = status.toUpperCase()
    orderStatus.className = `
        inline-block rounded-full px-4 py-2 text-xs font-medium
        ${styles[status] || 'bg-gray-100 text-gray-700'}
    `
}

function renderOrderItems(items) {
    orderItems.innerHTML = items.map(item => `
        <div class="flex justify-between gap-4 py-5">
            <div>
                <h3 class="font-medium">${escapeHTML(item.product_name)}</h3>

                <p class="mt-1 text-sm text-gray-500">
                    ${formatPrice(item.price)} × ${item.quantity}
                </p>
            </div>

            <p class="whitespace-nowrap text-sm font-medium">
                ${formatPrice(item.subtotal)}
            </p>
        </div>
    `).join('')
}

function renderShippingAddress(address) {
    let parsedAddress

    try {
        parsedAddress = typeof address === 'string'
            ? JSON.parse(address)
            : address
    } catch {
        parsedAddress = null
    }

    if (!parsedAddress || typeof parsedAddress !== 'object') {
        shippingAddress.textContent = 'Shipping address unavailable.'
        return
    }

    const fields = [
        parsedAddress.fullName,
        parsedAddress.phone,
        [
            parsedAddress.address,
            parsedAddress.district,
            parsedAddress.city,
            parsedAddress.province,
            parsedAddress.postalCode
        ].filter(Boolean).join(', ')
    ].filter(Boolean)

    shippingAddress.innerHTML = fields.length
        ? fields.map(field => `<p>${escapeHTML(field)}</p>`).join('')
        : 'Shipping address unavailable.'
}

function escapeHTML(value) {
    return String(value ?? '').replace(/[&<>"']/g, char => ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
    })[char])
}

async function loadOrderDetail() {
    if (!orderID || !/^\d+$/.test(orderID) || Number(orderID) === 0) {
        showMessage('Invalid order ID.')
        return
    }

    try {
        const response = await fetch(`/orders/${encodeURIComponent(orderID)}`, {
            credentials: 'same-origin'
        })

        const result = await response.json()

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (!response.ok) {
            showMessage(result.error || 'Failed to load order details.')
            return
        }

        orderCode.textContent = result.order_code
        orderDate.textContent = formatDate(result.created_at)

        paymentMethod.textContent = {
            credit_card: 'Credit Card',
            bank_transfer: 'Bank Transfer'
        }[result.payment_method] || result.payment_method

        orderTotal.textContent = formatPrice(result.total)

        renderStatus(result.status)
        renderOrderItems(result.items || [])
        renderShippingAddress(result.shipping_address)

        orderDetail.classList.remove('hidden')

    } catch (error) {
        console.error('Failed to load order details:', error)
        showMessage('Something went wrong. Please try again.')
    }
}

loadOrderDetail()