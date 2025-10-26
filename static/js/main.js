// Global variables
let currentUser = null;
let authToken = null;

// DOM Elements
document.addEventListener('DOMContentLoaded', function() {
    // Initialize any JavaScript functionality here
    console.log('E-commerce Store initialized');

    // Check if user is logged in
    checkAuthStatus();

    // Add event listeners for forms
    const loginForm = document.getElementById('login-form');
    if (loginForm) {
        loginForm.addEventListener('submit', handleLogin);
    }

    const registerForm = document.getElementById('register-form');
    if (registerForm) {
        registerForm.addEventListener('submit', handleRegister);
    }

    // Add to cart functionality
    const addToCartButtons = document.querySelectorAll('.add-to-cart');

    addToCartButtons.forEach(button => {
        button.addEventListener('click', function() {
            const productId = this.getAttribute('data-product-id');
            addToCart(productId);
        });
    });

    // Search functionality
    const searchForm = document.querySelector('#search-form');
    if (searchForm) {
        searchForm.addEventListener('submit', function(e) {
            e.preventDefault();
            const searchTerm = document.querySelector('#search-input').value;
            // Search logic here
            console.log('Searching for:', searchTerm);
        });
    }

    // Logout functionality
    const logoutLink = document.querySelector('#logout-link');
    if (logoutLink) {
        logoutLink.addEventListener('click', function(e) {
            e.preventDefault();
            logout();
        });
    }

    // Update cart icon if user is logged in
    if (authToken) {
        updateCartIcon();
    }
});

// Check authentication status
function checkAuthStatus() {
    // Get token from localStorage
    authToken = localStorage.getItem('token');

    if (authToken) {
        // Check if token is expired
        try {
            const tokenData = parseJWT(authToken);
            if (tokenData.exp * 1000 < Date.now()) {
                // Token is expired, clear it
                localStorage.removeItem('token');
                localStorage.removeItem('user');
                authToken = null;
                currentUser = null;
                updateUIForLoggedOutUser();
                return;
            }
        } catch (e) {
            // Invalid token format, clear it
            localStorage.removeItem('token');
            localStorage.removeItem('user');
            authToken = null;
            currentUser = null;
            updateUIForLoggedOutUser();
            return;
        }

        // Get user info from localStorage
        const userInfo = localStorage.getItem('user');
        if (userInfo) {
            currentUser = JSON.parse(userInfo);
            updateUIForLoggedInUser(currentUser);
        } else {
            // If user info is not in localStorage, fetch it from API
            fetchUserProfile();
        }
    } else {
        // User is not logged in
        updateUIForLoggedOutUser();
    }
}

// Parse JWT token
function parseJWT(token) {
    const base64Url = token.split('.')[1];
    const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/');
    const jsonPayload = decodeURIComponent(atob(base64).split('').map(function(c) {
        return '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2);
    }).join(''));

    return JSON.parse(jsonPayload);
}

// Fetch user profile from API
function fetchUserProfile() {
    if (!authToken) return;

    apiRequest('/api/profile')
    .then(data => {
        currentUser = data;
        localStorage.setItem('user', JSON.stringify(data));
        updateUIForLoggedInUser(data);
    })
    .catch(error => {
        console.error('Error fetching user profile:', error);
        // If token is invalid, clear it
        localStorage.removeItem('token');
        localStorage.removeItem('user');
        authToken = null;
        currentUser = null;
        updateUIForLoggedOutUser();
    });
}

// Handle login
function handleLogin(e) {
    e.preventDefault();

    const email = document.getElementById('email').value;
    const password = document.getElementById('password').value;

    fetch('/api/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/x-www-form-urlencoded',
        },
        body: `email=${encodeURIComponent(email)}&password=${encodeURIComponent(password)}`
    })
    .then(response => {
        if (!response.ok) {
            throw new Error('Login failed');
        }
        return response.json();
    })
    .then(data => {
        // Save token and user info to localStorage
        authToken = data.token;
        currentUser = data.user;

        localStorage.setItem('token', authToken);
        localStorage.setItem('user', JSON.stringify(currentUser));

        // Update UI
        updateUIForLoggedInUser(currentUser);

        // Redirect to home page
        window.location.href = '/';
    })
    .catch(error => {
        console.error('Login error:', error);
        showNotification('فشل تسجيل الدخول. يرجى التحقق من بريدك الإلكتروني وكلمة المرور', true);
    });
}

// Handle registration
function handleRegister(e) {
    e.preventDefault();

    const username = document.getElementById('username').value;
    const email = document.getElementById('email').value;
    const password = document.getElementById('password').value;
    const confirmPassword = document.getElementById('confirm-password').value;

    // Check if passwords match
    if (password !== confirmPassword) {
        showNotification('كلمات المرور غير متطابقة', true);
        return;
    }

    fetch('/api/register', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/x-www-form-urlencoded',
        },
        body: `username=${encodeURIComponent(username)}&email=${encodeURIComponent(email)}&password=${encodeURIComponent(password)}`
    })
    .then(response => {
        if (!response.ok) {
            throw new Error('Registration failed');
        }
        return response.json();
    })
    .then(data => {
        // Save token and user info to localStorage
        authToken = data.token;
        currentUser = data.user;

        localStorage.setItem('token', authToken);
        localStorage.setItem('user', JSON.stringify(currentUser));

        // Update UI
        updateUIForLoggedInUser(currentUser);

        // Redirect to home page
        window.location.href = '/';
    })
    .catch(error => {
        console.error('Registration error:', error);
        showNotification('فشل إنشاء الحساب. يرجى المحاولة مرة أخرى', true);
    });
}

// Add to cart
function addToCart(productId, quantity = 1) {
    if (!authToken) {
        showNotification('يجب تسجيل الدخول لإضافة منتجات إلى سلة التسوق', true);
        return;
    }

    apiRequest('/api/cart', {
        method: 'POST',
        body: JSON.stringify({
            product_id: productId,
            quantity: quantity
        })
    })
    .then(data => {
        showNotification(data.message);
        // Update cart icon
        updateCartIcon();
    })
    .catch(error => {
        console.error('Error adding to cart:', error);
        showNotification('حدث خطأ أثناء إضافة المنتج إلى سلة التسوق', true);
    });
}

// API helper functions
function apiRequest(url, options = {}) {
    // Set default headers
    const defaultHeaders = {
        'Content-Type': 'application/json',
    };

    // Add authorization header if token exists
    if (authToken) {
        defaultHeaders['Authorization'] = 'Bearer ' + authToken;
    }

    // Merge headers
    options.headers = {
        ...defaultHeaders,
        ...options.headers,
    };

    return fetch(url, options)
        .then(response => {
            // Check for unauthorized response (token expired or invalid)
            if (response.status === 401) {
                // Clear token and user info
                localStorage.removeItem('token');
                localStorage.removeItem('user');
                authToken = null;
                currentUser = null;

                // Update UI
                updateUIForLoggedOutUser();

                // Show notification
                showNotification('انتهت صلاحية الجلسة، يرجى تسجيل الدخول مرة أخرى', true);

                // Redirect to login page after a short delay
                setTimeout(() => {
                    window.location.href = '/login';
                }, 2000);

                throw new Error('Session expired');
            }

            if (!response.ok) {
                throw new Error(`API request failed: ${response.status}`);
            }
            return response.json();
        });
}

// Update cart icon
function updateCartIcon() {
    if (!authToken) return;

    apiRequest('/api/cart')
    .then(cartItems => {
        const cartIcon = document.getElementById('cart-icon');
        if (cartIcon) {
            const itemCount = cartItems.reduce((total, item) => total + item.quantity, 0);
            cartIcon.setAttribute('data-count', itemCount);
        }
    })
    .catch(error => {
        console.error('Error fetching cart items:', error);
    });
}

// Update UI for logged in user
function updateUIForLoggedInUser(user) {
    const authLinks = document.querySelector('.auth-links');
    if (authLinks) {
        authLinks.innerHTML = `
            <li><a href="/profile">مرحباً، ${user.username}</a></li>
            <li><a href="#" id="logout-link">تسجيل الخروج</a></li>
        `;
    }

    // Re-attach logout event listener
    const logoutLink = document.querySelector('#logout-link');
    if (logoutLink) {
        logoutLink.addEventListener('click', function(e) {
            e.preventDefault();
            logout();
        });
    }
}

// Update UI for logged out user
function updateUIForLoggedOutUser() {
    const authLinks = document.querySelector('.auth-links');
    if (authLinks) {
        authLinks.innerHTML = `
            <li><a href="/login">تسجيل الدخول</a></li>
            <li><a href="/register">إنشاء حساب</a></li>
        `;
    }
}

// Logout function
function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('user');

    showNotification('تم تسجيل الخروج بنجاح');

    // Redirect to home page after 1 second
    setTimeout(() => {
        window.location.href = '/';
    }, 1000);
}

// Notification function
function showNotification(message, isError = false) {
    // Create notification element if it doesn't exist
    let notification = document.getElementById('notification');
    if (!notification) {
        notification = document.createElement('div');
        notification.id = 'notification';
        notification.className = 'notification';
        document.body.appendChild(notification);
    }

    notification.textContent = message;

    if (isError) {
        notification.classList.add('error');
    } else {
        notification.classList.remove('error');
    }

    // Show notification
    notification.classList.add('show');

    // Hide and remove notification
    setTimeout(() => {
        notification.classList.remove('show');
    }, 3000);
}

// Add notification styles
const notificationStyles = document.createElement('style');
notificationStyles.textContent = `
    .notification {
        position: fixed;
        bottom: 20px;
        right: 20px;
        background-color: #2ecc71;
        color: white;
        padding: 15px 25px;
        border-radius: 5px;
        box-shadow: 0 2px 10px rgba(0,0,0,0.2);
        transform: translateY(100px);
        opacity: 0;
        transition: all 0.3s ease;
        z-index: 1000;
    }

    .notification.show {
        transform: translateY(0);
        opacity: 1;
    }
`;
document.head.appendChild(notificationStyles);
