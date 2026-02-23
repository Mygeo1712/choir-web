// Choir Web - Main JavaScript

// API Configuration
const API_BASE = '/api';

// Helper function to get auth token
function getToken() {
    return localStorage.getItem('token');
}

// Helper function to get user data
function getUser() {
    const userStr = localStorage.getItem('user');
    return userStr ? JSON.parse(userStr) : null;
}

// Check if user is logged in
function isLoggedIn() {
    return !!getToken();
}

// Check if user is admin
function isAdmin() {
    const user = getUser();
    return user && user.role === 'admin';
}

// API request helper
async function apiRequest(endpoint, options = {}) {
    const token = getToken();
    const headers = {
        'Content-Type': 'application/json',
        ...options.headers
    };
    
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }
    
    try {
        const response = await fetch(`${API_BASE}${endpoint}`, {
            ...options,
            headers
        });
        
        const data = await response.json();
        
        if (!response.ok) {
            throw new Error(data.error || 'Request failed');
        }
        
        return data;
    } catch (error) {
        console.error('API Error:', error);
        throw error;
    }
}

// Logout function
function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    window.location.href = '/login';
}

// Format date to Indonesian format
function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric'
    });
}

// Format datetime to Indonesian format
function formatDateTime(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    });
}

// Show notification
function showNotification(message, type = 'info') {
    const alertClass = type === 'success' ? 'alert-success' : 
                      type === 'error' ? 'alert-danger' : 
                      type === 'warning' ? 'alert-warning' : 'alert-info';
    
    const alert = document.createElement('div');
    alert.className = `alert ${alertClass} alert-dismissible fade show position-fixed top-0 end-0 m-3`;
    alert.style.zIndex = '9999';
    alert.innerHTML = `
        ${message}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;
    
    document.body.appendChild(alert);
    
    setTimeout(() => {
        alert.remove();
    }, 5000);
}

// Confirm action
function confirmAction(message) {
    return confirm(message);
}

// Loading state
function setLoading(elementId, loading) {
    const element = document.getElementById(elementId);
    if (element) {
        if (loading) {
            element.disabled = true;
            element.dataset.originalText = element.innerHTML;
            element.innerHTML = '<span class="spinner-border spinner-border-sm me-2"></span>Loading...';
        } else {
            element.disabled = false;
            element.innerHTML = element.dataset.originalText || element.innerHTML;
        }
    }
}

// Initialize components
document.addEventListener('DOMContentLoaded', function() {
    // Check auth status and update UI
    const user = getUser();
    const loginBtn = document.getElementById('loginBtn');
    
    if (user) {
        // Update UI for logged in user
        const profileName = document.getElementById('profileName');
        const profilePhoto = document.getElementById('profilePhoto');
        
        if (profileName) {
            profileName.textContent = user.full_name;
        }
        
        if (profilePhoto) {
            profilePhoto.src = user.profile_photo_url || '/static/images/default-avatar.png';
        }
    }
});

// Export for use in other scripts
window.choirWeb = {
    apiRequest,
    getToken,
    getUser,
    isLoggedIn,
    isAdmin,
    logout,
    formatDate,
    formatDateTime,
    showNotification,
    confirmAction,
    setLoading
};
