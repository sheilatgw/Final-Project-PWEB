const productsTable = document.getElementById('productsTable')
const errorMessage = document.getElementById('errorMessage')

const productModal = document.getElementById('productModal')
const productForm = document.getElementById('productForm')
const modalTitle = document.getElementById('modalTitle')
const formError = document.getElementById('formError')
const saveProductButton = document.getElementById('saveProductButton')

let products = []
let categories = []

async function loadCategories() {
    const categorySelect = document.getElementById('categoryID')

    try {
        const response = await fetch('/admin/categories', {
            credentials: 'same-origin'
        })

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (!response.ok) {
            throw new Error('Failed to fetch categories.')
        }

        categories = await response.json()

        categorySelect.innerHTML = `
            <option value="">Select a category</option>
            ${categories.map(category => `
                <option value="${category.id}">
                    ${escapeHTML(category.name)}
                </option>
            `).join('')}
        `

    } catch (error) {
        categorySelect.innerHTML = `
            <option value="">Failed to load categories</option>
        `
        console.error(error)
    }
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

function formatPrice(price) {
    return new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        maximumFractionDigits: 0
    }).format(price)
}

function showModal() {
    productModal.classList.remove('hidden')
    productModal.classList.add('flex')
}

function closeModal() {
    productModal.classList.add('hidden')
    productModal.classList.remove('flex')
    productForm.reset()
    document.getElementById('productID').value = ''
    document.getElementById('productActive').checked = true
    formError.classList.add('hidden')
}

function showFormError(message) {
    formError.textContent = message
    formError.classList.remove('hidden')
}

function openAddModal() {
    productForm.reset()

    document.getElementById('productID').value = ''
    document.getElementById('productActive').checked = true

    modalTitle.textContent = 'Add Product'
    saveProductButton.textContent = 'Save Product'

    formError.classList.add('hidden')

    showModal()
}

function openEditModal(product) {
    document.getElementById('productID').value = product.id
    document.getElementById('categoryID').value = product.category_id
    document.getElementById('productName').value = product.name
    document.getElementById('productBrand').value = product.brand || ''
    document.getElementById('productSlug').value = product.slug
    document.getElementById('productPrice').value = product.price
    document.getElementById('productStock').value = product.stock
    document.getElementById('productImage').value = product.image_url || ''
    document.getElementById('productDescription').value = product.description || ''
    document.getElementById('productBestseller').checked = product.is_bestseller
    document.getElementById('productActive').checked = product.is_active

    modalTitle.textContent = 'Edit Product'
    saveProductButton.textContent = 'Update Product'

    formError.classList.add('hidden')

    showModal()
}

function renderProducts() {
    document.getElementById('totalProducts').textContent = products.length

    document.getElementById('activeProducts').textContent =
        products.filter(product => product.is_active).length

    if (products.length === 0) {
        productsTable.innerHTML = `
            <tr>
                <td colspan="7" class="px-6 py-10 text-center text-gray-400">
                    No products found.
                </td>
            </tr>
        `
        return
    }

    productsTable.innerHTML = products.map(product => `
        <tr class="border-t border-[#f0efec] hover:bg-[#faf9f7]">

            <td class="px-6 py-4">
                <div class="flex items-center gap-4">
                    <img
                        src="${escapeHTML(product.image_url || 'https://placehold.co/80x80?text=No+Image')}"
                        alt="${escapeHTML(product.name)}"
                        class="h-14 w-14 rounded-lg border border-gray-100 bg-gray-50 object-cover"
                        onerror="this.src='https://placehold.co/80x80?text=No+Image'"
                    >

                    <div>
                        <p class="font-semibold">${escapeHTML(product.name)}</p>
                        <p class="mt-1 text-xs text-gray-400">
                            ${escapeHTML(product.brand || '-')}
                        </p>
                    </div>
                </div>
            </td>

            <td class="px-6 py-4 text-gray-500">
                ${escapeHTML(product.category_id)}
            </td>

            <td class="px-6 py-4 font-medium">
                ${formatPrice(product.price)}
            </td>

            <td class="px-6 py-4 text-gray-500">
                ${escapeHTML(product.stock)}
            </td>

            <td class="px-6 py-4">
                <span class="rounded-full px-3 py-1 text-xs font-semibold ${
                    product.is_active
                        ? 'bg-green-50 text-green-700'
                        : 'bg-red-50 text-red-700'
                }">
                    ${product.is_active ? 'Active' : 'Inactive'}
                </span>
            </td>

            <td class="px-6 py-4">
                <span class="text-xs font-medium ${
                    product.is_bestseller
                        ? 'text-[#a58b70]'
                        : 'text-gray-400'
                }">
                    ${product.is_bestseller ? 'Yes' : 'No'}
                </span>
            </td>

            <td class="px-6 py-4">
                <div class="flex items-center gap-3">
                    <button
                        type="button"
                        data-action="edit"
                        data-id="${product.id}"
                        class="font-medium text-blue-600 hover:text-blue-800">
                        Edit
                    </button>

                    <button
                        type="button"
                        data-action="delete"
                        data-id="${product.id}"
                        class="font-medium text-red-600 hover:text-red-800">
                        Delete
                    </button>
                </div>
            </td>

        </tr>
    `).join('')
}

async function loadProducts() {
    errorMessage.classList.add('hidden')

    productsTable.innerHTML = `
        <tr>
            <td colspan="7" class="px-6 py-10 text-center text-gray-400">
                Loading products...
            </td>
        </tr>
    `

    try {
        const response = await fetch('/admin/products', {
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
            throw new Error('Failed to fetch products.')
        }

        products = await response.json()

        if (!Array.isArray(products)) {
            throw new Error('Unexpected response from server.')
        }

        renderProducts()

    } catch (error) {
        productsTable.innerHTML = ''
        errorMessage.textContent = error.message
        errorMessage.classList.remove('hidden')
    }
}

async function saveProduct(event) {
    event.preventDefault()

    const productID = document.getElementById('productID').value

    const product = {
        category_id: Number(document.getElementById('categoryID').value),
        name: document.getElementById('productName').value.trim(),
        brand: document.getElementById('productBrand').value.trim() || null,
        slug: document.getElementById('productSlug').value.trim(),
        description: document.getElementById('productDescription').value.trim() || null,
        price: Number(document.getElementById('productPrice').value),
        image_url: document.getElementById('productImage').value.trim() || null,
        stock: Number(document.getElementById('productStock').value),
        is_bestseller: document.getElementById('productBestseller').checked,
        is_active: document.getElementById('productActive').checked
    }

    if (
        !product.category_id ||
        !product.name ||
        !product.slug ||
        !Number.isFinite(product.price) ||
        product.price < 0 ||
        !Number.isInteger(product.stock) ||
        product.stock < 0
    ) {
        showFormError('Please check the required fields and numeric values.')
        return
    }

    const isEditing = Boolean(productID)

    saveProductButton.disabled = true
    saveProductButton.textContent = 'Saving...'
    formError.classList.add('hidden')

    try {
        const response = await window.secureFetch(
            isEditing
                ? `/admin/products/${encodeURIComponent(productID)}`
                : '/admin/products',
            {
                method: isEditing ? 'PUT' : 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                credentials: 'same-origin',
                body: JSON.stringify(product)
            }
        )

        const result = await response.json()

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (!response.ok) {
            throw new Error(result.error || 'Failed to save product.')
        }

        closeModal()
        await loadProducts()

    } catch (error) {
        showFormError(error.message)
    } finally {
        saveProductButton.disabled = false
        saveProductButton.textContent = isEditing
            ? 'Update Product'
            : 'Save Product'
    }
}

async function deleteProduct(id) {
    const product = products.find(item => String(item.id) === String(id))

    if (!product) return

    const confirmed = confirm(
        `Are you sure you want to delete "${product.name}"?`
    )

    if (!confirmed) return

    try {
        const response = await window.secureFetch(`/admin/products/${encodeURIComponent(id)}`, {
            method: 'DELETE',
            credentials: 'same-origin'
        })

        const result = await response.json()

        if (response.status === 401) {
            window.location.href = '/login'
            return
        }

        if (!response.ok) {
            throw new Error(result.error || 'Failed to delete product.')
        }

        await loadProducts()

    } catch (error) {
        alert(error.message)
    }
}

document.getElementById('addProductButton')
    .addEventListener('click', openAddModal)

document.getElementById('refreshButton')
    .addEventListener('click', loadProducts)

document.getElementById('closeModalButton')
    .addEventListener('click', closeModal)

document.getElementById('cancelModalButton')
    .addEventListener('click', closeModal)

productForm.addEventListener('submit', saveProduct)

productsTable.addEventListener('click', event => {
    const button = event.target.closest('button[data-action]')

    if (!button) return

    const { action, id } = button.dataset

    if (action === 'edit') {
        const product = products.find(item => String(item.id) === id)
        if (product) openEditModal(product)
    }

    if (action === 'delete') {
        deleteProduct(id)
    }
})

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

loadCategories()
loadProducts()