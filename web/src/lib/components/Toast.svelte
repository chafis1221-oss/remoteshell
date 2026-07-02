<script>
    import { onMount, onDestroy } from 'svelte';
    import { toastStore } from '../stores/toast';

    let toasts = [];
    let timeoutIds = [];

    const unsubscribe = toastStore.subscribe((toast) => {
        if (toast) {
            const id = Date.now() + Math.random();
            toasts = [...toasts, { ...toast, id }];
            
            // Auto dismiss after 4 seconds
            const timeoutId = setTimeout(() => {
                toasts = toasts.filter(t => t.id !== id);
            }, 4000);
            timeoutIds.push(timeoutId);
        }
    });

    function removeToast(id) {
        toasts = toasts.filter(t => t.id !== id);
    }

    function getToastClass(type) {
        switch (type) {
            case 'success': return 'bg-green-600';
            case 'error': return 'bg-red-600';
            case 'warning': return 'bg-yellow-600';
            default: return 'bg-blue-600';
        }
    }

    onDestroy(() => {
        timeoutIds.forEach(id => clearTimeout(id));
        unsubscribe();
    });
</script>

{#if toasts.length > 0}
    <div class="fixed bottom-4 right-4 z-50 space-y-2">
        {#each toasts as toast}
            <div
                class="max-w-sm px-4 py-3 rounded-lg shadow-lg text-white {getToastClass(toast.type)} animate-slide-up"
                role="alert"
            >
                <div class="flex items-center justify-between gap-3">
                    <span class="text-sm">{toast.message}</span>
                    <button
                        on:click={() => removeToast(toast.id)}
                        class="text-white/70 hover:text-white transition-colors"
                    >
                        ✕
                    </button>
                </div>
            </div>
        {/each}
    </div>
{/if}

<style>
    @keyframes slide-up {
        from {
            opacity: 0;
            transform: translateY(20px);
        }
        to {
            opacity: 1;
            transform: translateY(0);
        }
    }

    .animate-slide-up {
        animation: slide-up 0.3s ease-out;
    }
</style>