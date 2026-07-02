import { writable } from 'svelte/store';

function createAuthStore() {
    const { subscribe, set, update } = writable({
        isAuthenticated: false,
        username: null,
    });

    return {
        subscribe,
        login(username = 'admin') {
            set({ isAuthenticated: true, username });
        },
        logout() {
            set({ isAuthenticated: false, username: null });
        },
    };
}

export const authStore = createAuthStore();