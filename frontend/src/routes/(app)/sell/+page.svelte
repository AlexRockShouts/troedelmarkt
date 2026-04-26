<script lang="ts">
  import { onMount } from 'svelte';
  import { itemsApi, type Item } from '$lib/api/items.js';
  import { t } from '$lib/i18n/index.js';

  let items: Item[] = [];
  let loading = true;

  const statusColors: Record<string, string> = {
    draft: '#94a3b8',
    active: '#16a34a',
    negotiating: '#d97706',
    sold: '#2563eb',
    cancelled: '#dc2626'
  };

  async function load() {
    loading = true;
    try {
      const res = await itemsApi.listMine();
      items = res.items ?? [];
    } finally {
      loading = false;
    }
  }

  async function cancel(id: string, title: string) {
    if (!confirm($t('item.cancel_confirm', { values: { title } }))) return;
    try {
      await itemsApi.cancel(id);
      await load();
    } catch (e: unknown) {
      alert((e as Error).message);
    }
  }

  onMount(load);
</script>

<svelte:head><title>{$t('nav.my_items')} — {$t('app.name')}</title></svelte:head>

<div class="flex justify-between items-center mb-8">
  <h1 class="text-3xl font-bold text-gray-900">{$t('nav.my_items')}</h1>
  <a href="/sell/new" class="btn-primary">{$t('items.new')}</a>
</div>

{#if loading}
  <div class="text-center py-12">
    <p class="text-gray-500 text-lg">{$t('common.loading')}</p>
  </div>
{:else if items.length === 0}
  <div class="text-center py-16 px-4">
    <p class="text-xl text-gray-500 mb-6">{$t('search.no_results')}</p>
    <a href="/sell/new" class="btn-primary">{$t('items.new')}</a>
  </div>
{:else}
  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
    {#each items as item}
      <div class="bg-white rounded-lg shadow-sm border overflow-hidden flex flex-col hover:shadow-md transition-shadow">
        {#if item.Images?.length > 0}
          <img src={item.Images[0].url} alt={item.Title} class="w-full h-48 object-cover" />
        {:else}
          <div class="h-48 bg-gray-100 flex items-center justify-center text-gray-400 text-sm">{$t('item.no_image')}</div>
        {/if}
        <div class="p-4 flex flex-col gap-3 flex-1">
          <h3 class="font-semibold text-lg leading-tight line-clamp-2 text-gray-900">{item.Title}</h3>
          <div class="flex justify-between items-center mb-2">
            <span class="px-2 py-0.5 text-white text-xs font-semibold rounded-full uppercase inline-block" style="background:{statusColors[item.Status]}">{item.Status}</span>
            <span class="font-bold text-xl text-gray-900">CHF {item.AskingPrice.toFixed(2)}</span>
          </div>
          <p class="text-sm text-gray-500">{item.Category}{item.Subcategory ? ` · ${item.Subcategory}` : ''}</p>
          {#if item.AITags?.length > 0}
            <div class="flex flex-wrap gap-1.5">
              {#each item.AITags.slice(0, 4) as tag}<span class="inline-flex px-2 py-0.5 bg-gray-100 text-xs rounded text-gray-600">{tag}</span>{/each}
            </div>
          {/if}
          <div class="flex gap-2 pt-3 mt-auto">
              <a href={`/items/${item.ID}`} class="flex-1 text-center py-2.5 px-4 border border-gray-200 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50 hover:border-gray-300 transition-all">{$t('item.view')}</a>
            {#if item.Status === 'draft'}
              <a href={`/sell/new?id=${item.ID}`} class="flex-1 text-center py-2.5 px-4 bg-primary-600 hover:bg-primary-700 text-white rounded-lg text-sm font-semibold transition-all">{$t('item.edit')}</a>
            {:else if item.Status === 'active' || item.Status === 'negotiating'}
              <button class="flex-1 py-2.5 px-4 bg-red-500 hover:bg-red-600 text-white rounded-lg text-sm font-semibold transition-all" on:click={() => cancel(item.ID, item.Title)}>{$t('item.cancel')}</button>
            {/if}
          </div>
        </div>
      </div>
    {/each}
  </div>
{/if}
