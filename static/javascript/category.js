
const productGrid = document.getElementById('productGrid')
const categoryTitle = document.getElementById('categoryTitle')
const breadcrumbCategory = document.getElementById('breadcrumbCategory')
const productCount = document.getElementById('productCount')

const categorySlug = window.location.pathname
  .split('/')
  .filter(Boolean)
  .pop()

function escapeHTML(value) {
  return String(value ?? '').replace(/[&<>"']/g, (char) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  })[char])
}

function formatPrice(price) {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(price)
}

function renderProducts(products) {
  productCount.textContent = products.length

  if (!products.length) {
    productGrid.innerHTML = `
      <p class="col-span-full py-10 text-center text-sm text-[#89837b]">
        No products available.
      </p>
    `
    return
  }

  productGrid.innerHTML = products.map((product) => {
    const image = product.image_url
      ? escapeHTML(product.image_url)
      : ''

    const brand = escapeHTML(product.brand || 'SEPH0RA')
    const name = escapeHTML(product.name)
    const stock = Number(product.stock)

    return `
      <article
        class="product-card group min-w-0 cursor-pointer"
        data-product-id="${product.id}"
        data-stock="${stock}"
        tabindex="0"
        role="link"
        aria-label="View ${name} details"
      >
        <div class="product-image h-[320px] bg-[#eeeae3] relative overflow-hidden max-[900px]:h-[260px] max-[650px]:h-[220px]">

          ${
            product.is_bestseller
              ? `<span class="product-tag absolute top-[13px] left-[13px] z-[2] bg-[#171614] text-white text-[8px] tracking-[1px] px-[9px] py-[7px] max-[650px]:text-[7px] max-[650px]:top-[9px] max-[650px]:left-[8px] max-[650px]:p-[6px]">BESTSELLER</span>`
              : ''
          }

          <button
            type="button"
            class="wishlist absolute right-[13px] top-[11px] z-[2] border-0 bg-white rounded-full w-[30px] h-[30px] text-[19px] cursor-pointer max-[650px]:right-[8px] max-[650px]:top-[8px] max-[650px]:w-[27px] max-[650px]:h-[27px] [&.active]:text-[#a75c5c]"
            aria-label="Add to wishlist"
          >♡</button>

          ${
            image
              ? `<img
                  class="w-full h-full object-cover mix-blend-multiply transition-transform duration-[500ms] group-hover:scale-[1.04] motion-reduce:transition-none"
                  src="${image}"
                  alt="${name}"
                >`
              : `<div class="w-full h-full grid place-items-center text-sm text-[#89837b]">No image</div>`
          }

          <button
            type="button"
            class="quick-add absolute bottom-0 left-0 w-full border-0 bg-[rgba(255,255,255,.95)] px-[17px] py-[15px] flex justify-between text-[9px] font-bold tracking-[1.1px] cursor-pointer translate-y-full transition-transform duration-[250ms] group-hover:translate-y-0 focus:translate-y-0 motion-reduce:transition-none max-[650px]:translate-y-0 max-[650px]:px-[11px] max-[650px]:py-[11px] max-[650px]:text-[8px]"
            data-product="${name}"
            data-product-id="${product.id}"
            ${stock <= 0 ? 'disabled' : ''}
          >
            ${stock <= 0 ? 'OUT OF STOCK' : 'ADD TO BAG'}
            <span class="text-[16px] leading-[10px]">+</span>
          </button>
        </div>

        <div class="product-info py-[17px] px-[2px] max-[650px]:pt-[12px]">
          <p class="product-brand text-[8px] tracking-[1.4px] text-[#8b8177] m-0 mb-[7px]">
            ${brand}
          </p>

          <h3 class="font-serif font-medium text-[17px] m-0 mb-[12px] max-[650px]:text-[15px]">
            ${name}
          </h3>

          <div class="product-bottom flex justify-between items-center text-[11px] font-semibold max-[900px]:block max-[900px]:leading-[2] max-[650px]:text-[10px]">
            <span>${formatPrice(product.price)}</span>
            <span class="text-[9px] text-[#89837b]">
              ${stock > 0 ? 'In stock' : 'Out of stock'}
            </span>
          </div>
        </div>
      </article>
    `
  }).join('')
}

productGrid.addEventListener('click', (event) => {
  const button = event.target.closest('.wishlist')

  if (!button) return

  event.stopPropagation()
  button.classList.toggle('active')
  button.textContent = button.classList.contains('active') ? '♥' : '♡'
})

productGrid.addEventListener('click', (event) => {
  if (event.target.closest('button')) return

  const card = event.target.closest('.product-card')

  if (!card) return

  window.location.href = `/products/${card.dataset.productId}`
})

productGrid.addEventListener('keydown', (event) => {
  if (
    event.target.classList.contains('product-card') &&
    (event.key === 'Enter' || event.key === ' ')
  ) {
    event.preventDefault()
    window.location.href = `/products/${event.target.dataset.productId}`
  }
})

async function loadCategoryProducts() {
  try {
    const categoriesResponse = await fetch('/categories')

    if (!categoriesResponse.ok) {
      throw new Error('Failed to load categories')
    }

    const categories = await categoriesResponse.json()

    const category = categories.find(item =>
      item.name.toLowerCase().replace(/\s+/g, '-') === categorySlug.toLowerCase()
    )

    if (!category) {
      categoryTitle.textContent = 'Category not found'
      breadcrumbCategory.textContent = 'Not found'
      productCount.textContent = '0'

      productGrid.innerHTML = `
        <p class="col-span-full text-center py-20 text-sm text-[#85817b]">
          The category you are looking for does not exist.
        </p>
      `
      return
    }

    categoryTitle.textContent = category.name
    breadcrumbCategory.textContent = category.name
    document.title = `${category.name} | Seph0ra Beauty`

    const productsResponse = await fetch(
      `/products?category_id=${category.id}`
    )

    if (!productsResponse.ok) {
      throw new Error('Failed to load products')
    }

    const products = await productsResponse.json()

    renderProducts(products)

  } catch (error) {
    console.error(error)

    productGrid.innerHTML = `
      <p class="col-span-full text-center py-20 text-sm text-red-500">
        Failed to load products. Please try again.
      </p>
    `
  }
}

loadCategoryProducts()
