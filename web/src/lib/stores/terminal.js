import { writable } from 'svelte/store';

function createTerminalStore() {
    const { subscribe, set, update } = writable({
        isRunning: false,
        port: 7681,
        pid: null,
    });

    return {
        subscribe,
        setRunning(running) {
            update(state => ({ ...state, isRunning: running }));
        },
        setPort(port) {
            update(state => ({ ...state, port }));
        },
        setPID(pid) {
            update(state => ({ ...state, pid }));
        },
        reset() {
            set({ isRunning: false, port: 7681, pid: null });
        },
    };
}

export const terminalStore = createTerminalStore();