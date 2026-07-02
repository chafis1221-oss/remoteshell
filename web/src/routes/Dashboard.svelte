<script>
    import { onMount } from 'svelte';
    import Terminal from '../lib/components/Terminal.svelte';

    let isFullscreen = false;
    let terminalRef;

    function toggleFullscreen() {
        isFullscreen = !isFullscreen;
        if (isFullscreen) {
            document.documentElement.requestFullscreen();
        } else {
            if (document.fullscreenElement) {
                document.exitFullscreen();
            }
        }
    }

    function handleFullscreenNewTab() {
        window.open('/terminal?full=true', '_blank');
    }

    onMount(() => {
        document.addEventListener('fullscreenchange', () => {
            if (!document.fullscreenElement) {
                isFullscreen = false;
            }
        });
    });
</script>

<div class="h-full flex flex-col bg-[#1a1a2e]">
    <!-- Terminal Component -->
    <div class="flex-1">
        <Terminal
            bind:this={terminalRef}
            isFullscreen={isFullscreen}
            onFullscreenToggle={toggleFullscreen}
            onFullscreenNewTab={handleFullscreenNewTab}
        />
    </div>
</div>