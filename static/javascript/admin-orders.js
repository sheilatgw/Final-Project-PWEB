const ordersTable = document.getElementById('ordersTable')
const errorMessage = document.getElementById('errorMessage')
const statusFilter = document.getElementById('statusFilter')

const orderModal = document.getElementById('orderModal')
const orderDetailContent = document.getElementById('orderDetailContent')
const statusSection = document.getElementById('statusSection')
const orderModalError = document.getElementById('orderModalError')

let orders = []
let selectedOrderID = null

function escapeHTML(value) {
    return String(value ?? '').replace(/[&<>"']/g, char => ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
    })[char])
}

function formatPrice(price) {
    return new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        maximumFractionDigits: 0
    }).format(price)
}

function formatDate(value) {
    if (!value) return '-'

    const date = new Date(value.replace(' ', 'T'))

    if (Number.isNaN(date.getTime())) return '-'

    return date.toLocaleString('id-ID', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    })
}

function getStatusStyle(status) {
    const styles = {
        pending: 'bg-amber-50 text-amber-700',
        processed: 'bg-green-50 text-green-700',
        cancelled: 'bg-red-50 text-red-700'
    }

    return styles[status] || 'bg-gray-100 text-gray-600'
}

function renderStatistics() {
    document.getElementById('totalOrders').textContent = orders.length

    document.getElementById('pendingOrders').textContent =
        orders.filter(order => order.status === 'pending').length

    document.getElementById('processedOrders').textContent =
        orders.filter(order => order.status === 'processed').length

    document.getElementById('cancelledOrders').textContent =
        orders.filter(order => order.status === 'cancelled').length
}

function renderOrders() {
    const selectedStatus = statusFilter.value

    const filteredOrders = selectedStatus === 'all'
        ? orders
        : orders.filter(order => order.status === selectedStatus)

    if (filteredOrders.length === 0) {
        ordersTable.innerHTML = `
            <tr>
                <td colspan="7" class="px-6 py-10 text-center text-gray-400">
                    No orders found.
                </td>
            </tr>
        `
        return
    }

    ordersTable.innerHTML = filteredOrders.map(order => `
        <tr class="border-t border-[#f0efec] hover:bg-[#faf9f7]">

            <td class="px-6 py-4">
                <p class="font-semibold">${escapeHTML(order.order_code)}</p>
                <p class="mt-1 text-xs text-gray-400">
                    ID: ${escapeHTML(order.id)}
                </p>
            </td>

            <td class="px-6 py-4">
                <p class="font-medium">${escapeHTML(order.customer_name)}</p>
                <p class="mt-1 text-xs text-gray-400">
                    ${escapeHTML(order.customer_email)}
                </p>
            </td>

            <td class="whitespace-nowrap px-6 py-4 text-gray-500">
                ${escapeHTML(formatDate(order.created_at))}
            </td>

            <td class="whitespace-nowrap px-6 py-4 font-medium">
                ${formatPrice(order.total)}
            </td>

            <td class="px-6 py-4 text-gray-500">
                ${escapeHTML(
                    order.payment_method === 'credit_card'
                        ? 'Credit Card'
                        : order.payment_method === 'bank_transfer'
                            ? 'Bank Transfer'
                            : order.payment_method
                )}
            </td>

            <td class="px-6 py-4">
                <span class="rounded-full px-3 py-1 text-xs font-semibold ${getStatusStyle(order.status)}">
                    ${escapeHTML(order.status.toUpperCase())}
                </span>
            </td>

            <td class="px-6 py-4">
                <button
                    type="button"
                    data-action="view"
                    data-id="${order.id}"
                    class="whitespace-nowrap font-medium text-blue-600 hover:text-blue-800">
                    View Details
                </button>
            </td>

        </tr>
    `).join('')
}

async function loadOrders() {
    errorMessage.classList.add('hidden')

    ordersTable.innerHTML = `
        <tr>
            <td colspan="7" class="px-6 py-10 text-center text-gray-400">
                Loading orders...
            </td>
        </tr>
    `

    try {
        const response = await fetch('/admin/orders', {
            credentials: 'same-origin'
        })

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (response.status === 403) {
            throw new Error('Admin privileges required.')
        }

        if (!response.ok) {
            throw new Error('Failed to fetch orders.')
        }

        const result = await response.json()

        if (!Array.isArray(result)) {
            throw new Error('Unexpected response from server.')
        }

        orders = result

        renderStatistics()
        renderOrders()

    } catch (error) {
        ordersTable.innerHTML = ''
        errorMessage.textContent = error.message
        errorMessage.classList.remove('hidden')
    }
}

function showOrderModal() {
    orderModal.classList.remove('hidden')
    orderModal.classList.add('flex')
}

function closeOrderModal() {
    orderModal.classList.add('hidden')
    orderModal.classList.remove('flex')

    selectedOrderID = null
    orderModalError.classList.add('hidden')
}

function renderShippingAddress(address) {
    let parsed

    try {
        parsed = typeof address === 'string'
            ? JSON.parse(address)
            : address
    } catch {
        return '<p class="text-gray-400">Address unavailable.</p>'
    }

    if (!parsed || typeof parsed !== 'object') {
        return '<p class="text-gray-400">Address unavailable.</p>'
    }

    const fields = [
        parsed.fullName,
        parsed.phone,
        parsed.address,
        parsed.district,
        parsed.city,
        parsed.province,
        parsed.postalCode
    ].filter(Boolean)

    return fields.length
        ? fields.map(field => `<p>${escapeHTML(field)}</p>`).join('')
        : '<p class="text-gray-400">Address unavailable.</p>'
}

async function viewOrderDetails(id) {
    selectedOrderID = id

    document.getElementById('modalOrderCode').textContent = 'Loading...'
    orderDetailContent.innerHTML = 'Loading order details...'
    statusSection.classList.add('hidden')
    orderModalError.classList.add('hidden')

    showOrderModal()

    try {
        const response = await fetch(`/admin/orders/${encodeURIComponent(id)}`, {
            credentials: 'same-origin'
        })

        const order = await response.json()

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (!response.ok) {
            throw new Error(order.error || 'Failed to fetch order details.')
        }

        document.getElementById('modalOrderCode').textContent = order.order_code

        orderDetailContent.innerHTML = `
            <div class="grid gap-5 sm:grid-cols-2">

                <div>
                    <p class="mb-1 text-xs text-gray-400">Customer</p>
                    <p class="font-medium">${escapeHTML(order.customer_name)}</p>
                    <p class="text-sm text-gray-500">${escapeHTML(order.customer_email)}</p>
                </div>

                <div>
                    <p class="mb-1 text-xs text-gray-400">Order Date</p>
                    <p class="font-medium">${escapeHTML(formatDate(order.created_at))}</p>
                </div>

                <div>
                    <p class="mb-1 text-xs text-gray-400">Payment Method</p>
                    <p class="font-medium">
                        ${order.payment_method === 'credit_card' ? 'Credit Card' : 'Bank Transfer'}
                    </p>
                </div>

                <div>
                    <p class="mb-1 text-xs text-gray-400">Status</p>
                    <span class="inline-block rounded-full px-3 py-1 text-xs font-semibold ${getStatusStyle(order.status)}">
                        ${escapeHTML(order.status.toUpperCase())}
                    </span>
                </div>

            </div>

            <div class="border-t border-gray-100 pt-5">
                <h3 class="mb-3 font-semibold">Order Items</h3>

                ${(order.items || []).map(item => `
                    <div class="flex justify-between gap-4 border-b border-gray-100 py-3">
                        <div>
                            <p class="font-medium">${escapeHTML(item.product_name)}</p>
                            <p class="mt-1 text-sm text-gray-500">
                                ${formatPrice(item.price)} × ${escapeHTML(item.quantity)}
                            </p>
                        </div>

                        <p class="whitespace-nowrap text-sm font-medium">
                            ${formatPrice(item.subtotal)}
                        </p>
                    </div>
                `).join('')}

                <div class="flex justify-between pt-4 font-semibold">
                    <span>Total</span>
                    <span>${formatPrice(order.total)}</span>
                </div>
            </div>

            <div class="border-t border-gray-100 pt-5">
                <h3 class="mb-3 font-semibold">Shipping Address</h3>
                <div class="space-y-1 text-sm text-gray-600">
                    ${renderShippingAddress(order.shipping_address)}
                </div>
            </div>
        `

        if (order.status === 'pending') {
            statusSection.classList.remove('hidden')
        }

    } catch (error) {
        orderDetailContent.innerHTML = ''
        orderModalError.textContent = error.message
        orderModalError.classList.remove('hidden')
    }
}

async function updateOrderStatus() {
    if (!selectedOrderID) return

    const newStatus = document.getElementById('newOrderStatus').value

    if (newStatus === 'cancelled') {
        const confirmed = confirm(
            'Are you sure you want to cancel this order? Product stock will be restored.'
        )

        if (!confirmed) return
    }

    const button = document.getElementById('updateStatusButton')
    button.disabled = true
    button.textContent = 'Updating...'

    try {
        const response = await window.secureFetch(
            `/admin/orders/${encodeURIComponent(selectedOrderID)}/status`,
            {
                method: 'PATCH',
                headers: {
                    'Content-Type': 'application/json'
                },
                credentials: 'same-origin',
                body: JSON.stringify({ status: newStatus })
            }
        )

        const result = await response.json()

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (!response.ok) {
            throw new Error(result.error || 'Failed to update order status.')
        }

        closeOrderModal()
        await loadOrders()

    } catch (error) {
        orderModalError.textContent = error.message
        orderModalError.classList.remove('hidden')
    } finally {
        button.disabled = false
        button.textContent = 'Update Status'
    }
}

ordersTable.addEventListener('click', event => {
    const button = event.target.closest('button[data-action="view"]')

    if (button) {
        viewOrderDetails(button.dataset.id)
    }
})

statusFilter.addEventListener('change', renderOrders)

document.getElementById('refreshButton')
    .addEventListener('click', loadOrders)

document.getElementById('closeOrderModal')
    .addEventListener('click', closeOrderModal)

document.getElementById('updateStatusButton')
    .addEventListener('click', updateOrderStatus)

document.getElementById('logoutButton')
    .addEventListener('click', async () => {
        try {
            const response = await window.secureFetch('/auth/logout', {
                method: 'POST',
                credentials: 'same-origin'
            })

            if (!response.ok) throw new Error('Logout failed')

            localStorage.removeItem('seph0raUser')
            window.location.href = '/'
        } catch (error) {
            alert(error.message)
        }
    })

loadOrders()