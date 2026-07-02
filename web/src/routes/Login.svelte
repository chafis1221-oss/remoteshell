<script>
    import { onMount } from 'svelte';
    import { authStore } from '../lib/stores/auth';
    import { login, checkAuth } from '../lib/api/auth';

    let username = 'admin';
    let password = '';
    let isLoading = false;
    let error = '';
    let setupRequired = false;

    async function handleLogin() {
        if (!username || !password) {
            error = 'Username dan password wajib diisi';
            return;
        }

        isLoading = true;
        error = '';

        const result = await login(username, password);
        
        if (result.success) {
            authStore.login(username);
            window.location.href = '/dashboard';
        } else if (result.setupRequired) {
            setupRequired = true;
            error = 'Belum ada user. Jalankan "remoteshell setup" di terminal.';
        } else {
            error = result.error || 'Login gagal';
        }

        isLoading = false;
    }

    async function checkSetup() {
        const result = await checkAuth();
        if (result.setupRequired) {
            setupRequired = true;
        }
    }

    onMount(() => {
        // Check if already authenticated
        const unsubscribe = authStore.subscribe(value => {
            if (value.isAuthenticated) {
                window.location.href = '/dashboard';
            }
        });

        checkSetup();

        return () => unsubscribe();
    });

    function handleKeydown(event) {
        if (event.key === 'Enter') {
            handleLogin();
        }
    }
</script>

<div class="min-h-screen flex items-center justify-center bg-[#1a1a2e] px-4">
    <div class="max-w-md w-full bg-[#16213e] rounded-lg shadow-2xl p-8 border border-[#2d2d44]">
        <!-- Logo -->
        <div class="text-center mb-8">
            <h1 class="text-3xl font-bold text-blue-400">RemoteShell</h1>
            <p class="text-gray-500 text-sm mt-1">Web Terminal untuk Linux</p>
        </div>

        <!-- Setup Required -->
        {#if setupRequired}
            <div class="bg-yellow-900/30 border border-yellow-600 rounded-lg p-4 mb-6">
                <p class="text-yellow-400 text-sm">
                    ⚠️ Belum ada user yang dikonfigurasi.
                </p>
                <p class="text-gray-400 text-sm mt-1">
                    Jalankan <code class="bg-[#2d2d44] px-2 py-0.5 rounded text-xs">remoteshell setup</code> di terminal server.
                </p>
            </div>
        {/if}

        <!-- Error -->
        {#if error}
            <div class="bg-red-900/30 border border-red-600 rounded-lg p-3 mb-4">
                <p class="text-red-400 text-sm">{error}</p>
            </div>
        {/if}

        <!-- Form -->
        <form on:submit|preventDefault={handleLogin}>
            <div class="space-y-4">
                <div>
                    <label class="block text-sm font-medium text-gray-300 mb-1">
                        Username
                    </label>
                    <input
                        type="text"
                        bind:value={username}
                        disabled={setupRequired}
                        class="w-full px-4 py-2 bg-[#1a1a2e] border border-[#2d2d44] rounded-md text-white placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-colors disabled:opacity-50"
                        placeholder="admin"
                    />
                </div>

                <div>
                    <label class="block text-sm font-medium text-gray-300 mb-1">
                        Password
                    </label>
                    <input
                        type="password"
                        bind:value={password}
                        disabled={setupRequired}
                        on:keydown={handleKeydown}
                        class="w-full px-4 py-2 bg-[#1a1a2e] border border-[#2d2d44] rounded-md text-white placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-colors disabled:opacity-50"
                        placeholder="Masukkan password"
                    />
                </div>

                <button
                    type="submit"
                    disabled={isLoading || setupRequired}
                    class="w-full py-2.5 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-800 disabled:cursor-not-allowed text-white font-medium rounded-md transition-colors"
                >
                    {#if isLoading}
                        <span class="inline-block w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></span>
                        Memproses...
                    {:else}
                        Login
                    {/if}
                </button>
            </div>
        </form>

        <div class="mt-6 text-center text-xs text-gray-500">
            RemoteShell v0.01 &bull; Single User Mode
        </div>
    </div>
</div>