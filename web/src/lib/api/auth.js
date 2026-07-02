import { fetchAPI } from './client';

export async function login(username, password) {
    const result = await fetchAPI('/login', {
        method: 'POST',
        body: JSON.stringify({ username, password }),
    });

    if (result.success) {
        return { success: true };
    }

    // Check if setup is required
    if (result.setup_required) {
        return { success: false, setupRequired: true };
    }

    return { success: false, error: result.error || 'Login failed' };
}

export async function logout() {
    await fetchAPI('/logout', {
        method: 'POST',
    });
    return { success: true };
}

export async function checkAuth() {
    try {
        const result = await fetchAPI('/setup');
        
        if (result.setup_required) {
            return { authenticated: false, setupRequired: true };
        }

        // Try to access a protected endpoint to check session
        const status = await fetchAPI('/terminal/status');
        
        if (status.error === 'unauthorized' || status.status === 401) {
            return { authenticated: false };
        }

        return { authenticated: true };
    } catch (error) {
        return { authenticated: false };
    }
}