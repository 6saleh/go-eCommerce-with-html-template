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
            performSearch(searchTerm);
        });
        
        // Real-time search as user types
        const searchInput = document.querySelector('#search-input');
        if (searchInput) {
            let searchTimeout;
            searchInput.addEventListener('input', function() {
                clearTimeout(searchTimeout);
                const searchTerm = this.value;
                
                if (searchTerm.length >= 3) {
                    searchTimeout = setTimeout(() => {
                        performSearch(searchTerm);
                    }, 500);
                } else if (searchTerm.length === 0) {
                    // If search is cleared, reload all products
                    if (window.location.pathname === '/products') {
                        loadProducts();
                    }
                }
            });
        }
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
    const submitButton = e.target.querySelector('button[type="submit"]');
    
    // Show loading state
    if (submitButton) {
        submitButton.classList.add('loading');
        submitButton.disabled = true;
        const originalText = submitButton.textContent;
        submitButton.innerHTML = 'جاري تسجيل الدخول <span class="loading-spinner"></span>';
    }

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
        showNotification('فشل تسجيل الدخول. يرجى التحقق من بريدك الإلكتروني وكلمة المرور', 'error');
        
        // Reset button state
        if (submitButton) {
            submitButton.classList.remove('loading');
            submitButton.disabled = false;
            submitButton.textContent = originalText;
        }
    });
}

// Handle registration
function handleRegister(e) {
    e.preventDefault();

    const username = document.getElementById('username').value;
    const email = document.getElementById('email').value;
    const password = document.getElementById('password').value;
    const confirmPassword = document.getElementById('confirm-password').value;
    const submitButton = e.target.querySelector('button[type="submit"]');
    
    // Check if passwords match
    if (password !== confirmPassword) {
        showNotification('كلمات المرور غير متطابقة', 'error');
        return;
    }
    
    // Show loading state
    if (submitButton) {
        submitButton.classList.add('loading');
        submitButton.disabled = true;
        const originalText = submitButton.textContent;
        submitButton.innerHTML = 'جاري إنشاء الحساب <span class="loading-spinner"></span>';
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
        showNotification('فشل إنشاء الحساب. يرجى المحاولة مرة أخرى', 'error');
        
        // Reset button state
        if (submitButton) {
            submitButton.classList.remove('loading');
            submitButton.disabled = false;
            submitButton.textContent = originalText;
        }
    });
}

// Add to cart
function addToCart(productId, quantity = 1) {
    if (!authToken) {
        showNotification('يجب تسجيل الدخول لإضافة منتجات إلى سلة التسوق', 'warning');
        return;
    }

    // Get the button that triggered this function
    const button = event ? event.target : document.querySelector('.add-to-cart[data-product-id="'+productId+'"]');
    
    // Show loading state
    if (button) {
        button.classList.add('loading');
        button.disabled = true;
        const originalText = button.textContent;
        button.textContent = '...';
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
        
        // Reset button state
        if (button) {
            button.classList.remove('loading');
            button.disabled = false;
            button.textContent = originalText;
        }
    })
    .catch(error => {
        console.error('Error adding to cart:', error);
        showNotification('حدث خطأ أثناء إضافة المنتج إلى سلة التسوق', 'error');
        
        // Reset button state
        if (button) {
            button.classList.remove('loading');
            button.disabled = false;
            button.textContent = originalText;
        }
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
                showNotification('انتهت صلاحية الجلسة، يرجى تسجيل الدخول مرة أخرى', 'warning');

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
    const userLinks = document.querySelector('.user-links');
    
    if (authLinks) {
        authLinks.style.display = 'none';
    }
    
    if (userLinks) {
        userLinks.style.display = 'flex';
        userLinks.innerHTML = `
            <li><a href="/profile">مرحباً، ${user.username}</a></li>
            <li><a href="/orders">طلباتي</a></li>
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
    const userLinks = document.querySelector('.user-links');
    
    if (authLinks) {
        authLinks.style.display = 'flex';
    }
    
    if (userLinks) {
        userLinks.style.display = 'none';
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
function showNotification(message, type = 'success') {
    // Remove any existing notifications
    const existingNotifications = document.querySelectorAll('.notification');
    existingNotifications.forEach(notification => {
        document.body.removeChild(notification);
    });

    // Create new notification
    const notification = document.createElement('div');
    notification.className = 'notification';
    
    // Add type class
    if (type) {
        notification.classList.add(type);
    }
    
    // Add icon based on type
    let icon = '✓';
    if (type === 'error') {
        icon = '✗';
    } else if (type === 'warning') {
        icon = '!';
    } else if (type === 'info') {
        icon = 'i';
    }
    
    // Create notification content
    notification.innerHTML = `
        <span class="notification-icon">${icon}</span>
        <span class="notification-message">${message}</span>
        <span class="notification-close">&times;</span>
    `;

    document.body.appendChild(notification);

    // Add close button event listener
    const closeBtn = notification.querySelector('.notification-close');
    if (closeBtn) {
        closeBtn.addEventListener('click', function() {
            hideNotification(notification);
        });
    }

    // Show notification
    setTimeout(() => {
        notification.classList.add('show');
    }, 10);

    // Auto-hide notification after 5 seconds
    const autoHideTimeout = setTimeout(() => {
        hideNotification(notification);
    }, 5000);

    // Store timeout ID to clear if manually closed
    notification.dataset.timeoutId = autoHideTimeout;
}

// Hide notification
function hideNotification(notification) {
    // Clear auto-hide timeout if exists
    if (notification.dataset.timeoutId) {
        clearTimeout(parseInt(notification.dataset.timeoutId));
    }
    
    // Hide notification
    notification.classList.remove('show');
    
    // Remove from DOM after animation
    setTimeout(() => {
        if (notification.parentNode) {
            document.body.removeChild(notification);
        }
    }, 300);
}

// Search functionality
function performSearch(searchTerm) {
    if (!searchTerm || searchTerm.trim() === '') {
        if (window.location.pathname === '/products') {
            loadProducts();
        }
        return;
    }
    
    // Show loading indicator
    showSearchLoading();
    
    fetch(`/api/products/search?q=${encodeURIComponent(searchTerm)}`)
        .then(response => {
            if (!response.ok) {
                throw new Error('Search failed');
            }
            return response.json();
        })
        .then(products => {
            hideSearchLoading();
            displaySearchResults(products, searchTerm);
        })
        .catch(error => {
            hideSearchLoading();
            console.error('Search error:', error);
            showNotification('حدث خطأ أثناء البحث', 'error');
        });
}

function showSearchLoading() {
    // If we're on the products page, show loading in the products container
    if (window.location.pathname === '/products') {
        const container = document.getElementById('products-container');
        if (container) {
            container.innerHTML = '<div class="loading">جاري البحث... <span class="loading-spinner"></span></div>';
        }
    }
    
    // Show loading in search input
    const searchInput = document.querySelector('#search-input');
    if (searchInput) {
        searchInput.classList.add('loading');
    }
}

function hideSearchLoading() {
    // Remove loading class from search input
    const searchInput = document.querySelector('#search-input');
    if (searchInput) {
        searchInput.classList.remove('loading');
    }
}

function displaySearchResults(products, searchTerm) {
    // If we're on the products page, update the products container
    if (window.location.pathname === '/products') {
        const container = document.getElementById('products-container');
        if (container) {
            if (products.length === 0) {
                container.innerHTML = `<div class="no-products">لا توجد نتائج لبحثك عن "${searchTerm}"</div>`;
                return;
            }
            
            container.innerHTML = '';
            
            products.forEach(product => {
                const productCard = createProductCard(product);
                container.appendChild(productCard);
            });
        }
    } else {
        // If we're not on the products page, redirect to products page with search query
        window.location.href = `/products?search=${encodeURIComponent(searchTerm)}`;
    }
}

function createProductCard(product) {
    const card = document.createElement('div');
    card.className = 'product-card';
    
    const imageUrl = product.image_url || 'https://picsum.photos/seed/' + product.id + '/400/300.jpg';
    
    card.innerHTML = `
        <img src="${imageUrl}" alt="${product.name}" class="product-image">
        <div class="product-info">
            <h3 class="product-title">${product.name}</h3>
            <div class="product-price">${product.price} ريال</div>
            <p class="product-description">${product.description}</p>
            <a href="/products/${product.id}" class="btn btn-primary">عرض التفاصيل</a>
            <button class="btn btn-add-cart add-to-cart" data-product-id="${product.id}">أضف للسلة</button>
        </div>
    `;
    
    // Add event listener for the add to cart button
    const addToCartBtn = card.querySelector('.add-to-cart');
    if (addToCartBtn) {
        addToCartBtn.addEventListener('click', function() {
            const productId = this.getAttribute('data-product-id');
            addToCart(productId);
        });
    }
    
    return card;
}

// Load products function (for when search is cleared)
function loadProducts() {
    const container = document.getElementById('products-container');
    if (container) {
        container.innerHTML = '<div class="loading">جاري تحميل المنتجات... <span class="loading-spinner"></span></div>';
    }
    
    fetch('/api/products')
        .then(response => {
            if (!response.ok) {
                throw new Error('Failed to load products');
            }
            return response.json();
        })
        .then(products => {
            if (container) {
                container.innerHTML = '';
                
                if (products.length === 0) {
                    container.innerHTML = '<div class="no-products">لا توجد منتجات متاحة</div>';
                    return;
                }
                
                products.forEach(product => {
                    const productCard = createProductCard(product);
                    container.appendChild(productCard);
                });
            }
        })
        .catch(error => {
            console.error('Error loading products:', error);
            if (container) {
                container.innerHTML = '<div class="no-products">حدث خطأ أثناء تحميل المنتجات</div>';
            }
        });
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
