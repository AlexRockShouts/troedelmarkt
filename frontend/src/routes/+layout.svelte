<script lang="ts">
  import { onMount } from 'svelte';
  import { browser } from '$app/environment';
  import { user } from '$lib/stores/auth.js';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { authApi } from '$lib/api/auth.js';
  import { notificationsApi } from '$lib/api/notifications.js';
  import { setupI18n, waitLocale, t, locale, SUPPORTED_LOCALES } from '$lib/i18n/index.js';

  setupI18n();
  import '../app.css';

  let mobileMenuOpen = false;
  let userDropdownOpen = false;
  let unreadCount = 0;
  let searchQuery = '';

  $: isAdmin = $user?.role === 'admin';

  function handleSearch(e: SubmitEvent) {
    e.preventDefault();
    mobileMenuOpen = false;
    const q = searchQuery.trim();
    if (q) {
      goto(`/?q=${encodeURIComponent(q)}`);
    } else {
      goto('/');
    }
  }

  function switchLang(lang: string) {
    locale.set(lang);
  }

  async function logout() {
    await authApi.logout();
    user.set(null);
    userDropdownOpen = false;
    goto('/login');
  }

  onMount(() => {
    if ($user) {
      notificationsApi.list(true, 1).then(r => {
        unreadCount = r.unread_count;
      }).catch(() => {});
    }
  });

  // Refetch unread count when navigating
  $: if ($user && $page.url) {
    notificationsApi.list(true, 1).then(r => {
      unreadCount = r.unread_count;
    }).catch(() => {});
  }

  function closeDropdowns() {
    mobileMenuOpen = false;
    userDropdownOpen = false;
  }

  $: if (browser) {
    if (mobileMenuOpen) {
      document.body.style.overflow = 'hidden';
    } else {
      document.body.style.overflow = '';
    }
  }

  // Close dropdowns on navigation
  $: $page.url, closeDropdowns();

  function handleWindowClick(e: MouseEvent) {
    const target = e.target as HTMLElement;
    if (!target.closest('.user-dropdown') && !target.closest('.mobile-menu')) {
      closeDropdowns();
    }
  }

  function navClass(active: boolean): string {
    return `px-3 py-2 rounded-lg transition-colors ${active ? 'text-primary-700 bg-primary-50' : 'text-gray-600 hover:text-primary-600 hover:bg-gray-50'}`;
  }

  function mobileNavClass(active: boolean): string {
    return `block px-3 py-2.5 rounded-lg text-sm font-medium transition-colors ${active ? 'text-primary-700 bg-primary-50' : 'text-gray-700 hover:bg-gray-50'}`;
  }
</script>

<svelte:window on:click={handleWindowClick} />

{#await waitLocale()}
  <div class="min-h-screen flex items-center justify-center">
    <div class="animate-pulse text-gray-400 text-lg font-bold">curiositytrove</div>
  </div>
{:then}
  <nav class="navbar">
    <div class="max-w-6xl mx-auto px-3 sm:px-6">
      <div class="flex items-center justify-between h-14">

        <!-- Logo -->
        <a href="/" class="text-xl font-bold text-primary-600 hover:text-primary-700 transition-colors shrink-0">
          curiositytrove
        </a>

        <!-- Search bar (desktop) -->
        <form on:submit={handleSearch} class="hidden sm:flex flex-1 max-w-md mx-6">
          <div class="relative w-full">
            <input
              type="search"
              bind:value={searchQuery}
              placeholder={$t('search.placeholder')}
              class="w-full pl-4 pr-10 py-1.5 text-sm border border-gray-300 rounded-full focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 bg-gray-50"
            />
            <button type="submit" class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-primary-500" aria-label="Search">
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"/></svg>
            </button>
          </div>
        </form>

        <!-- Desktop nav links -->
        <div class="hidden lg:flex items-center space-x-1 text-sm font-medium">
          <a href="/" class={navClass($page.url.pathname === '/' || $page.url.pathname === '/buy')}>
            {$t('nav.buy')}
          </a>
          <a href="/buy" class={navClass($page.url.pathname === '/buy')}>
            {$t('nav.my_agents')}
          </a>
          <a href="/sell" class={navClass($page.url.pathname.startsWith('/sell'))}>
            {$t('nav.my_items')}
          </a>
          <a href="/negotiations" class={navClass($page.url.pathname.startsWith('/negotiations'))}>
            {$t('nav.negotiations')}
          </a>
          <a href="/transactions" class={navClass($page.url.pathname.startsWith('/transactions'))}>
            {$t('nav.transactions')}
          </a>
          {#if isAdmin}
            <a href="/admin"
               class="px-3 py-2 rounded-lg text-amber-600 hover:text-amber-700 hover:bg-amber-50 transition-colors font-semibold"
               class:bg-amber-100={$page.url.pathname.startsWith('/admin')}>
              {$t('nav.admin')}
            </a>
          {/if}
        </div>

        <!-- Right side: language, notifications, user -->
        <div class="flex items-center space-x-1">
          {#if $user}
            <!-- Language switcher -->
            <div class="hidden sm:flex items-center space-x-0.5 mr-1">
              {#each SUPPORTED_LOCALES as lang}
                <button
                  on:click={() => switchLang(lang)}
                  class="px-1.5 py-0.5 text-xs font-medium rounded transition-colors"
                  class:text-primary-700={$locale === lang}
                  class:text-gray-400={$locale !== lang}
                  class:bg-primary-50={$locale === lang}
                  class:hover:text-primary-600={$locale !== lang}
                >
                  {lang.toUpperCase()}
                </button>
              {/each}
            </div>

            <!-- Notifications -->
            <a href="/notifications" class="relative p-2 text-gray-400 hover:text-primary-500 transition-colors rounded-lg hover:bg-gray-50">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.142 6 8.071 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9"/>
              </svg>
              {#if unreadCount > 0}
                <span class="absolute -top-0.5 -right-0.5 bg-primary-600 text-white text-xs rounded-full h-4 min-w-[16px] px-1 flex items-center justify-center font-bold">
                  {unreadCount > 99 ? '99+' : unreadCount}
                </span>
              {/if}
            </a>

            <!-- User dropdown -->
            <div class="relative user-dropdown">
              <button
                on:click={() => userDropdownOpen = !userDropdownOpen}
                class="w-8 h-8 bg-primary-600 text-white rounded-full flex items-center justify-center font-semibold text-sm hover:ring-2 hover:ring-primary-400 transition-all"
              >
                {$user.firstName?.[0]}{$user.lastName?.[0]}
              </button>
              {#if userDropdownOpen}
                <div class="absolute right-0 mt-2 w-48 bg-white rounded-lg shadow-lg border border-gray-100 py-1 z-50">
                  <div class="px-4 py-2 border-b border-gray-100">
                    <p class="text-sm font-medium text-gray-900">{$user.firstName} {$user.lastName}</p>
                    <p class="text-xs text-gray-500">{$user.email}</p>
                  </div>
                  <a href="/notifications" class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-50" on:click={() => userDropdownOpen = false}>
                    {$t('nav.notifications')}
                    {#if unreadCount > 0}
                      <span class="ml-2 bg-primary-100 text-primary-700 text-xs px-1.5 rounded-full">{unreadCount}</span>
                    {/if}
                  </a>
                  <a href="/profile" class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-50" on:click={() => userDropdownOpen = false}>
                    {$t('nav.profile')}
                  </a>
                  <button on:click={logout} class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-50">
                    {$t('nav.logout')}
                  </button>
                </div>
              {/if}
            </div>

            <!-- Mobile menu button -->
            <button
              on:click={() => mobileMenuOpen = !mobileMenuOpen}
              class="lg:hidden p-2 text-gray-500 hover:text-primary-600 rounded-lg hover:bg-gray-50"
              aria-label="Toggle menu"
            >
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                {#if mobileMenuOpen}
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
                {:else}
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"/>
                {/if}
              </svg>
            </button>
          {:else}
            <a href="/login" class="btn-primary text-sm">{$t('auth.login')}</a>
            <a href="/register" class="hidden sm:inline-flex btn-secondary text-sm ml-2">{$t('auth.register')}</a>
          {/if}
        </div>
      </div>
    </div>

    <!-- Mobile overlay -->
    {#if mobileMenuOpen}
      <div
        class="fixed inset-0 bg-black/30 z-40 lg:hidden"
        on:click={() => mobileMenuOpen = false}
        role="presentation"
      ></div>
    {/if}

    <!-- Mobile slide-out menu -->
    <div
      class="fixed top-0 right-0 h-full w-64 bg-white shadow-xl z-50 transform transition-transform duration-200 ease-in-out lg:hidden mobile-menu"
      class:translate-x-0={mobileMenuOpen}
      class:translate-x-full={!mobileMenuOpen}
    >
      <div class="flex items-center justify-between p-4 border-b border-gray-100">
        <span class="font-semibold text-gray-900">Menu</span>
        <button on:click={() => mobileMenuOpen = false} class="p-1 text-gray-400 hover:text-gray-600" aria-label="Close menu">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
          </svg>
        </button>
      </div>

      <!-- Mobile search -->
      <form on:submit={handleSearch} class="p-3 border-b border-gray-100">
        <div class="relative">
          <input
            type="search"
            bind:value={searchQuery}
            placeholder={$t('search.placeholder')}
            class="w-full pl-3 pr-10 py-2 text-sm border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
          />
          <button type="submit" class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400" aria-label="Search">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"/></svg>
          </button>
        </div>
      </form>

      <nav class="p-2">
        <a href="/" on:click={() => mobileMenuOpen = false}
           class={mobileNavClass($page.url.pathname === '/' || $page.url.pathname === '/buy')}>
          {$t('nav.buy')}
        </a>
        <a href="/buy" on:click={() => mobileMenuOpen = false}
           class={mobileNavClass($page.url.pathname === '/buy')}>
          {$t('nav.my_agents')}
        </a>
        <a href="/sell" on:click={() => mobileMenuOpen = false}
           class={mobileNavClass($page.url.pathname.startsWith('/sell'))}>
          {$t('nav.my_items')}
        </a>
        <a href="/negotiations" on:click={() => mobileMenuOpen = false}
           class={mobileNavClass($page.url.pathname.startsWith('/negotiations'))}>
          {$t('nav.negotiations')}
        </a>
        <a href="/transactions" on:click={() => mobileMenuOpen = false}
           class={mobileNavClass($page.url.pathname.startsWith('/transactions'))}>
          {$t('nav.transactions')}
        </a>
        {#if isAdmin}
          <a href="/admin" on:click={() => mobileMenuOpen = false}
             class="block px-3 py-2.5 rounded-lg text-sm font-semibold text-amber-600 hover:bg-amber-50 transition-colors"
             class:bg-amber-50={$page.url.pathname.startsWith('/admin')}>
            {$t('nav.admin')}
          </a>
        {/if}
      </nav>

      <!-- Mobile language switcher -->
      <div class="border-t border-gray-100 p-3">
        <p class="text-xs text-gray-500 mb-2 px-1">{$t('nav.language')}</p>
        <div class="flex space-x-1">
          {#each SUPPORTED_LOCALES as lang}
            <button
              on:click={() => switchLang(lang)}
              class="flex-1 py-1.5 text-xs font-medium rounded transition-colors"
              class:text-primary-700={$locale === lang}
              class:text-gray-500={$locale !== lang}
              class:bg-primary-50={$locale === lang}
              class:hover:bg-gray-50={$locale !== lang}
            >
              {lang.toUpperCase()}
            </button>
          {/each}
        </div>
      </div>
    </div>
  </nav>

  <main>
    <slot />
  </main>
{/await}
