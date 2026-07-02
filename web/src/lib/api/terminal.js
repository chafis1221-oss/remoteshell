import { fetchAPI } from './client';

export async function startTerminal() {
    const result = await fetchAPI('/terminal/start', {
        method: 'POST',
    });
    
    if (result.error) {
        return { success: false, error: result.error };
    }
    
    return { success: true, running: result.running, port: result.port };
}

export async function stopTerminal() {
    const result = await fetchAPI('/terminal/stop', {
        method: 'POST',
    });
    
    if (result.error) {
        return { success: false, error: result.error };
    }
    
    return { success: true, running: false };
}

export async function getTerminalStatus() {
    const result = await fetchAPI('/terminal/status');
    
    if (result.error) {
        return { running: false, error: result.error };
    }
    
    return { running: result.running, port: result.port };
}

export function getWebSocketURL() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.host;
    return `${protocol}//${host}/api/terminal/ws`;
}