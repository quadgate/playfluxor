// Dashboard JavaScript for URL Shortener

const API_BASE = '';

// DOM Elements
const form = document.getElementById('shortenForm');
const urlInput = document.getElementById('url');
const customCodeInput = document.getElementById('customCode');
const submitBtn = document.getElementById('submitBtn');
const resultDiv = document.getElementById('result');
const errorDiv = document.getElementById('error');
const shortUrlInput = document.getElementById('shortUrl');
const copyBtn = document.getElementById('copyBtn');
const testBtn = document.getElementById('testBtn');
const newBtn = document.getElementById('newBtn');
const recentUrlsDiv = document.getElementById('recentUrls');

// Store recent URLs
let recentUrls = JSON.parse(localStorage.getItem('recentUrls') || '[]');

// Hot-reload tracking (development mode)
let lastModTimes = {};
let reloadCheckInterval = null;

// Initialize
document.addEventListener('DOMContentLoaded', () => {
    loadRecentUrls();
    startHotReload();
});

// Form submission
form.addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const url = urlInput.value.trim();
    const customCode = customCodeInput.value.trim();
    
    if (!url) {
        showError('Please enter a URL');
        return;
    }
    
    // Hide previous results
    hideResult();
    hideError();
    
    // Show loading state
    setLoading(true);
    
    try {
        const requestBody = { url: url };
        if (customCode) {
            requestBody.custom_code = customCode;
        }
        
        const response = await fetch(`${API_BASE}/api/shorten`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(requestBody)
        });
        
        const data = await response.json();
        
        if (!response.ok) {
            throw new Error(data.error || 'Failed to shorten URL');
        }
        
        // Show success
        showResult(data.short_url, data.original_url);
        
        // Add to recent URLs
        addToRecent(data.short_url, data.original_url);
        
        // Reset form
        form.reset();
        
    } catch (error) {
        showError(error.message || 'An error occurred');
    } finally {
        setLoading(false);
    }
});

// Copy to clipboard
copyBtn.addEventListener('click', () => {
    shortUrlInput.select();
    document.execCommand('copy');
    
    // Visual feedback
    const originalText = copyBtn.textContent;
    copyBtn.textContent = '✓ Copied!';
    copyBtn.style.background = '#10b981';
    
    setTimeout(() => {
        copyBtn.textContent = originalText;
        copyBtn.style.background = '#667eea';
    }, 2000);
});

// Test link
testBtn.addEventListener('click', () => {
    const shortUrl = shortUrlInput.value;
    if (shortUrl) {
        window.open(shortUrl, '_blank');
    }
});

// Create new
newBtn.addEventListener('click', () => {
    hideResult();
    form.reset();
    urlInput.focus();
});

// Show result
function showResult(shortUrl, originalUrl) {
    shortUrlInput.value = shortUrl;
    resultDiv.style.display = 'block';
    errorDiv.style.display = 'none';
}

// Hide result
function hideResult() {
    resultDiv.style.display = 'none';
}

// Show error
function showError(message) {
    document.getElementById('errorMessage').textContent = message;
    errorDiv.style.display = 'block';
    resultDiv.style.display = 'none';
}

// Hide error
function hideError() {
    errorDiv.style.display = 'none';
}

// Set loading state
function setLoading(loading) {
    submitBtn.disabled = loading;
    const btnText = submitBtn.querySelector('.btn-text');
    const btnLoader = submitBtn.querySelector('.btn-loader');
    
    if (loading) {
        btnText.style.display = 'none';
        btnLoader.style.display = 'inline';
    } else {
        btnText.style.display = 'inline';
        btnLoader.style.display = 'none';
    }
}

// Add to recent URLs
function addToRecent(shortUrl, originalUrl) {
    // Remove if already exists
    recentUrls = recentUrls.filter(item => item.shortUrl !== shortUrl);
    
    // Add to beginning
    recentUrls.unshift({
        shortUrl: shortUrl,
        originalUrl: originalUrl,
        createdAt: new Date().toISOString()
    });
    
    // Keep only last 10
    if (recentUrls.length > 10) {
        recentUrls = recentUrls.slice(0, 10);
    }
    
    // Save to localStorage
    localStorage.setItem('recentUrls', JSON.stringify(recentUrls));
    
    // Update UI
    loadRecentUrls();
}

// Load recent URLs
function loadRecentUrls() {
    if (recentUrls.length === 0) {
        recentUrlsDiv.innerHTML = '<p class="empty-state">No URLs shortened yet. Create your first one above!</p>';
        return;
    }
    
    recentUrlsDiv.innerHTML = recentUrls.map(item => `
        <div class="url-item">
            <div class="url-item-header">
                <a href="${item.shortUrl}" target="_blank" class="url-item-short">${item.shortUrl}</a>
                <button class="copy-btn" onclick="copyToClipboard('${item.shortUrl}')" style="padding: 6px 12px; font-size: 0.85rem;">Copy</button>
            </div>
            <div class="url-item-original">${item.originalUrl}</div>
        </div>
    `).join('');
}

// Copy to clipboard helper
function copyToClipboard(text) {
    const textarea = document.createElement('textarea');
    textarea.value = text;
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand('copy');
    document.body.removeChild(textarea);
    
    // Show notification
    alert('Copied to clipboard!');
}

// Hot-reload functions (development mode)
function startHotReload() {
    // Check if we're in development mode by trying to fetch reload-check endpoint
    checkForReload();
    
    // Poll every 2 seconds
    reloadCheckInterval = setInterval(checkForReload, 2000);
}

function checkForReload() {
    fetch('/api/reload-check')
        .then(response => {
            if (response.status === 404) {
                // Endpoint not available (production mode) - stop polling
                if (reloadCheckInterval) {
                    clearInterval(reloadCheckInterval);
                    reloadCheckInterval = null;
                }
                return null;
            }
            return response.json();
        })
        .then(data => {
            if (!data) return;
            
            // Check if any file has changed
            let hasChanged = false;
            for (const [file, modTime] of Object.entries(data)) {
                if (!lastModTimes[file] || lastModTimes[file] !== modTime) {
                    hasChanged = true;
                    break;
                }
            }
            
            // Update last known modification times
            lastModTimes = data;
            
            // Reload if files changed
            if (hasChanged && Object.keys(lastModTimes).length > 0) {
                console.log('Dashboard files changed - reloading...');
                window.location.reload();
            }
        })
        .catch(error => {
            // Silently ignore errors (endpoint might not be available in production)
        });
}

