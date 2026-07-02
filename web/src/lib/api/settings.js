import { fetchAPI } from './client';

export async function getSettings() {
    const result = await fetchAPI('/settings');
    
    if (result.error) {
        return { success: false, error: result.error };
    }
    
    return { success: true, settings: result };
}

export async function updateSettings(data) {
    const result = await fetchAPI('/settings', {
        method: 'POST',
        body: JSON.stringify(data),
    });
    
    if (result.error) {
        return { success: false, error: result.error };
    }
    
    return { success: true };
}

export async function deleteUser() {
    const result = await fetchAPI('/settings/user', {
        method: 'DELETE',
    });
    
    if (result.error) {
        return { success: false, error: result.error };
    }
    
    return { success: true };
}

export async function updatePassword(newPassword) {
    return updateSettings({ new_password: newPassword });
}

export async function toggleFeature(feature, enabled) {
    const data = {};
    if (feature === 'docker') {
        data.docker_enabled = enabled;
    } else if (feature === 'files') {
        data.files_enabled = enabled;
    }
    return updateSettings(data);
}

export async function updateCloudflare(token, domain) {
    const data = {};
    if (token !== undefined) data.cloudflare_token = token;
    if (domain !== undefined) data.cloudflare_domain = domain;
    return updateSettings(data);
}