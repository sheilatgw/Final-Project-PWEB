const usersTable = document.getElementById('usersTable')
    const errorMessage = document.getElementById('errorMessage')

    function escapeHTML(value) {
      return String(value ?? '').replace(/[&<>"']/g, char => ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
      })[char])
    }

    function formatDate(value) {
      if (!value) return '-'

      const date = new Date(value)
      if (Number.isNaN(date.getTime())) return '-'

      return date.toLocaleDateString('id-ID', {
        day: '2-digit',
        month: 'short',
        year: 'numeric'
      })
    }

    async function loadUsers() {
      errorMessage.classList.add('hidden')

      usersTable.innerHTML = `
        <tr>
          <td colspan="5" class="px-6 py-10 text-center text-gray-400">
            Loading users...
          </td>
        </tr>
      `

      try {
        const response = await fetch('/users', {
          method: 'GET',
          credentials: 'include'
        })

        if (response.status === 401) {
          window.location.href = '/login'
          return
        }

        if (response.status === 403) {
          throw new Error('Access denied. Admin privileges required.')
        }

        if (!response.ok) {
          throw new Error('Failed to fetch users.')
        }

        const users = await response.json()

        if (!Array.isArray(users)) {
          throw new Error('Unexpected response from server.')
        }

        const admins = users.filter(user => user.role === 'admin').length
        const customers = users.filter(user => user.role === 'customer').length

        document.getElementById('totalUsers').textContent = users.length
        document.getElementById('totalAdmins').textContent = admins
        document.getElementById('totalCustomers').textContent = customers

        if (users.length === 0) {
          usersTable.innerHTML = `
            <tr>
              <td colspan="5" class="px-6 py-10 text-center text-gray-400">
                No users found.
              </td>
            </tr>
          `
          return
        }

        usersTable.innerHTML = users.map(user => `
          <tr class="border-t border-[#f0efec] hover:bg-[#faf9f7]">
            <td class="px-6 py-4 text-gray-400">${escapeHTML(user.id)}</td>
            <td class="px-6 py-4 font-medium">${escapeHTML(user.name)}</td>
            <td class="px-6 py-4 text-gray-500">${escapeHTML(user.email)}</td>
            <td class="px-6 py-4">
              <span class="rounded-full px-3 py-1 text-xs font-semibold ${
                user.role === 'admin'
                  ? 'bg-[#eee8df] text-[#806747]'
                  : 'bg-gray-100 text-gray-600'
              }">
                ${escapeHTML(user.role)}
              </span>
            </td>
            <td class="px-6 py-4 text-gray-500">${escapeHTML(formatDate(user.created_at))}</td>
          </tr>
        `).join('')

      } catch (error) {
        usersTable.innerHTML = ''
        errorMessage.textContent = error.message
        errorMessage.classList.remove('hidden')
      }
    }

    document.getElementById('refreshButton').addEventListener('click', loadUsers)

    document.getElementById('logoutButton').addEventListener('click', async () => {
      try {
        const response = await window.secureFetch('/auth/logout', {
          method: 'POST',
          credentials: 'include'
        })

        if (!response.ok) throw new Error('Logout failed')

        localStorage.removeItem('seph0raUser')
        window.location.href = '/'
      } catch (error) {
        alert(error.message)
      }
    })

    loadUsers()