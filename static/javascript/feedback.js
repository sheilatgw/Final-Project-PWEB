(() => {
  const byId = id => document.getElementById(id)
  function element(tag, text, classes = '') {
    const node = document.createElement(tag)
    node.textContent = text
    node.className = classes
    return node
  }

  async function api(path, method = 'GET', data) {
    const options = { method }
    if (data) {
      options.headers = { 'Content-Type': 'application/json' }
      options.body = JSON.stringify(data)
    }
    const res = await window.secureFetch(path, options)
    if (res.status === 401 && path === '/auth/me') return null
    if (res.status === 401) {
      location.assign('/login')
      throw new Error('Please sign in again.')
    }
    const result = await res.json().catch(() => null)
    if (!res.ok || !result) throw new Error(result?.error || 'Could not load data. Please try again.')
    return result
  }

  async function showWishlist() {
    const info = byId('wishlistInfo')
    const grid = byId('wishlist')
    const count = () => {
      const n = grid.childElementCount
      info.textContent = n ? n + (n === 1 ? ' item' : ' items') : 'Your wishlist is empty. Save a product from its detail page.'
    }
    try {
      const items = await api('/api/wishlist')
      grid.replaceChildren()
      for (const item of items) {
        const card = element('article', '', 'min-w-0 break-words')
        const link = element('a', '', 'block')
        link.href = '/products/' + Number(item.id)
        const image = element('div', 'SEPH0RA', 'aspect-[4/5] grid place-items-center bg-stone-100 text-stone-400')
        if (item.image_url) {
          try {
            const url = new URL(item.image_url, location.origin)
            if (url.protocol === 'https:' || url.origin === location.origin) {
              const img = element('img', '', 'w-full h-full object-cover')
              img.alt = item.name
              img.loading = 'lazy'
              img.onerror = () => { image.textContent = 'SEPH0RA' }
              img.src = url.href
              image.replaceChildren(img)
            }
          } catch { /* Keep the placeholder for malformed URLs. */ }
        }
        link.append(image, element('p', item.brand || 'SEPH0RA', 'mt-4 uppercase text-xs tracking-widest'),
          element('h2', item.name, 'font-semibold my-1'),
          element('p', new Intl.NumberFormat('id-ID', {style:'currency', currency:'IDR', maximumFractionDigits:0}).format(item.price)))
        if (!item.stock) link.append(element('p', 'Out of stock', 'text-xs mt-2'))
        const remove = element('button', 'Remove', 'mt-3 text-sm underline')
        remove.addEventListener('click', async () => {
          remove.disabled = true
          try {
            await api('/api/wishlist/' + Number(item.id), 'DELETE')
            card.remove()
            count()
          } catch (err) {
            remove.disabled = false
            info.textContent = err.message
          }
        })
        card.append(link, remove)
        grid.append(card)
      }
      count()
    } catch (err) { info.textContent = err.message }
  }

  if (byId('wishlist')) return void showWishlist()
  const id = Number(location.pathname.split('/').pop())
  if (!Number.isSafeInteger(id) || id < 1) return
  const path = '/api/products/' + id + '/reviews'
  const save = byId('saveProduct')
  const form = byId('reviewForm')
  const post = byId('submitReview')
  const remove = byId('deleteReview')
  const info = byId('reviewInfo')
  let user
  let rating = 0
  let saved = false

  function drawSave() {
    save.textContent = saved ? '♥ SAVED · REMOVE FROM WISHLIST' : '♡ SAVE TO WISHLIST'
    save.setAttribute('aria-pressed', String(saved))
    save.disabled = false
  }
  save.addEventListener('click', async () => {
    if (!user) return location.assign('/login')
    save.disabled = true
    try {
      saved = (await api('/api/wishlist/' + id, saved ? 'DELETE' : 'PUT')).saved
      byId('saveInfo').textContent = saved ? 'Saved to your wishlist.' : 'Removed from your wishlist.'
    } catch (err) { byId('saveInfo').textContent = err.message }
    finally { drawSave() }
  })

  function selectStars(value) {
    rating = value
    Array.from(byId('stars').children).forEach((button, i) => {
      button.textContent = i < rating ? '★' : '☆'
      button.setAttribute('aria-pressed', String(i + 1 === rating))
    })
  }
  for (let i = 1; i <= 5; i++) {
    const button = element('button', '☆')
    button.type = 'button'
    button.setAttribute('aria-label', i + ' out of 5')
    button.addEventListener('click', () => selectStars(i))
    byId('stars').append(button)
  }

  async function reviews() {
    const data = await api(path)
    byId('summary').textContent = data.count
      ? '★ ' + data.average.toFixed(1) + ' / 5 · ' + data.count + (data.count === 1 ? ' review' : ' reviews')
      : 'No reviews yet. Be the first to share your experience.'
    const list = byId('reviewList')
    list.replaceChildren()
    for (const review of data.reviews) {
      const row = element('article', '', 'py-5 break-words')
      row.append(element('h3', review.name, 'font-semibold'),
        element('p', '★'.repeat(review.rating) + '☆'.repeat(5 - review.rating) + ' · ' + review.date, 'text-sm my-2'),
        element('p', review.comment, 'whitespace-pre-wrap'))
      list.append(row)
    }
    const mine = data.reviews.find(r => r.user_id === user?.id)
    selectStars(mine?.rating || 0)
    byId('comment').value = mine?.comment || ''
    remove.hidden = !mine
    post.textContent = mine ? 'Update review' : 'Post review'
    form.hidden = user?.role !== 'customer'
    byId('signInReview').hidden = !!user
  }

  async function change(method) {
    const comment = byId('comment').value.trim()
    if (method === 'PUT' && (!rating || !comment)) {
      info.textContent = 'Choose a rating and write your review.'
      return
    }
    post.disabled = remove.disabled = true
    try {
      await api(path, method, method === 'PUT' ? {rating, comment} : undefined)
      info.textContent = method === 'PUT' ? 'Review saved.' : 'Review deleted.'
      await reviews()
    } catch (err) { info.textContent = err.message }
    finally { post.disabled = remove.disabled = false }
  }
  form.addEventListener('submit', event => {
    event.preventDefault()
    change('PUT')
  })
  remove.addEventListener('click', () => {
    if (confirm('Delete your review?')) change('DELETE')
  })

  async function start() {
    byId('feedback').hidden = false
    user = await api('/auth/me')
    save.hidden = !!user && user.role !== 'customer'
    if (user?.role === 'customer') {
      api('/api/wishlist').then(items => {
        saved = items.some(item => item.id === id)
        drawSave()
      }).catch(err => { byId('saveInfo').textContent = err.message })
    } else if (!user) drawSave()
    await reviews()
  }
  start().catch(err => { info.textContent = err.message })
})()
