const bagCount = document.getElementById('bagCount');
const toast = document.getElementById('toast');
let bagItems = 0;
let toastTimer;

function showToast(message) {
  toast.textContent = message;
  toast.classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => toast.classList.remove('show'), 2200);
}

document.querySelectorAll('.quick-add').forEach((button) => {
  button.addEventListener('click', () => {
    bagItems += 1;
    bagCount.textContent = bagItems;
    showToast(`${button.dataset.product} added to your bag`);
  });
});

document.querySelectorAll('.wishlist').forEach((button) => {
  button.addEventListener('click', () => {
    button.classList.toggle('active');
    button.textContent = button.classList.contains('active') ? '♥' : '♡';
  });
});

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

document.getElementById('bagButton').addEventListener('click', () => {
  showToast(bagItems ? `You have ${bagItems} item(s) in your bag` : 'Your bag is waiting for something lovely');
});

document.getElementById('newsletterForm').addEventListener('submit', (event) => {
  event.preventDefault();
  const email = document.getElementById('email');
  document.getElementById('newsletterMessage').textContent = 'Thanks for joining us — the good stuff is on its way.';
  email.value = '';
});

const productGrid = document.getElementById('productGrid');
document.getElementById('nextProducts').addEventListener('click', () => {
  productGrid.scrollBy({ left: productGrid.clientWidth * 0.65, behavior: 'smooth' });
});
document.getElementById('prevProducts').addEventListener('click', () => {
  productGrid.scrollBy({ left: -productGrid.clientWidth * 0.65, behavior: 'smooth' });
});


const loginLink = document.getElementById('loginLink')
const accountLink = document.getElementById('accountLink')
const accountName = document.getElementById('accountName')

function updateAccountHeader() {
  let user = null

  try {
    user = JSON.parse(localStorage.getItem('maisonUser'))
  } catch {
    localStorage.removeItem('maisonUser')
  }

  if (user) {
    accountLink.hidden = true
    accountName.hidden = false
    accountName.textContent = user.name
  } else {
    accountLink.hidden = false
    accountName.hidden = true
  }
}

updateAccountHeader()