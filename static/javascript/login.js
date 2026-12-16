const form = document.getElementById('loginForm');
    const message = document.getElementById('message');

    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      message.textContent = 'Logging in...';

      try {
        const response = await window.secureFetch('/auth/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          credentials: 'include',
          body: JSON.stringify({
            email: document.getElementById('email').value,
            password: document.getElementById('password').value
          })
        });

        const data = await response.json();
        console.log('Login response:', data)
console.log('User data:', data.user)
       
        console.log('Set-Cookie:', response.headers.get('set-cookie'));

        if (!response.ok) {
          throw new Error(data.error || 'Login failed');
        }

        localStorage.setItem('maisonUser', JSON.stringify({
          name: data.user.name || data.user.Name,
          role: data.user.role || data.user.Role
        }));

        window.location.href = '/';
      } catch (error) {
        message.textContent = error.message;
      }
    });