window.loadCSRFToken = async function () {
    const response = await fetch('/csrf-token', {
        credentials: 'same-origin',
    })

    if (!response.ok) {
        throw new Error('Failed to get CSRF token')
    }

    const data = await response.json()
    return data.csrf_token
}

window.secureFetch = async function (url, options = {}) {
    const method = (options.method || 'GET').toUpperCase()
    const headers = new Headers(options.headers || {})

    if (!['GET', 'HEAD', 'OPTIONS'].includes(method)) {
        const token = await window.loadCSRFToken()
        headers.set('X-CSRF-Token', token)
    }

    return fetch(url, {
        ...options,
        method,
        headers,
        credentials: 'same-origin',
    })
}