<script>
    import { createEventDispatcher } from 'svelte';
    import { authStore } from '../stores/auth';
    import { configStore } from '../stores/config';

    const dispatch = createEventDispatcher();
    let currentRoute = '/dashboard';

    let menuItems = [
        { id: 'terminal', label: '💻 Terminal', route: '/dashboard', locked: false },
        { id: 'docker', label: '🐳 Docker Monitor', route: '/docker', locked: true },
        { id: 'files', label: '📁 File Manager', route: '/files', locked: true },
        { id: 'settings', label: '⚙️ Settings', route: '/settings', locked: false },
    ];

    // Subscribe to config to update locked status
    const unsubscribe = configStore.subscribe((config) => {
        if (config) {
            menuItems = menuItems.map(item => {
                if (item.id === 'docker') {
                    return { ...item, locked: !config.docker_active };
                }
                if (item.id === 'files') {
                    return { ...item, locked: !config.files_active };
                }
                return item;
            });
        }
    });

    function navigateTo(route, locked) {
        if (locked) {
            // Show tooltip via toast
            dispatch('showToast', {
                message: '🔒 Fitur belum aktif. Aktifkan di Settings.',
                type: 'warning'
            });
            return;
        }
        currentRoute = route;
        dispatch('navigate', route);
    }

    function handleLogout() {
        authStore.logout();
        navigateTo('/login', false);
    }

    $: isAuthenticated = false;
    const unsubscribeAuth = authStore.subscribe(value => {
        isAuthenticated = value.isAuthenticated;
    });
</script>

<div class="sidebar w-56 bg-[#16213e] h-screen flex flex-col border-r border-[#2d2d44]">
    <div class="p-4 border-b border-[#2d2d44]">
        <h1 class="text-xl font-bold text-blue-400">RemoteShell</h1>
        <p class="text-xs text-gray-500">v0.01</p>
    </div>

    <nav class="flex-1 p-2 space-y-1">
        {#each menuItems as item}
            <button
                class="w-full text-left px-3 py-2 rounded-md transition-colors duration-150 flex items-center gap-2
                    {currentRoute === item.route ? 'bg-blue-600 text-white' : ''}
                    {item.locked ? 'text-gray-500 cursor-not-allowed opacity-60' : 'text-gray-300 hover:bg-[#2d2d44]'}"
                on:click={() => navigateTo(item.route, item.locked)}
                disabled={item.locked}
                title={item.locked ? 'Fitur belum aktif. Aktifkan di Settings.' : ''}
            >
                <span>{item.label}</span>
                {#if item.locked}
                    <span class="ml-auto text-xs">🔒</span>
                {/if}
            </button>
        {/each}
    </nav>

    <div class="p-4 border-t border-[#2d2d44]">
        {#if isAuthenticated}
            <button
                on:click={handleLogout}
                class="w-full text-left px-3 py-2 rounded-md text-red-400 hover:bg-[#2d2d44] transition-colors duration-150"
            >
                🚪 Logout
            </button>
        {/if}
    </div>
</div>

<style>
    .sidebar {
        min-width: 224px;
        max-width: 224px;
        flex-shrink: 0;
    }
</style>