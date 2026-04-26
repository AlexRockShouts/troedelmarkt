<script lang="ts">
	import { onMount } from 'svelte';
	import { negotiationsApi, type BuyerPreference, type BuyIntentSuggestion } from '$lib/api/negotiations.js';
	import { t } from '$lib/i18n/index.js';

	const categories = ['Electronics', 'Clothing', 'Furniture', 'Books', 'Sports', 'Toys', 'Art', 'Jewelry', 'Vehicles', 'Other'];
	const strategies = [
		{ value: 'bargain', key: 'agent.buying.strategy.bargain' },
		{ value: 'fair', key: 'agent.buying.strategy.fair' },
		{ value: 'quick', key: 'agent.buying.strategy.quick' }
	];

	let preferences: BuyerPreference[] = [];
	let loading = true;
	let editing: BuyerPreference | null = null;
	let saving = false;
	let error = '';

	// Chat state
	type ChatMsg = { role: 'user' | 'assistant'; text: string };
	let chatMessages: ChatMsg[] = [];
	let chatInput = '';
	let chatSending = false;

	function blank(): BuyerPreference {
		return { categories: [], keywords: [], max_price: 0, auto_negotiate: true, max_negotiation_rounds: 5, is_active: true, strategy: 'fair' };
	}

	async function load() {
		loading = true;
		try {
			const res = await negotiationsApi.listPreferences();
			preferences = res.preferences ?? [];
		} finally {
			loading = false;
		}
	}

	function startNew() { editing = blank(); }
	function startEdit(p: BuyerPreference) { editing = { ...p, categories: [...p.categories], keywords: [...p.keywords] }; }
	function cancel() { editing = null; error = ''; }

	function toggleCategory(c: string) {
		if (!editing) return;
		const idx = editing.categories.indexOf(c);
		if (idx >= 0) editing.categories.splice(idx, 1);
		else editing.categories.push(c);
		editing = editing;
	}

	let kwInput = '';
	function addKeyword() {
		if (!editing || !kwInput.trim()) return;
		editing.keywords = [...editing.keywords, kwInput.trim()];
		kwInput = '';
	}
	function removeKeyword(i: number) {
		if (!editing) return;
		editing.keywords.splice(i, 1);
		editing = editing;
	}

	async function save() {
		if (!editing) return;
		saving = true;
		error = '';
		try {
			if (editing.id) {
				await negotiationsApi.updatePreference(editing.id, editing);
			} else {
				await negotiationsApi.createPreference(editing);
			}
			editing = null;
			await load();
		} catch (e: unknown) {
			error = (e as Error).message;
		} finally {
			saving = false;
		}
	}

	async function remove(p: BuyerPreference) {
		if (!p.id) return;
		if (!confirm('Delete this buying agent?')) return;
		await negotiationsApi.deletePreference(p.id);
		await load();
	}

	onMount(load);

	async function sendChatMessage() {
		const msg = chatInput.trim();
		if (!msg) return;
		chatMessages = [...chatMessages, { role: 'user', text: msg }];
		chatInput = '';
		chatSending = true;
		try {
			const result = await negotiationsApi.refineIntent(msg);
			if (!editing) editing = blank();
			editing.categories = result.categories || editing.categories;
			editing.keywords = result.keywords || editing.keywords;
			if (result.max_price > 0) editing.max_price = result.max_price;
			if (result.strategy) editing.strategy = result.strategy;
			if (result.max_negotiation_rounds) editing.max_negotiation_rounds = result.max_negotiation_rounds;
			editing = editing; // trigger reactivity
			chatMessages = [...chatMessages, { role: 'assistant', text: result.suggestion_text }];
		} catch (e: unknown) {
			chatMessages = [...chatMessages, { role: 'assistant', text: 'Sorry, something went wrong: ' + (e as Error).message }];
		} finally {
			chatSending = false;
		}
	}
</script>

<svelte:head><title>{$t('agent.buying.title')} — {$t('app.name')}</title></svelte:head>

<div class="header">
	<div>
		<h1>{$t('agent.buying.title')}</h1>
		<p class="hint">{$t('agent.buying.desc')}</p>
	</div>
	{#if !editing}
		<button class="btn-primary" on:click={startNew}>{$t('agent.buying.new')}</button>
	{/if}
</div>

{#if error}<div class="error">{error}</div>{/if}

<div class="grid grid-cols-1 lg:grid-cols-[1fr_320px] gap-6 items-start">

<!-- LEFT: Main content -->
<div>

{#if editing}
	<form class="form" on:submit|preventDefault={save}>
		<h2>{editing.id ? $t('agent.buying.edit') : $t('agent.buying.new_title')}</h2>

		<label>
			<span>{$t('agent.buyer.categories')}</span>
			<div class="chips">
				{#each categories as c}
					<button type="button" class="chip" class:active={editing.categories.includes(c)} on:click={() => toggleCategory(c)}>
						{c}
					</button>
				{/each}
			</div>
		</label>

		<label>
			<span>{$t('agent.buying.keywords_hint')}</span>
			<div class="kw-input">
				<input bind:value={kwInput} on:keydown={(e) => e.key === 'Enter' && (e.preventDefault(), addKeyword())} placeholder={$t('agent.buying.keywords_placeholder')} />
				<button type="button" on:click={addKeyword}>{$t('agent.buying.add')}</button>
			</div>
			<div class="chips">
				{#each editing.keywords as k, i}
					<button type="button" class="chip active" on:click={() => removeKeyword(i)}>{k} ×</button>
				{/each}
			</div>
		</label>

		<div class="row">
			<label>
				<span>{$t('agent.buying.max_budget')}</span>
				<input type="number" bind:value={editing.max_price} min="0" step="0.01" />
			</label>
			<label>
				<span>{$t('agent.buying.max_rounds')}</span>
				<input type="number" bind:value={editing.max_negotiation_rounds} min="1" max="10" />
			</label>
		</div>

		<label>
			<span>{$t('agent.buying.strategy')}</span>
			<select bind:value={editing.strategy} class="form select">
				{#each strategies as s}
					<option value={s.value}>{$t(s.key)}</option>
				{/each}
			</select>
		</label>

		<label class="check">
			<input type="checkbox" bind:checked={editing.auto_negotiate} />
			<span>{$t('agent.buyer.auto_negotiate')}</span>
		</label>

		<label class="check">
			<input type="checkbox" bind:checked={editing.is_active} />
			<span>{$t('agent.buyer.active')}</span>
		</label>

		<div class="actions">
			<button type="button" class="btn-secondary" on:click={cancel}>{$t('common.cancel')}</button>
			<button type="submit" class="btn-primary" disabled={saving}>
				{saving ? $t('common.loading') : $t('agent.buying.edit')}
			</button>
		</div>
	</form>
{:else if loading}
	<p>{$t('common.loading')}</p>
{:else if preferences.length === 0}
	<div class="empty">
		<p>{$t('agent.buying.no_agents')}</p>
		<button class="btn-primary" on:click={startNew}>{$t('agent.buying.create_first')}</button>
	</div>
{:else}
	<div class="list">
		{#each preferences as p}
			<div class="pref-card" class:inactive={!p.is_active}>
				<div class="pref-head">
					<div>
						<div class="pref-title">
							{p.categories.length > 0 ? p.categories.join(', ') : $t('agent.buying.any_category')}
						</div>
						<div class="pref-meta">
							{#if p.max_price}{$t('common.chf')} {p.max_price.toFixed(0)}{:else}{$t('agent.buying.no_price_limit')}{/if}
							· {p.max_negotiation_rounds} rounds
							· {p.auto_negotiate ? $t('agent.buying.auto') : $t('agent.buying.manual')}
							· {p.strategy === 'bargain' ? $t('agent.buying.strategy.bargain') : p.strategy === 'quick' ? $t('agent.buying.strategy.quick') : $t('agent.buying.strategy.fair')}
							· {p.is_active ? $t('common.active') : $t('common.paused')}
						</div>
					</div>
					<div class="pref-actions">
						<button class="btn-small" on:click={() => startEdit(p)}>{$t('common.edit')}</button>
						<button class="btn-small danger" on:click={() => remove(p)}>{$t('common.delete')}</button>
					</div>
				</div>
				{#if p.keywords.length > 0}
					<div class="chips">
						{#each p.keywords as k}<span class="chip">{k}</span>{/each}
					</div>
				{/if}
			</div>
		{/each}
	</div>
{/if}

</div>
<!-- END LEFT -->

<!-- RIGHT: AI chat panel -->
<div class="bg-white rounded-xl shadow-sm border flex flex-col h-[600px] lg:sticky lg:top-24">
  <div class="p-4 border-b border-gray-100 flex items-center gap-2">
    <span class="text-lg">🤖</span>
    <span class="font-semibold text-gray-900 text-sm">{$t('agent.buying.advisor_title')}</span>
  </div>
  <div class="flex-1 overflow-y-auto p-4 space-y-3">
    {#if chatMessages.length === 0}
      <div class="text-center text-gray-400 text-sm py-8">
        <p>{$t('agent.buying.advisor_hint')}</p>
        <p class="mt-2 text-xs"><em>{$t('agent.buying.advisor_example')}</em></p>
      </div>
    {:else}
      {#each chatMessages as msg}
        <div class="flex {msg.role === 'user' ? 'justify-end' : ''}">
          <div class="max-w-[85%] rounded-xl px-3 py-2 text-sm {msg.role === 'user' ? 'bg-primary-600 text-white rounded-br-sm' : 'bg-gray-100 text-gray-800 rounded-bl-sm'}">
            {msg.text}
          </div>
        </div>
      {/each}
    {/if}
    {#if chatSending}
      <div class="flex justify-start">
        <div class="bg-gray-100 rounded-xl px-3 py-2 text-sm text-gray-400 animate-pulse">{$t('agent.buying.thinking')}</div>
      </div>
    {/if}
  </div>
  <form on:submit|preventDefault={sendChatMessage} class="p-3 border-t border-gray-100 flex gap-2">
    <input
      bind:value={chatInput}
      placeholder={$t('agent.buying.input_placeholder')}
      class="flex-1 px-3 py-2 text-sm border border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
      disabled={chatSending}
    />
    <button type="submit" disabled={chatSending || !chatInput.trim()} class="px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-lg hover:bg-primary-700 disabled:opacity-50 transition-colors">
      {$t('agent.buying.send')}
    </button>
  </form>
</div>
<!-- END RIGHT -->

</div>

<style>
	.header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 1.5rem; gap: 1rem; }
	h1 { margin: 0 0 .25rem; font-size: 1.5rem; }
	.hint { color: #64748b; font-size: .9rem; margin: 0; max-width: 480px; }
	.error { padding: .75rem 1rem; background: #fef2f2; color: #dc2626; border-radius: 6px; margin-bottom: 1rem; }
	.form { background: white; padding: 1.5rem; border-radius: 8px; box-shadow: 0 1px 3px #0001; display: flex; flex-direction: column; gap: 1.25rem; max-width: 720px; }
	.form h2 { margin: 0 0 .25rem; font-size: 1.2rem; }
	.form label { display: flex; flex-direction: column; gap: .4rem; font-size: .85rem; color: #475569; }
	.form label > span { font-weight: 600; color: #1e293b; }
	.form input, .form select { padding: .5rem .75rem; border: 1px solid #e2e8f0; border-radius: 6px; font-size: .9rem; font-family: inherit; }
	.row { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }
	.check { flex-direction: row !important; align-items: center; gap: .5rem !important; }
	.check input { width: 18px; height: 18px; }
	.chips { display: flex; flex-wrap: wrap; gap: .35rem; }
	.chip { padding: .3rem .65rem; background: #f1f5f9; border: 1px solid transparent; border-radius: 14px; font-size: .8rem; color: #475569; cursor: pointer; }
	.chip.active { background: #4f46e5; color: white; }
	.kw-input { display: flex; gap: .5rem; }
	.kw-input input { flex: 1; }
	.kw-input button { padding: .5rem 1rem; background: white; border: 1px solid #e2e8f0; border-radius: 6px; cursor: pointer; }
	.actions { display: flex; gap: .5rem; justify-content: flex-end; }
	.btn-primary { padding: .55rem 1.25rem; background: #4f46e5; color: white; border: none; border-radius: 6px; cursor: pointer; font-weight: 600; font-size: .9rem; }
	.btn-primary:hover { background: #4338ca; }
	.btn-primary:disabled { background: #94a3b8; }
	.btn-secondary { padding: .55rem 1.25rem; background: white; border: 1px solid #e2e8f0; border-radius: 6px; cursor: pointer; font-size: .9rem; }
	.empty { text-align: center; padding: 3rem 1rem; color: #64748b; }
	.empty p { margin-bottom: 1rem; }
	.list { display: flex; flex-direction: column; gap: .75rem; }
	.pref-card { background: white; padding: 1.25rem; border-radius: 8px; box-shadow: 0 1px 2px #0001; }
	.pref-card.inactive { opacity: .6; }
	.pref-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 1rem; margin-bottom: .75rem; }
	.pref-title { font-weight: 600; color: #1e293b; }
	.pref-meta { font-size: .8rem; color: #64748b; margin-top: .25rem; }
	.pref-actions { display: flex; gap: .35rem; }
	.btn-small { padding: .35rem .75rem; background: white; border: 1px solid #e2e8f0; border-radius: 4px; cursor: pointer; font-size: .8rem; color: #475569; }
	.btn-small:hover { background: #f8fafc; }
	.btn-small.danger { color: #dc2626; border-color: #fee2e2; }
	.btn-small.danger:hover { background: #fef2f2; }
</style>
