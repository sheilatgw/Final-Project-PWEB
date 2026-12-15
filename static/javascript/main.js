const menuToggle = document.getElementById('menuToggle');
const mainNav = document.getElementById('mainNav');
menuToggle.addEventListener('click', () => {
  const isOpen = mainNav.classList.toggle('open');
  menuToggle.setAttribute('aria-expanded', String(isOpen));
});
mainNav.querySelectorAll('a').forEach((link) => {
  link.addEventListener('click', () => {
    mainNav.classList.remove('open');
    menuToggle.setAttribute('aria-expanded', 'false');
  });
});


document.getElementById('newsletterForm').addEventListener('submit', (event) => {
  event.preventDefault();
  const email = document.getElementById('email');
  document.getElementById('newsletterMessage').textContent = 'Thanks for joining us — the good stuff is on its way.';
  email.value = '';
});

document.getElementById('nextProducts').addEventListener('click', () => {
  productGrid.scrollBy({ left: productGrid.clientWidth * 0.65, behavior: 'smooth' });
});
document.getElementById('prevProducts').addEventListener('click', () => {
  productGrid.scrollBy({ left: -productGrid.clientWidth * 0.65, behavior: 'smooth' });
});

const productGrid = document.getElementById('productGrid')

function escapeHTML(value = '') {
  return String(value).replace(/[&<>"']/g, (char) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#039;',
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

    return `
      <article
          class="product-card group min-w-0 cursor-pointer"
          data-product-id="${product.id}"
          data-stock="${product.stock}"
          tabindex="0"
          role="link"
          aria-label="View ${name} details"
        >
        <div
          class="product-image h-[320px] bg-[#eeeae3] relative overflow-hidden max-[900px]:h-[260px] max-[650px]:h-[220px]"
        >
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
          >
            ADD TO BAG <span class="text-[16px] leading-[10px]">+</span>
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
              ${product.stock > 0 ? 'In stock' : 'Out of stock'}
            </span>
          </div>
        </div>
      </article>
    `
  }).join('')
}

async function loadProducts() {
  try {
    const response = await fetch('/products?bestseller=true')

    if (!response.ok) {
      throw new Error('Failed to load products')
    }

    const products = await response.json()
    renderProducts(products)
  } catch (error) {
    console.error(error)

    productGrid.innerHTML = `
      <p class="col-span-full py-10 text-center text-sm text-red-600">
        Failed to load products. Please try again.
      </p>
    `
  }
}

productGrid.addEventListener('click', (event) => {
  const wishlistButton = event.target.closest('.wishlist')

  if (wishlistButton) {
    event.stopPropagation()

    wishlistButton.classList.toggle('active')
    wishlistButton.textContent =
      wishlistButton.classList.contains('active') ? '♥' : '♡'

    return
  }

  const card = event.target.closest('.product-card')

    if (card && !event.target.closest('.quick-add')) {
      window.location.href = `/products/${card.dataset.productId}`
    }
})

productGrid.addEventListener('keydown', (event) => {
  if (event.target.matches('.product-card') &&
      (event.key === 'Enter' || event.key === ' ')) {
    event.preventDefault()
    window.location.href = `/products/${event.target.dataset.productId}`
  }
})

loadProducts()

const loginLink = document.getElementById('loginLink')
const accountLink = document.getElementById('accountLink')
const accountMenu = document.getElementById('accountMenu')
const accountName = document.getElementById('accountName')
const accountDropdown = document.getElementById('accountDropdown')
const logoutButton = document.getElementById('logoutButton')

function updateAccountHeader() {
  let user = null

  try {
    user = JSON.parse(localStorage.getItem('maisonUser'))
  } catch {
    localStorage.removeItem('maisonUser')
  }

  if (user) {
    accountLink.hidden = true
    accountMenu.hidden = false
    accountName.textContent = user.name
  } else {
    accountLink.hidden = false
    accountMenu.hidden = true
  }
}

accountName.addEventListener('click', () => {
  accountDropdown.hidden = !accountDropdown.hidden
})

logoutButton.addEventListener('click', async () => {
  try {
    const response = await fetch('/auth/logout', {
      method: 'POST',
      credentials: 'same-origin',
    })

    const data = await response.json()

    if (!response.ok) {
      throw new Error(data.error || 'Logout failed')
    }

    localStorage.removeItem('maisonUser')
    window.location.href = '/'
  } catch (error) {
    console.error('Logout error:', error)
    alert(error.message)
  }
})

updateAccountHeader()