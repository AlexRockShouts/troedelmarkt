<script lang="ts">
  import { t } from '$lib/i18n/index.js';
</script>

<div class="min-h-screen flex flex-col items-center bg-gray-50">
  <header class="pt-8 pb-4">
    <a href="/" class="text-2xl font-bold text-primary-600 hover:text-primary-700 transition-colors no-underline">
      {$t('app.name')}
    </a>
  </header>
  <main class="w-full max-w-md px-4 pb-12">
    <slot />
  </main>
</div>
