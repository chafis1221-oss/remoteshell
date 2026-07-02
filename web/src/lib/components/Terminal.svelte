<script>
    import { onMount, onDestroy } from 'svelte';
    import { Terminal as XTerm } from 'xterm';
    import { FitAddon } from 'xterm-addon-fit';
    import { WebLinksAddon } from 'xterm-addon-web-links';
    import 'xterm/css/xterm.css';

    import Modal from './Modal.svelte';
    import { getWebSocketURL } from '../api/terminal';
    import { terminalStore } from '../stores/terminal';
    import { authStore } from '../stores/auth';

    export let isFullscreen = false;
    export let onFullscreenToggle = () => {};
    export let onFullscreenNewTab = () => {};

    let terminalContainer;
    let terminal;
    let fitAddon;
    let ws = null;
    let isConnected = false;
    let isRunning = false;
    let showStopModal = false;
    let isStopping = false;

    // Subscribe to terminal store
    const unsubscribeTerminal = terminalStore.subscribe(value => {
        isRunning = value.isRunning;
        if (!isRunning && ws) {
            ws.close();
            ws = null;
            isConnected = false;
        }
        if (isRunning && !ws && terminal) {
            connectWebSocket();
        }
    });

    function initTerminal() {
        if (terminal) return;

        terminal = new XTerm({
            cursorBlink: true,
            fontSize: 14,
            fontFamily: 'monospace',
            theme: {
                background: '#1a1a2e',
                foreground: '#e2e8f0',
                cursor: '#60a5fa',
                cursorAccent: '#1a1a2e',
                selection: 'rgba(96, 165, 250, 0.3)',
                black: '#1a1a2e',
                red: '#ef4444',
                green: '#22c55e',
                yellow: '#eab308',
                blue: '#3b82f6',
                magenta: '#a855f7',
                cyan: '#06b6d4',
                white: '#e2e8f0',
                brightBlack: '#4a4a6a',
                brightRed: '#f87171',
                brightGreen: '#4ade80',
                brightYellow: '#facc15',
                brightBlue: '#60a5fa',
                brightMagenta: '#c084fc',
                brightCyan: '#22d3ee',
                brightWhite: '#f8fafc',
            }
        });

        fitAddon = new FitAddon();
        terminal.loadAddon(fitAddon);
        terminal.loadAddon(new WebLinksAddon());

        terminal.open(terminalContainer);
        fitAddon.fit();

        // Handle resize
        const resizeObserver = new ResizeObserver(() => {
            if (fitAddon) fitAddon.fit();
        });
        resizeObserver.observe(terminalContainer);

        // Handle fullscreen ESC
        document.addEventListener('fullscreenchange', handleFullscreenChange);

        // Connect if running
        if (isRunning) {
            connectWebSocket();
        }
    }

    function connectWebSocket() {
        if (!terminal) return;
        if (ws && ws.readyState === WebSocket.OPEN) return;

        const url = getWebSocketURL();
        ws = new WebSocket(url);

        ws.onopen = () => {
            isConnected = true;
            terminal.loadAddon(fitAddon);
            fitAddon.fit();
            terminal.focus();
        };

        ws.onmessage = (event) => {
            if (terminal && isConnected) {
                terminal.write(event.data);
            }
        };

        ws.onclose = () => {
            isConnected = false;
            ws = null;
            if (terminal && !isStopping) {
                terminal.write('\r\n\x1b[31m⚠️ Koneksi terputus. Menghubungkan ulang...\x1b[0m\r\n');
                // Try reconnect after 3 seconds
                setTimeout(() => {
                    if (isRunning && !ws) {
                        connectWebSocket();
                    }
                }, 3000);
            }
        };

        ws.onerror = (error) => {
            console.error('WebSocket error:', error);
            isConnected = false;
        };
    }

    function handleFullscreenChange() {
        if (!document.fullscreenElement) {
            onFullscreenToggle();
        }
    }

    function handleStopClick() {
        if (isStopping) return;
        showStopModal = true;
    }

    async function confirmStop() {
        showStopModal = false;
        isStopping = true;
        
        const { stopTerminal } = await import('../api/terminal');
        const result = await stopTerminal();
        
        isStopping = false;
        
        if (result.success) {
            terminalStore.setRunning(false);
            if (ws) {
                ws.close();
                ws = null;
                isConnected = false;
            }
            // Clear terminal
            if (terminal) {
                terminal.clear();
                terminal.write('\r\n\x1b[33m🛑 Terminal dimatikan.\x1b[0m\r\n');
                terminal.write('\x1b[36m▶️ Klik "Start Lagi" untuk menghidupkan ulang\x1b[0m\r\n');
            }
        } else {
            // Show error via toast
            const { toastStore } = await import('../stores/toast');
            toastStore.show('❌ Gagal mematikan terminal: ' + (result.error || 'Unknown error'), 'error');
        }
    }

    function cancelStop() {
        showStopModal = false;
    }

    async function handleStart() {
        const { startTerminal } = await import('../api/terminal');
        const result = await startTerminal();
        
        if (result.success) {
            terminalStore.setRunning(true);
            if (terminal) {
                terminal.clear();
            }
            connectWebSocket();
        } else {
            const { toastStore } = await import('../stores/toast');
            toastStore.show('❌ Gagal memulai terminal: ' + (result.error || 'Unknown error'), 'error');
        }
    }

    function handleFullscreenClick() {
        const container = terminalContainer.closest('.terminal-wrapper');
        if (container) {
            if (!document.fullscreenElement) {
                container.requestFullscreen();
            } else {
                document.exitFullscreen();
            }
        }
    }

    function handleRightClick(event) {
        event.preventDefault();
        // Show context menu options
        if (confirm('Buka terminal di tab baru?')) {
            const url = `/terminal?full=true`;
            window.open(url, '_blank');
        }
    }

    onMount(() => {
        initTerminal();
        // Check status on mount
        const checkStatus = async () => {
            const { getTerminalStatus } = await import('../api/terminal');
            const result = await getTerminalStatus();
            if (result.running) {
                terminalStore.setRunning(true);
            } else {
                terminalStore.setRunning(false);
                if (terminal) {
                    terminal.write('\r\n\x1b[33m🛑 Terminal dalam keadaan mati.\x1b[0m\r\n');
                    terminal.write('\x1b[36m▶️ Klik "Start Lagi" untuk menghidupkan\x1b[0m\r\n');
                }
            }
        };
        checkStatus();

        return () => {
            if (ws) {
                ws.close();
            }
            if (terminal) {
                terminal.dispose();
            }
            document.removeEventListener('fullscreenchange', handleFullscreenChange);
            unsubscribeTerminal();
        };
    });

    function handleTerminalResize() {
        if (fitAddon) {
            fitAddon.fit();
        }
    }

    // Resize on window resize
    onMount(() => {
        window.addEventListener('resize', handleTerminalResize);
        return () => {
            window.removeEventListener('resize', handleTerminalResize);
        };
    });
</script>

<div class="terminal-wrapper h-full flex flex-col bg-[#1a1a2e]">
    <!-- Toolbar -->
    <div class="flex items-center justify-between px-4 py-2 bg-[#16213e] border-b border-[#2d2d44]">
        <div class="flex items-center gap-2">
            <span class="text-sm font-medium text-gray-300">Terminal</span>
            <span class="text-xs text-gray-500">
                {#if isRunning}
                    <span class="text-green-400">● Online</span>
                {:else}
                    <span class="text-red-400">● Offline</span>
                {/if}
            </span>
        </div>
        <div class="flex items-center gap-2">
            {#if !isRunning}
                <button
                    on:click={handleStart}
                    class="px-3 py-1 text-sm bg-blue-600 hover:bg-blue-700 text-white rounded-md transition-colors"
                >
                    ▶️ Start Lagi
                </button>
            {/if}
            <button
                on:click={handleFullscreenClick}
                on:contextmenu={handleRightClick}
                class="px-2 py-1 text-gray-400 hover:text-white hover:bg-[#2d2d44] rounded transition-colors"
                title="⛶ Fullscreen (klik kanan untuk tab baru)"
            >
                ⛶
            </button>
            {#if isRunning}
                <button
                    on:click={handleStopClick}
                    disabled={isStopping}
                    class="px-3 py-1 text-sm bg-red-600 hover:bg-red-700 text-white rounded-md transition-colors disabled:opacity-50"
                >
                    {#if isStopping}
                        ⏳
                    {:else}
                        🛑 Stop
                    {/if}
                </button>
            {/if}
        </div>
    </div>

    <!-- Terminal -->
    <div
        bind:this={terminalContainer}
        class="flex-1 overflow-hidden bg-[#1a1a2e]"
    ></div>
</div>

<!-- Stop Confirmation Modal -->
<Modal
    show={showStopModal}
    title="Kill terminal full?"
    on:confirm={confirmStop}
    on:cancel={cancelStop}
>
    <p>Semua proses yg lagi jalan di terminal ini bakal mati.</p>
</Modal>