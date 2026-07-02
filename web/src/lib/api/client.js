const API_BASE = '/api';

export async function fetchAPI(endpoint, options = {}) {
    const url = `${API_BASE}${endpoint}`;
    const defaultOptions = {
        headers: {
            'Content-Type': 'application/json',
        },
        credentials: 'include',
    };

    const mergedOptions = {
        ...defaultOptions,
        ...options,
        headers: {
            ...defaultOptions.headers,
            ...options.headers,
        },
    };

    try {
        const response = await fetch(url, mergedOptions);
        
        // Handle 401 - session expired
        if (response.status === 401) {
            // Clear auth state
            return { error: 'unauthorized', status: 401 };
        }

        const data = await response.json();
        return data;
    } catch (error) {
        console.error('API request failed:', error);
        return { error: error.message };
    }
}