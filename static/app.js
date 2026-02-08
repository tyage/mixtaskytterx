const API_BASE = '/api';

// Utility: Escape HTML
function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Utility: Format Date
function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleString('ja-JP', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    });
}

// Auth: Check if logged in
function isLoggedIn() {
    const token = localStorage.getItem('token');
    return !!token;
}

// Auth: Register/Login
async function authUser(endpoint, username, password) {
    const response = await fetch(`${API_BASE}/${endpoint}`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({ username, password })
    });

    if (!response.ok) {
        const error = await response.text();
        throw new Error(error || 'Authentication failed');
    }

    const data = await response.json();
    localStorage.setItem('token', data.token);
    localStorage.setItem('username', data.username);
    return data;
}

// Auth: Logout
function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('username');
    window.location.href = '/login.html';
}

// API: Fetch Memos (with pagination)
async function fetchMemos(page = 1) {
    const token = localStorage.getItem('token');
    if (!token) throw new Error('Unauthorized');

    const response = await fetch(`${API_BASE}/memos?page=${page}`, {
        headers: {
            'Authorization': `Bearer ${token}`
        }
    });

    if (!response.ok) throw new Error('Failed to fetch memos');
    return await response.json();
}

// API: Create Memo
async function createMemo(content, isPublic) {
    const token = localStorage.getItem('token');
    if (!token) throw new Error('Unauthorized');

    const response = await fetch(`${API_BASE}/memos/create`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify({ content, isPublic })
    });

    if (!response.ok) throw new Error('Failed to create memo');
    return await response.json();
}

// API: Fetch User Memos
async function fetchUserMemos(username) {
    const token = localStorage.getItem('token');
    const headers = token ? { 'Authorization': `Bearer ${token}` } : {};

    const response = await fetch(`${API_BASE}/user/${encodeURIComponent(username)}`, {
        headers: headers
    });

    if (!response.ok) throw new Error('Failed to fetch user memos');
    return await response.json();
}
