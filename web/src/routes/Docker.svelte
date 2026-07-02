<script>
    import { onMount } from 'svelte';
    import { configStore } from '../lib/stores/config';

    let isActive = false;
    let isLoading = true;

    const unsubscribe = configStore.subscribe(value => {
        if (value) {
            isActive = value.docker_active || false;
            isLoading = false;
        }
    });

    onMount(() => {
        return () => unsubscribe();
    });
</script>

<div class="h-full flex items-center justify-center bg-[#1a1a2e]">
    <div class="text-center max-w-md px-6">
        {#if isLoading}
            <div class="inline-block w-12 h-12 border-4 border-blue-500 border-t-transparent rounded-full animate-spin"></div>
            <p class="mt-4 text-gray-400">Loading...</p>
        {:else if !isActive}
            <div class="text-6xl mb-4">🔒</div>
            <h2 class="text-2xl font-bold text-gray-300 mb-2">Fitur Belum Aktif</h2>
            <p class="text-gray-500 mb-4">
                Docker Monitor belum di-install.
            </p>
            <p class="text-sm text-gray-600">
                Aktifkan di <a href="/settings" class="text-blue-400 hover:underline">Settings</a>
            </p>
        {:else}
            <div class="text-6xl mb-4">🐳</div>
            <h2 class="text-2xl font-bold text-gray-300 mb-2">Docker Monitor</h2>
            <p class="text-gray-500 mb-4">
                Fitur ini akan tersedia di v0.02
            </p>
            <div class="bg-[#16213e] border border-[#2d2d44] rounded-lg p-4 text-left">
                <p class="text-gray-400 text-sm">📦 Container:</p>
                <p class="text-gray-500 text-xs mt-1">Belum ada data (v0.02)</p>
            </div>
        {/if}
    </div>
</div>