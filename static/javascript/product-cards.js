(() => {
  const grid = document.getElementById('productGrid')
  if (!grid) return

  const link = document.getElementById('wishlistLink')
  const pending = new Set()
  let saved = new Set()
  let loading
  let timer

  function message(text) {
    const note = document.getElementById('wishlistNotice') || document.createElement('div')
    note.id = 'wishlistNotice'
    note.setAttribute('role', 'status')
    note.className = 'fixed bottom-5 left-1/2 -translate-x-1/2 z-50 bg-black text-white text-sm px-5 py-3 rounded'
    if (!note.isConnected) document.body.append(note)
    note.textContent = text
    clearTimeout(timer)
    timer = setTimeout(() => note.remove(), 2500)
  }

  function render() {
    for (const button of grid.querySelectorAll('.wishlist')) {
      const id = button.closest('.product-card').dataset.productId
      const active = saved.has(id)
      button.textContent = active ? '♥' : '♡'
      button.classList.toggle('active', active)
      button.style.color = active ? '#a75c5c' : ''
      button.setAttribute('aria-pressed', String(active))
      button.setAttribute('aria-label', active ? 'Remove from wishlist' : 'Add to wishlist')
      button.disabled = pending.has(id)
    }
  }

  async function load() {
    const response = await window.secureFetch('/api/wishlist')
    if (response.status === 401 || response.status === 403) {
      saved.clear()
      link.href = response.status === 401 ? '/login' : '/wishlist-page'
      link.hidden = response.status === 403
      render()
      return response.status
    }
    if (!response.ok) throw new Error()
    const items = await response.json()
    saved = new Set(items.map(item => String(item.id)))
    link.href = '/wishlist-page'
    link.hidden = false
    render()
    return 200
  }

  function refresh() {
    loading = load().catch(() => 0)
  }

  async function toggle(id) {
    if (pending.has(id)) return
    pending.add(id)
    render()
    try {
      if (!(await loading)) refresh()
      const status = await loading
      if (status === 401) return location.assign('/login')
      if (status === 403) return message('Sign in as a customer to save products.')
      if (!status) throw new Error()
      const method = saved.has(id) ? 'DELETE' : 'PUT'
      const response = await window.secureFetch('/api/wishlist/' + id, {method})
      if (response.status === 401) return location.assign('/login')
      if (!response.ok) throw new Error()
      const result = await response.json()
      if (result.saved !== (method === 'PUT')) throw new Error()
      if (result.saved) saved.add(id)
      else saved.delete(id)
      message(result.saved ? 'Saved to My wishlist' : 'Removed from My wishlist')
    } catch {
      message('Could not update wishlist. Please try again.')
    } finally {
      pending.delete(id)
      render()
    }
  }

  // Handle hearts before the category page's visual-only click listener.
  grid.addEventListener('click', event => {
    const card = event.target.closest('.product-card')
    const id = card?.dataset.productId
    if (!/^[1-9]\d*$/.test(id)) return
    if (event.target.closest('.wishlist')) {
      event.preventDefault()
      event.stopImmediatePropagation()
      toggle(id)
    } else if (location.pathname === '/' && !event.target.closest('button, a')) {
      location.assign('/products/' + id)
    }
  }, true)

  if (location.pathname === '/') {
    grid.addEventListener('keydown', event => {
      if (!['Enter', ' '].includes(event.key) || !event.target.matches('.product-card')) return
      event.preventDefault()
      event.target.click()
    })
  }

  // The bestseller carousel replaces the cards when changing pages.
  new MutationObserver(render).observe(grid, {childList: true})
  window.addEventListener('pageshow', event => {
    if (event.persisted) refresh()
  })
  render()
  refresh()
})()
