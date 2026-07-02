<script>
  import { onMount } from 'svelte';
  import { authStore } from './lib/stores/auth';
  import Login from './routes/Login.svelte';
  import Dashboard from './routes/Dashboard.svelte';
  import Settings from './routes/Settings.svelte';
  import Docker from './routes/Docker.svelte';
  import Sidebar from './lib/components/Sidebar.svelte';
  import Toast from './lib/components/Toast.svelte';

  let currentRoute = '/dashboard';
  let isAuthenticated = false;
  let loading = true;
  let toastMessage = '';
  let toastType = 'info';

  // Subscribe to auth store
  const unsubscribeAuth = authStore.subscribe(value => {
    isAuthenticated = value.isAuthenticated;
    if (value.isAuthenticated) {
      loading = false;
    }
  });

  // Handle route changes
  function navigateTo(route) {
    if (route === currentRoute) return;
    currentRoute = route;
    window.history.pushState({}, '', route);
  }

  function handleShowToast(event) {
    toastMessage = event.detail.message;
    toastType = event.detail.type || 'info';
    // Auto clear after 4 seconds
    setTimeout(() => {
      toastMessage = '';
    }, 4000);
  }

  // Check auth on mount
  onMount(async () => {
    const { checkAuth } = await import('./lib/api/auth');
    const result = await checkAuth();
    
    if (result.authenticated) {
      authStore.login();
      // Redirect to dashboard
      const path = window.location.pathname;
      if (path === '/' || path === '/login') {
        currentRoute = '/dashboard';
      } else if (path.startsWith('/settings')) {
        currentRoute = '/settings';
      } else if (path.startsWith('/docker')) {
        currentRoute = '/docker';
      } else {
        currentRoute = '/dashboard';
      }
    } else if (result.setupRequired) {
      currentRoute = '/login';
    } else {
      currentRoute = '/login';
    }
    loading = false;
  });

  // Handle browser back/forward
  window.addEventListener('popstate', () => {
    const path = window.location.pathname;
    if (path.startsWith('/settings')) {
      currentRoute = '/settings';
    } else if (path.startsWith('/docker')) {
      currentRoute = '/docker';
    } else if (path === '/login') {
      currentRoute = '/login';
    } else {
      currentRoute = '/dashboard';
    }
  });
</script>

{#if loading}
  <div class="flex items-center justify-center h-screen bg-[#1a1a2e]">
    <div class="text-center">
      <div class="inline-block w-12 h-12 border-4 border-blue-500 border-t-transparent rounded-full animate-spin"></div>
      <p class="mt-4 text-gray-400">Loading RemoteShell...</p>
    </div>
  </div>
{:else}
  <div class="flex h-screen bg-[#1a1a2e]">
    {#if isAuthenticated && currentRoute !== '/login'}
      <Sidebar on:navigate={e => navigateTo(e.detail)} on:showToast={handleShowToast} />
    {/if}
    <div class="flex-1 overflow-hidden">
      {#if currentRoute === '/login'}
        <Login />
      {:else if !isAuthenticated}
        <Login />
      {:else if currentRoute === '/dashboard'}
        <Dashboard />
      {:else if currentRoute === '/settings'}
        <Settings />
      {:else if currentRoute === '/docker'}
        <Docker />
      {:else}
        <Dashboard />
      {/if}
    </div>
  </div>
{/if}

{#if toastMessage}
  <Toast message={toastMessage} type={toastType} />
{/if}