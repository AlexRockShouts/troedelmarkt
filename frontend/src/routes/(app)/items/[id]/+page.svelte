<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
  import { itemsApi, type Item } from '$lib/api/items.js';
  import { user } from '$lib/stores/auth.js';
  import { t, locale } from '$lib/i18n';

  let item: Item | null = null;
  let loading = true;
  let error = '';
  let activeImage = 0;

  $: id = $page.params.id as string;
  $: isOwner = $user && item && $user.id === item.SellerID;

  async function load() {
    loading = true;
    try {
      item = await itemsApi.get(id, $locale ?? undefined);
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      loading = false;
    }
  }

	async function publish() {
		if (!item) return;
		await itemsApi.publish(item.ID);
		await load();
	}

  onMount(load);
  // Reload when language changes
  $: $locale, id, load();
</script>

<svelte:head><title>{item?.Title ?? 'Item'} — curiositytrove</title></svelte:head>

{#if loading}
  <div class="flex flex-col items-center justify-center py-12 text-center">
    <div class="w-12 h-12 bg-primary-100 rounded-xl flex items-center justify-center mb-4">
      <svg class="w-6 h-6 text-primary-600 animate-spin" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
    </div>
    <h2 class="text-xl font-bold text-gray-900 mb-2">{$t('item.loading')}</h2>
    <p class="text-gray-500">{$t('item.loading_message')}</p>
  </div>
{:else if error}
  <div class="bg-red-50 border border-red-200 rounded-xl p-6 text-center max-w-lg mx-auto">
    <div class="text-4xl mb-4">⚠️</div>
    <h2 class="text-xl font-bold text-red-900 mb-3">{$t('item.not_found')}</h2>
    <p class="text-base text-red-800 mb-6">{error}</p>
    <a href="/" class="btn-primary inline-flex items-center gap-2 px-6 py-2.5">
      <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7"></path>
      </svg>
      {$t('item.back_to_marketplace')}
    </a>
  </div>
{:else if item}
  <a href="/" class="inline-flex items-center gap-2 text-primary-600 hover:text-primary-700 font-medium mb-4 text-sm transition-colors group">
    <svg class="w-4 h-4 group-hover:-translate-x-1 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7"></path>
    </svg>
    {$t('item.back_to_listings')}
  </a>

  <div class="grid lg:grid-cols-[1.2fr_1fr] gap-6 items-start mb-12">
    <!-- Gallery -->
    <div class="order-2 lg:order-1">
      <div class="card-image h-64 lg:h-[20rem] rounded-xl overflow-hidden shadow-lg mb-3 group/item">
        {#if item.Images?.[activeImage]}
          <img src={item.Images[activeImage].url} alt={item.Title} class="w-full h-full object-cover group-hover/item:scale-102 transition-transform duration-500" />
        {:else}
          <div class="flex items-center justify-center h-full bg-gradient-to-br from-gray-100 to-gray-200 text-3xl text-gray-400">
            📦
          </div>
        {/if}
      </div>
      
      {#if item.Images && item.Images.length > 1}
        <div class="flex gap-2.5 overflow-x-auto pb-2 -mx-2 px-2 snap-x snap-mandatory scrollbar-hide">
          {#each item.Images as img, i (img.id)}
            <button 
              class="flex-shrink-0 w-16 h-16 rounded-lg overflow-hidden shadow-sm hover:shadow-md transition-all duration-200 hover:scale-102 snap-center border-2 border-transparent {i === activeImage ? 'border-primary-500 ring-2 ring-primary-200/50 shadow-primary-500/10' : 'hover:border-primary-200'} bg-white"
              on:click={() => activeImage = i}
            >
              <img src={img.url} alt="" class="w-full h-full object-cover" />
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <!-- Details -->
    <div class="lg:sticky lg:top-24 lg:max-h-screen lg:overflow-y-auto order-1 lg:order-2">
      <h1 class="text-2xl md:text-3xl lg:text-4xl font-black text-gray-900 mb-3 leading-tight">{item.Title}</h1>
      <p class="text-base text-gray-500 mb-6 capitalize flex items-center gap-2">
        {item.Category}
        {#if item.Subcategory} <span class="text-base">· {item.Subcategory}</span> {/if}
        <span class={`ml-3 px-2 py-0.5 rounded-md text-xs font-bold uppercase tracking-wide shadow-sm
          ${item.Status === 'draft' ? 'bg-gray-100 text-gray-700 border border-gray-200' : 
            item.Status === 'active' ? 'bg-emerald-100 text-emerald-800 border border-emerald-200' :
            item.Status === 'negotiating' ? 'bg-amber-100 text-amber-800 border border-amber-200' :
            'bg-blue-100 text-blue-800 border border-blue-200'}`}>
          {$t(`item.status.${item.Status}`)}
        </span>
      </p>

      <!-- Price -->
      <div class="bg-gradient-to-br from-primary-500 to-primary-600 text-white p-6 rounded-xl shadow-lg mb-8 hover:scale-105 transition-all duration-200">
        <div class="text-4xl lg:text-5xl font-black mb-3 drop-shadow-lg">{$t('common.chf')} {item.AskingPrice.toFixed(2)}</div>
        {#if item.PriceRangeMin > 0 || item.PriceRangeMax > 0}
          <div class="text-lg opacity-90 bg-white/20 backdrop-blur-sm px-4 py-2 rounded-xl inline-block">
            {$t('item.ai_market_estimate')}: {$t('common.chf')} {Math.floor(item.PriceRangeMin)}–{Math.floor(item.PriceRangeMax)}
          </div>
        {/if}
      </div>

      <!-- Description -->
      {#if item.Description}
        <div class="card p-8 mb-12">
          <h3 class="text-2xl font-bold text-gray-900 mb-6 flex items-center gap-3 pb-4 border-b-2 border-gray-100">
            <svg class="w-7 h-7 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v10a2 2 0 002 2h8a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"></path>
            </svg>
            {$t('item.description_header')}
          </h3>
          <p class="text-lg text-gray-700 leading-relaxed">{@html item.Description}</p>
        </div>
      {/if}

      <!-- AI Analysis -->
      {#if item.AIAnalysis}
        {@const a = item.AIAnalysis as any}
        <div class="card bg-gradient-to-br from-blue-50 to-indigo-50 border-primary-200 p-8 mb-12">
          <h3 class="text-2xl font-bold text-primary-800 mb-6 flex items-center gap-3 pb-4 border-b-2 border-primary-100">
            🤖 {$t('items.ai_analysis')}
          </h3>
          <dl class="grid grid-cols-1 gap-4 text-sm">
            {#if a.title}<div><dt class="font-semibold text-primary-700">{@html $t('item.suggested_title')}</dt><dd class="text-gray-700">{a.title}</dd></div>{/if}
            {#if a.description}<div><dt class="font-semibold text-primary-700">{@html $t('items.description')}</dt><dd class="text-gray-700">{a.description}</dd></div>{/if}
            {#if a.category}<div><dt class="font-semibold text-primary-700">{@html $t('item.category_label')}</dt><dd class="text-gray-700 capitalize">{a.category}{a.subcategory ? ` · ${a.subcategory}` : ''}</dd></div>{/if}
            {#if a.condition}<div><dt class="font-semibold text-primary-700">{@html $t('item.condition_label')}</dt><dd class="text-gray-700 capitalize">{typeof a.condition === 'string' ? a.condition.replace('_', ' ') : a.condition}</dd></div>{/if}
            {#if a.rarity_score}
              <div>
                <dt class="font-semibold text-primary-700">{$t('items.rarity')}</dt>
                <dd class="flex items-center gap-2">
                  <div class="w-20 bg-gray-200 rounded-full h-3 overflow-hidden">
                    <div class="bg-gradient-to-r from-emerald-500 to-green-600 h-full" style="width: {(a.rarity_score * 100).toFixed(0)}%"></div>
                  </div>
                  <span class="font-bold text-emerald-700">{(a.rarity_score * 100).toFixed(0)}%</span>
                </dd>
              </div>
            {/if}
            {#if a.asking_price || a.price_range_min}
              <div>
                <dt class="font-semibold text-primary-700">{$t('items.price_range')}</dt>
                <dd class="text-gray-700 font-medium">
                  {$t('common.chf')} {a.min_acceptable_price || a.price_range_min || 0} – {$t('common.chf')} {a.asking_price || a.price_range_max || 0}
                </dd>
              </div>
            {/if}
            {#if a.labels?.length || a.tags?.length}
              <div>
                <dt class="font-semibold text-primary-700">{$t('item.tags_header')}</dt>
                <dd class="flex flex-wrap gap-2 mt-1">
                  {#each (a.labels || a.tags || []) as label}
                    <span class="px-2 py-0.5 bg-primary-100 text-primary-700 text-xs rounded-full">{label}</span>
                  {/each}
                </dd>
              </div>
            {/if}
          </dl>
        </div>
      {:else if item.Images?.[activeImage]?.ai_description}
        <div class="card bg-gradient-to-br from-blue-50 to-indigo-50 border-primary-200 p-8 mb-12">
          <h3 class="text-2xl font-bold text-primary-800 mb-6 flex items-center gap-3 pb-4 border-b-2 border-primary-100">🤖 {$t('items.ai_analysis')}</h3>
          <p class="text-lg text-gray-700 leading-relaxed">{@html item.Images[activeImage].ai_description}</p>
        </div>
      {/if}

      <!-- Per-image AI analysis -->
      {#if item.Images?.[activeImage]?.ai_analysis}
        {@const imgAnalysis = item.Images[activeImage].ai_analysis as any}
        {#if imgAnalysis.tags?.length || imgAnalysis.rarity_score}
          <div class="card p-6 mb-8 bg-gray-50 border-gray-100">
            <h3 class="text-sm font-semibold text-gray-500 uppercase tracking-wide mb-3">{$t('item.image_ai_analysis')}</h3>
            <div class="grid grid-cols-2 gap-3 text-sm">
              {#if imgAnalysis.condition}<div><span class="text-gray-500">{$t('item.condition_label')}: </span><span class="font-medium capitalize">{String(imgAnalysis.condition).replace('_', ' ')}</span></div>{/if}
              {#if imgAnalysis.rarity_score}<div><span class="text-gray-500">{$t('item.rarity_label')}: </span><span class="font-medium">{(imgAnalysis.rarity_score * 100).toFixed(0)}%</span></div>{/if}
              {#if imgAnalysis.price_range_min}<div><span class="text-gray-500">{$t('item.price_range_label')}: </span><span class="font-medium">{$t('common.chf')} {imgAnalysis.price_range_min}–{imgAnalysis.price_range_max}</span></div>{/if}
            </div>
            {#if imgAnalysis.tags?.length}
              <div class="flex flex-wrap gap-1 mt-3">
                {#each imgAnalysis.tags as tag}<span class="px-2 py-0.5 bg-white border text-xs rounded-full text-gray-600">{tag}</span>{/each}
              </div>
            {/if}
          </div>
        {/if}
      {/if}

      <!-- Tags -->
      {#if item.AITags?.length}
        <div class="card p-8 mb-12">
          <h3 class="text-2xl font-bold text-gray-900 mb-8 flex items-center gap-3 pb-4 border-b-2 border-gray-100">
            <svg class="w-7 h-7 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z"></path>
            </svg>
            {$t('item.tags_header')}
          </h3>
          <div class="flex flex-wrap gap-3">
            {#each item.AITags.slice(0,8) as tag}
              <span class="badge bg-primary-100 text-primary-800 hover:bg-primary-200 transition-colors px-4 py-2 text-base">{tag}</span>
            {/each}
            {#if item.AITags.length > 8}
              <span class="text-sm text-gray-500">{$t('item.more_tags', { values: { n: item.AITags.length - 8 } })}</span>
            {/if}
          </div>
        </div>
      {/if}

      <!-- Meta -->
      <div class="card p-8 mb-16">
        <h3 class="text-2xl font-bold text-gray-900 mb-8 flex items-center gap-3 pb-4 border-b-2 border-gray-100">
          <svg class="w-7 h-7 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"></path>
          </svg>
            {$t('item.details_header')}
        </h3>
        <dl class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-1 gap-y-4 gap-x-8 text-sm">
          <div>
            <dt class="font-semibold text-gray-900 mb-1">{$t('item.condition_label')}</dt>
            <dd>
              <span class={`badge px-4 py-2 text-base font-semibold capitalize inline-flex items-center gap-2
                ${item.Condition === 'new' || item.Condition === 'like_new' ? 'badge-success' :
                item.Condition === 'good' ? 'bg-emerald-100 text-emerald-800 border-emerald-200' :
                item.Condition === 'fair' ? 'bg-amber-100 text-amber-800 border-amber-200' :
                'bg-red-100 text-red-800 border-red-200'}`}>
                {item.Condition.replace('_', ' ')}
              </span>
            </dd>
          </div>
          <div>
            <dt class="font-semibold text-gray-900 mb-1">{$t('item.seller')}</dt>
            <dd class="text-gray-900 font-medium">{item.SellerEmail}</dd>
          </div>
          {#if item.RarityScore > 0}
            <div>
              <dt class="font-semibold text-gray-900 mb-1">{$t('item.rarity_score')}</dt>
              <dd class="flex items-center gap-2">
                <div class="w-20 bg-gray-200 rounded-full h-3 overflow-hidden">
                  <div class="bg-gradient-to-r from-emerald-500 to-green-600 h-full" style="width: {(item.RarityScore * 100).toFixed(0)}%"></div>
                </div>
                <span class="font-bold text-lg text-emerald-700">{(item.RarityScore * 100).toFixed(0)}%</span>
              </div>
          {/if}
        </dl>
      </div>

      <!-- Actions -->
      {#if isOwner}
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-20">
          {#if item.Status === 'draft'}
            <button class="btn-primary text-xl py-8 h-24" on:click={publish}>
              <svg class="w-8 h-8 mb-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path>
              </svg>
              {$t('item.publish_listing')}
            </button>
          {/if}
          <a href="/sell" class="btn-secondary text-xl py-8 h-24 flex items-center justify-center gap-3 group">
            <svg class="w-8 h-8 group-hover:translate-x-1 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6"></path>
            </svg>
            {$t('item.manage_items')}
          </a>
        </div>
      {:else if item.Status === 'active'}
        <div class="bg-gradient-to-r from-emerald-50 to-blue-50 border-4 border-dashed border-emerald-200 rounded-3xl p-12 text-center mb-20">
          <div class="text-6xl mb-8">🤖</div>
          <h3 class="text-3xl font-bold text-gray-900 mb-6">{$t('item.ready_to_negotiate')}</h3>
          <p class="text-xl text-gray-700 mb-12 max-w-lg mx-auto leading-relaxed">{$t('item.agent_setup_text')}</p>
          <div class="flex flex-col sm:flex-row gap-4 justify-center">
            <a href="/buy" class="btn-primary px-12 py-4 text-xl">{$t('item.setup_agent')}</a>
            <a href="/preferences" class="btn-secondary px-12 py-4 text-xl">{$t('item.preferences')}</a>
          </div>
        </div>
      {/if}
    </div>
  </div>
{/if}
