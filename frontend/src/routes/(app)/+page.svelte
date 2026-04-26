<script lang="ts">
	import { onMount } from 'svelte';
	import { itemsApi, type Item, type SearchParams } from '$lib/api/items.js';
	import { user } from '$lib/stores/auth.js';
	import { locale, t } from '$lib/i18n/index.js';

	const categories = ['', 'Electronics', 'Clothing', 'Furniture', 'Books', 'Sports', 'Toys', 'Art', 'Jewelry', 'Vehicles', 'Other'];

	let items: Item[] = [];
	let loading = true;
	let q = '';
	let category = '';
	let minPrice = 0;
	let maxPrice = 0;

	async function search() {
		loading = true;
		const params: SearchParams = { lang: $locale || $user?.preferredLang || 'en', limit: 30 };
		if (q) params.q = q;
		if (category) params.category = category;
		if (minPrice > 0) params.min_price = minPrice;
		if (maxPrice > 0) params.max_price = maxPrice;
		try {
			const res = await itemsApi.search(params);
			items = res.items ?? [];
		} finally {
			loading = false;
		}
	}

	onMount(search);
	// Re-run search when language changes
	$: $locale, search();

	function handleSearch(e: any) {
		e.preventDefault();
		search();
	}
</script>

<svelte:head><title>{$t('search.browse')} — {$t('app.name')}</title></svelte:head>

<section class="text-center py-12 mb-12 bg-white border-b border-gray-100">
  <h1 class="max-w-4xl mx-auto text-3xl md:text-4xl lg:text-5xl font-bold text-gray-900 mb-6 leading-tight">{$t('search.browse')}</h1>
  <p class="max-w-3xl mx-auto text-base md:text-lg text-gray-700 leading-relaxed mb-6">{$t('search.tagline')}</p>
</section>

<div class="mb-12">
  <form onsubmit={handleSearch} class="max-w-4xl mx-auto p-6 bg-white rounded-xl border border-gray-100 shadow-sm">
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-6">
      <div class="lg:col-span-2">
        <label class="form-label sr-only">{$t('common.search')}</label>
        <input class="input" type="search" bind:value={q} placeholder={$t('search.placeholder')} />
      </div>
      <div>
        <label class="form-label">{$t('search.filter_category')}</label>
        <select class="select" bind:value={category}>
          {#each categories as c}
            <option value={c}>{c || $t('search.all_categories')}</option>
          {/each}
        </select>
      </div>
      <div>
        <label class="form-label">{$t('search.min_price')}</label>
        <input class="input" type="number" bind:value={minPrice} placeholder="0" min="0" step="0.01" />
      </div>
      <div>
        <label class="form-label">{$t('search.max_price')}</label>
        <input class="input" type="number" bind:value={maxPrice} placeholder="—" min="0" step="0.01" />
      </div>
      <div class="flex items-end">
        <button type="submit" class="btn-primary w-full h-12">{$t('search.button')}</button>
      </div>
    </div>
  </form>
</div>

{#if loading}
  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5 gap-6 mb-16">
    {#each Array(12) as _}
      <div class="card animate-pulse">
        <div class="card-image bg-gradient-to-br from-gray-200 to-gray-300"></div>
        <div class="p-6 space-y-4">
          <div class="h-6 bg-gray-300 rounded-lg w-4/5"></div>
          <div class="h-4 bg-gray-300 rounded w-3/5"></div>
          <div class="flex justify-between items-center">
            <div class="h-7 bg-gray-300 rounded-full w-20"></div>
            <div class="h-5 bg-gray-300 rounded-full w-16"></div>
          </div>
        </div>
      </div>
    {/each}
  </div>
{:else if items.length === 0}
  <div class="text-center py-16 px-8">
    <div class="w-24 h-24 mx-auto mb-8 bg-gray-100 rounded-2xl flex items-center justify-center text-4xl shadow-sm border">🛒</div>
    <h2 class="text-3xl md:text-4xl font-bold text-gray-900 mb-4">{$t('search.no_match')}</h2>
    <p class="text-lg text-gray-600 mb-8 max-w-lg mx-auto leading-relaxed">{$t('search.no_match_hint')}</p>
    <button onclick={search} class="btn-primary text-base px-8 py-3">{$t('search.browse_popular')}</button>
  </div>
{:else}
  <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5 gap-4 md:gap-6">
    {#each items as item (item.ID)}
      <a href={`/items/${item.ID}`} class="card group">
        <div class="card-image overflow-hidden">
          {#if item.Images?.[0]}
            <img src={item.Images[0].url} alt={item.Title} class="group-hover:scale-110 transition-transform duration-500" />
          {:else}
            <div class="flex items-center justify-center h-full text-4xl text-gray-400 bg-gradient-to-br from-gray-100 to-gray-200">📦</div>
          {/if}
        </div>
        <div class="p-4 pb-6">
          <h3 class="text-lg font-bold text-gray-900 mb-2 line-clamp-2 group-hover:text-primary-600 transition-colors">{item.Title}</h3>
          <div class="text-sm text-gray-500 mb-4 capitalize flex items-center gap-1">
            {item.Category}
            {#if item.Subcategory} · {item.Subcategory} {/if}
          </div>
          <div class="flex items-center justify-between">
            <span class="text-xl md:text-2xl lg:text-3xl font-black text-primary-600">{$t('common.chf')} {item.AskingPrice.toFixed(2)}</span>
            <span class={`badge font-semibold capitalize 
              ${item.Condition === 'new' || item.Condition === 'like_new' ? 'badge-success' : 
              item.Condition === 'good' ? 'bg-emerald-100 text-emerald-800 border-emerald-200' : 'bg-orange-100 text-orange-800 border-orange-200'}`}>
              {$t(`items.condition.${item.Condition}`)}
            </span>
          </div>
        </div>
      </a>
    {/each}
  </div>
{/if}

