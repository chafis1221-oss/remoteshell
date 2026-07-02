<script>
    import { onMount } from 'svelte';
    import { createEventDispatcher } from 'svelte';

    export let show = false;
    export let title = 'Konfirmasi';
    export let confirmText = 'Ya, Matikan';
    export let cancelText = 'Tidak';
    export let confirmVariant = 'danger'; // 'danger' | 'primary' | 'success'

    const dispatch = createEventDispatcher();
    let modalRef;
    let confirmButtonRef;

    function handleConfirm() {
        dispatch('confirm');
    }

    function handleCancel() {
        dispatch('cancel');
    }

    function handleOverlayClick(event) {
        if (event.target === modalRef) {
            handleCancel();
        }
    }

    function handleKeydown(event) {
        if (event.key === 'Escape') {
            handleCancel();
        }
        if (event.key === 'Enter' && event.target === confirmButtonRef) {
            handleConfirm();
        }
    }

    onMount(() => {
        if (show) {
            // Default focus to cancel button (Tidak)
            // Wait for DOM render
            setTimeout(() => {
                const cancelBtn = modalRef?.querySelector('[data-cancel]');
                if (cancelBtn) cancelBtn.focus();
            }, 100);
        }
    });

    $: if (show) {
        document.addEventListener('keydown', handleKeydown);
    } else {
        document.removeEventListener('keydown', handleKeydown);
    }
</script>

{#if show}
    <div
        bind:this={modalRef}
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/70"
        on:click={handleOverlayClick}
    >
        <div class="bg-[#1e293b] rounded-lg shadow-2xl max-w-md w-full mx-4 p-6 border border-[#2d2d44]">
            <!-- Header -->
            <div class="flex items-center justify-between mb-4">
                <h2 class="text-xl font-bold text-white">{title}</h2>
                <button
                    on:click={handleCancel}
                    class="text-gray-400 hover:text-white transition-colors"
                >
                    ✕
                </button>
            </div>

            <!-- Body -->
            <div class="text-gray-300 mb-6">
                <slot></slot>
            </div>

            <!-- Footer -->
            <div class="flex items-center justify-end gap-2">
                <button
                    data-cancel
                    on:click={handleCancel}
                    class="px-4 py-2 text-gray-300 hover:text-white hover:bg-[#2d2d44] rounded-md transition-colors"
                >
                    {cancelText}
                </button>
                <button
                    bind:this={confirmButtonRef}
                    on:click={handleConfirm}
                    class="px-4 py-2 rounded-md transition-colors
                        {confirmVariant === 'danger' ? 'bg-red-600 hover:bg-red-700 text-white' : ''}
                        {confirmVariant === 'primary' ? 'bg-blue-600 hover:bg-blue-700 text-white' : ''}
                        {confirmVariant === 'success' ? 'bg-green-600 hover:bg-green-700 text-white' : ''}"
                >
                    {confirmText}
                </button>
            </div>
        </div>
    </div>
{/if}