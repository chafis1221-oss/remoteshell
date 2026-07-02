<script>
    import { onMount } from 'svelte';
    import { configStore } from '../lib/stores/config';
    import { toastStore } from '../lib/stores/toast';
    import { updatePassword, deleteUser, updateCloudflare, toggleFeature } from '../lib/api/settings';
    import Modal from '../lib/components/Modal.svelte';

    let config = {};
    let isLoading = true;
    let isSaving = false;
    
    // Password section
    let newPassword = '';
    let confirmPassword = '';
    let passwordError = '';
    let passwordSuccess = '';

    // Cloudflare section
    let showToken = false;
    let cfToken = '';
    let cfDomain = '';
    let isTestingCF = false;
    let cfStatus = '';

    // Modal
    let showDeleteModal = false;
    let showFeatureModal = false;
    let featureAction = null; // { type: 'install'|'uninstall', name: string }

    // Subscribe to config
    const unsubscribe = configStore.subscribe(value => {
        if (value && Object.keys(value).length > 0) {
            config = value;
            cfToken = value.cloudflare_token || '';
            cfDomain = value.cloudflare_domain || '';
            isLoading = false;
        }
    });

    async function loadConfig() {
        isLoading = true;
        await configStore.load();
        isLoading = false;
    }

    async function handlePasswordChange() {
        passwordError = '';
        passwordSuccess = '';

        if (!newPassword || newPassword.length < 6) {
            passwordError = 'Password minimal 6 karakter';
            return;
        }

        if (newPassword !== confirmPassword) {
            passwordError = 'Password tidak cocok';
            return;
        }

        isSaving = true;
        const result = await updatePassword(newPassword);
        isSaving = false;

        if (result.success) {
            passwordSuccess = 'Password berhasil diubah ✅';
            newPassword = '';
            confirmPassword = '';
            setTimeout(() => passwordSuccess = '', 3000);
        } else {
            passwordError = result.error || 'Gagal mengubah password';
        }
    }

    async function handleDeleteUser() {
        showDeleteModal = true;
    }

    async function confirmDeleteUser() {
        showDeleteModal = false;
        isSaving = true;
        const result = await deleteUser();
        isSaving = false;

        if (result.success) {
            toastStore.show('✅ User admin berhasil dihapus. Silakan login ulang.', 'success');
            // Redirect to login
            setTimeout(() => {
                window.location.href = '/login';
            }, 1500);
        } else {
            toastStore.show('❌ Gagal hapus user: ' + (result.error || 'Unknown error'), 'error');
        }
    }

    async function handleCloudflareSave() {
        isSaving = true;
        const result = await updateCloudflare(cfToken, cfDomain);
        isSaving = false;

        if (result.success) {
            toastStore.show('✅ Tunnel reconnected', 'success');
            await loadConfig();
        } else {
            toastStore.show('❌ Gagal update Cloudflare: ' + (result.error || 'Unknown error'), 'error');
        }
    }

    async function handleTestConnection() {
        isTestingCF = true;
        cfStatus = '';
        
        // v0.01: Only check if token format is valid
        if (cfToken && cfToken.startsWith('cf_')) {
            cfStatus = '✅ Token valid';
        } else {
            cfStatus = '❌ Token tidak valid (harus dimulai dengan cf_)';
        }
        
        isTestingCF = false;
    }

    async function handleFeatureToggle(type, enabled) {
        isSaving = true;
        const result = await toggleFeature(type, enabled);
        isSaving = false;

        if (result.success) {
            toastStore.show(`✅ ${type === 'docker' ? 'Docker' : 'File Manager'} ${enabled ? 'diaktifkan' : 'dinonaktifkan'}`, 'success');
            await loadConfig();
        } else {
            toastStore.show('❌ Gagal update fitur: ' + (result.error || 'Unknown error'), 'error');
        }
    }

    onMount(() => {
        loadConfig();
        return () => unsubscribe();
    });
</script>

<div class="h-full overflow-y-auto bg-[#1a1a2e] p-6">
    <div class="max-w-3xl mx-auto space-y-6">
        <h1 class="text-2xl font-bold text-white">⚙️ Settings</h1>

        {#if isLoading}
            <div class="flex items-center justify-center py-12">
                <div class="inline-block w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full animate-spin"></div>
                <span class="ml-3 text-gray-400">Loading...</span>
            </div>
        {:else}
            <!-- Section 1: Akun & Terminal -->
            <div class="bg-[#16213e] rounded-lg border border-[#2d2d44] p-6">
                <h2 class="text-lg font-semibold text-white mb-4">👤 Akun & Terminal</h2>

                <!-- Ganti Password -->
                <div class="mb-4">
                    <label class="block text-sm font-medium text-gray-300 mb-1">
                        Ganti Password Terminal
                    </label>
                    <div class="space-y-2">
                        <input
                            type="password"
                            bind:value={newPassword}
                            placeholder="Password baru (min 6 karakter)"
                            class="w-full px-4 py-2 bg-[#1a1a2e] border border-[#2d2d44] rounded-md text-white placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-colors"
                        />
                        <input
                            type="password"
                            bind:value={confirmPassword}
                            placeholder="Konfirmasi password"
                            class="w-full px-4 py-2 bg-[#1a1a2e] border border-[#2d2d44] rounded-md text-white placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-colors"
                        />
                        {#if passwordError}
                            <p class="text-red-400 text-sm">{passwordError}</p>
                        {/if}
                        {#if passwordSuccess}
                            <p class="text-green-400 text-sm">{passwordSuccess}</p>
                        {/if}
                        <button
                            on:click={handlePasswordChange}
                            disabled={isSaving}
                            class="px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-md transition-colors text-sm"
                        >
                            {#if isSaving}⏳{:else}🔄 Ganti Password{/if}
                        </button>
                    </div>
                </div>

                <!-- Hapus User -->
                <div class="pt-4 border-t border-[#2d2d44]">
                    <button
                        on:click={handleDeleteUser}
                        class="px-4 py-2 bg-red-600 hover:bg-red-700 text-white rounded-md transition-colors text-sm"
                    >
                        🗑️ Hapus User
                    </button>
                    <p class="text-gray-500 text-xs mt-2">
                        Menghapus user akan mengeluarkan Anda dari panel. Config lain tetap aman.
                    </p>
                </div>
            </div>

            <!-- Section 2: Fitur Tambahan -->
            <div class="bg-[#16213e] rounded-lg border border-[#2d2d44] p-6">
                <h2 class="text-lg font-semibold text-white mb-4">📦 Fitur Tambahan</h2>

                <!-- Terminal (always active) -->
                <div class="flex items-center justify-between py-2 border-b border-[#2d2d44]">
                    <div>
                        <span class="text-green-400">✓</span>
                        <span class="text-white ml-2">Terminal</span>
                        <span class="text-gray-500 text-sm ml-2">- Aktif</span>
                    </div>
                    <span class="text-gray-600 text-sm">Core</span>
                </div>

                <!-- Docker Monitor -->
                <div class="flex items-center justify-between py-2 border-b border-[#2d2d44]">
                    <div>
                        <span class="text-gray-400">🔒</span>
                        <span class="text-white ml-2">Docker Monitor</span>
                        <span class="text-gray-500 text-sm ml-2">
                            {#if config.docker_active}
                                - Aktif ✅
                            {:else}
                                - Belum Install
                            {/if}
                        </span>
                    </div>
                    <button
                        on:click={() => handleFeatureToggle('docker', !config.docker_active)}
                        disabled={isSaving}
                        class="px-3 py-1 text-sm rounded-md transition-colors
                            {config.docker_active 
                                ? 'bg-red-600 hover:bg-red-700 text-white' 
                                : 'bg-blue-600 hover:bg-blue-700 text-white'}
                            disabled:opacity-50"
                    >
                        {#if config.docker_active}
                            Uninstall
                        {:else}
                            Install Sekarang
                        {/if}
                    </button>
                </div>

                <!-- File Manager -->
                <div class="flex items-center justify-between py-2">
                    <div>
                        <span class="text-gray-400">🔒</span>
                        <span class="text-white ml-2">File Manager</span>
                        <span class="text-gray-500 text-sm ml-2">
                            {#if config.files_active}
                                - Aktif ✅
                            {:else}
                                - Belum Install
                            {/if}
                        </span>
                    </div>
                    <button
                        on:click={() => handleFeatureToggle('files', !config.files_active)}
                        disabled={isSaving}
                        class="px-3 py-1 text-sm rounded-md transition-colors
                            {config.files_active 
                                ? 'bg-red-600 hover:bg-red-700 text-white' 
                                : 'bg-blue-600 hover:bg-blue-700 text-white'}
                            disabled:opacity-50"
                    >
                        {#if config.files_active}
                            Uninstall
                        {:else}
                            Install Sekarang
                        {/if}
                    </button>
                </div>

                <p class="text-gray-500 text-xs mt-3">
                    💡 Fitur yang tidak di-install tidak menggunakan RAM/CPU.
                </p>
            </div>

            <!-- Section 3: Cloudflare Tunnel -->
            <div class="bg-[#16213e] rounded-lg border border-[#2d2d44] p-6">
                <h2 class="text-lg font-semibold text-white mb-4">☁️ Cloudflare Tunnel</h2>

                <div class="space-y-3">
                    <div>
                        <label class="block text-sm font-medium text-gray-300 mb-1">
                            Token
                        </label>
                        <div class="flex gap-2">
                            <input
                                type={showToken ? 'text' : 'password'}
                                bind:value={cfToken}
                                placeholder="cf_xxx..."
                                class="flex-1 px-4 py-2 bg-[#1a1a2e] border border-[#2d2d44] rounded-md text-white placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-colors"
                            />
                            <button
                                on:click={() => showToken = !showToken}
                                class="px-3 py-2 bg-[#2d2d44] hover:bg-[#3d3d5a] text-gray-300 rounded-md transition-colors"
                            >
                                {showToken ? '🙈' : '👁️'}
                            </button>
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-gray-300 mb-1">
                            Domain
                        </label>
                        <input
                            type="text"
                            bind:value={cfDomain}
                            placeholder="stb.lu.com"
                            class="w-full px-4 py-2 bg-[#1a1a2e] border border-[#2d2d44] rounded-md text-white placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-colors"
                        />
                    </div>

                    <div class="flex gap-2">
                        <button
                            on:click={handleCloudflareSave}
                            disabled={isSaving}
                            class="px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-md transition-colors text-sm"
                        >
                            {#if isSaving}⏳{:else}💾 Ganti Token{/if}
                        </button>
                        <button
                            on:click={handleTestConnection}
                            disabled={isTestingCF}
                            class="px-4 py-2 bg-[#2d2d44] hover:bg-[#3d3d5a] disabled:opacity-50 text-gray-300 rounded-md transition-colors text-sm"
                        >
                            {#if isTestingCF}⏳{:else}🔗 Tes Koneksi{/if}
                        </button>
                    </div>

                    {#if cfStatus}
                        <p class="text-sm {cfStatus.includes('✅') ? 'text-green-400' : 'text-red-400'}">
                            {cfStatus}
                        </p>
                    {/if}

                    <p class="text-gray-500 text-xs mt-2">
                        💡 Token disimpan di config. Saat Save, tunnel otomatis restart.
                    </p>
                </div>
            </div>
        {/if}
    </div>
</div>

<!-- Delete User Modal -->
<Modal
    show={showDeleteModal}
    title="Hapus user 'admin'?"
    confirmText="Ya, Hapus"
    cancelText="Tidak"
    confirmVariant="danger"
    on:confirm={confirmDeleteUser}
    on:cancel={() => showDeleteModal = false}
>
    <p>Terminal bakal mati &amp; ga bisa login lagi pake user ini.</p>
    <p class="text-gray-500 text-sm mt-2">Config port tetap ada.</p>
</Modal>