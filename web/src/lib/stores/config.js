import { writable } from 'svelte/store';
import { getSettings } from '../api/settings';

function createConfigStore() {
    const { subscribe, set, update } = writable({
        port: 8080,
        ttyd_port: 7681,
        docker_active: false,
        files_active: false,
        cloudflare_token: '',
        cloudflare_domain: '',
        username: 'admin',
    });

    return {
        subscribe,
        set,
        update,
        async load() {
            const result = await getSettings();
            if (result.success) {
                set(result.settings);
            }
            return result;
        },
        async save(data) {
            const result = await getSettings();
            // Update will be handled by settings page
            return result;
        },
    };
}

export const configStore = createConfigStore();