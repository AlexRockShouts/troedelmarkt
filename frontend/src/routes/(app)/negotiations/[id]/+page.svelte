<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import { negotiationsApi, type Negotiation } from '$lib/api/negotiations.js';
	import { user } from '$lib/stores/auth.js';

	let negotiation: Negotiation | null = null;
	let loading = true;
	let error = '';

	let action: 'accept' | 'reject' | 'counter' = 'counter';
	let counterPrice = 0;
	let message = '';
	let submitting = false;

	$: id = $page.params.id as string;
	$: role = negotiation && $user
		? ($user.id === negotiation.buyer_id ? 'buyer' : 'seller')
		: null;
	$: needsAction = negotiation && (
		(role === 'buyer' && negotiation.status === 'awaiting_buyer_decision') ||
		(role === 'seller' && negotiation.status === 'awaiting_seller_decision')
	);

	function senderLabel(t: string): string {
		switch (t) {
			case 'buyer_agent': return '🤖 Buyer agent';
			case 'seller_agent': return '🤖 Seller agent';
			case 'buyer_human': return '👤 Buyer';
			case 'seller_human': return '👤 Seller';
			case 'system': return '⚙️ System';
			default: return t;
		}
	}

	async function load() {
		loading = true;
		try {
			negotiation = await negotiationsApi.get(id);
			counterPrice = negotiation.current_price;
		} catch (e: unknown) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}

	async function submit() {
		if (!negotiation) return;
		submitting = true;
		error = '';
		try {
			await negotiationsApi.respond(negotiation.id, {
				action,
				price: action === 'counter' ? counterPrice : undefined,
				message
			});
			message = '';
			await load();
		} catch (e: unknown) {
			error = (e as Error).message;
		} finally {
			submitting = false;
		}
	}

	onMount(load);
</script>

<svelte:head><title>Negotiation — curiositytrove</title></svelte:head>

<a href="/negotiations" class="back">← All negotiations</a>

{#if loading}
	<p>Loading…</p>
{:else if error}
	<p class="error">{error}</p>
{:else if negotiation}
	<div class="header">
		<div>
			<h1>{negotiation.item_title}</h1>
			<p class="meta">
				<a href={`/items/${negotiation.item_id}`}>View item</a>
				· Round {negotiation.round}/{negotiation.max_rounds}
				· You're the {role}
			</p>
		</div>
		<div class="status status-{negotiation.status}">{negotiation.status.replace(/_/g, ' ')}</div>
	</div>

	<div class="thread">
		{#each negotiation.messages ?? [] as m}
			{@const mine = (role === 'buyer' && m.sender_type.startsWith('buyer')) || (role === 'seller' && m.sender_type.startsWith('seller'))}
			<div class="msg" class:mine>
				<div class="bubble">
					<div class="sender">{senderLabel(m.sender_type)}</div>
					<div class="body">{m.message}</div>
					{#if m.proposed_price}
						<div class="price">Proposed: <strong>CHF {m.proposed_price.toFixed(2)}</strong></div>
					{/if}
				</div>
				<time>{new Date(m.created_at).toLocaleString('de-CH')}</time>
			</div>
		{/each}
	</div>

	{#if needsAction}
		<form class="respond" on:submit|preventDefault={submit}>
			<h3>Your decision is needed</h3>
			<p class="hint">The agent reached the round limit. Choose how to proceed:</p>

			<div class="actions-radio">
				<label class:active={action === 'accept'}>
					<input type="radio" bind:group={action} value="accept" />
					<span>✅ Accept at CHF {negotiation.current_price.toFixed(2)}</span>
				</label>
				<label class:active={action === 'counter'}>
					<input type="radio" bind:group={action} value="counter" />
					<span>↔️ Counter</span>
				</label>
				<label class:active={action === 'reject'}>
					<input type="radio" bind:group={action} value="reject" />
					<span>❌ Reject</span>
				</label>
			</div>

			{#if action === 'counter'}
				<label class="field">
					<span>Counter-offer (CHF)</span>
					<input type="number" bind:value={counterPrice} min="0" step="0.01" required />
				</label>
			{/if}

			<label class="field">
				<span>Message</span>
				<textarea bind:value={message} rows="3" placeholder="Optional note to the other party…"></textarea>
			</label>

			<button type="submit" class="btn-primary" disabled={submitting}>
				{submitting ? 'Sending…' : 'Submit decision'}
			</button>
		</form>
	{:else if negotiation.status === 'accepted'}
		<div class="banner success">
			✅ Deal agreed at CHF {negotiation.final_price?.toFixed(2)}. A transaction has been created.
			<a href="/transactions" class="ml-4 underline">View transactions →</a>
		</div>
	{:else if negotiation.status === 'rejected' || negotiation.status === 'expired'}
		<div class="banner muted">No agreement was reached.</div>
	{/if}
{/if}

<style>
	.back { color: #4f46e5; text-decoration: none; font-size: .85rem; display: inline-block; margin-bottom: 1rem; }
	.error { color: #dc2626; }
	.header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 1.5rem; }
	h1 { margin: 0 0 .25rem; font-size: 1.4rem; }
	.meta { font-size: .85rem; color: #64748b; margin: 0; }
	.meta a { color: #4f46e5; }
	.status { padding: .25rem .75rem; border-radius: 6px; font-size: .75rem; text-transform: uppercase; font-weight: 600; background: #f1f5f9; color: #64748b; }
	.status-active { background: #fef3c7; color: #b45309; }
	.status-awaiting_buyer_decision, .status-awaiting_seller_decision { background: #fee2e2; color: #b91c1c; }
	.status-accepted { background: #dcfce7; color: #166534; }
	.status-rejected, .status-expired { background: #f1f5f9; color: #64748b; }
	.thread { display: flex; flex-direction: column; gap: 1rem; padding: 1.5rem; background: white; border-radius: 8px; box-shadow: 0 1px 2px #0001; margin-bottom: 1.5rem; }
	.msg { display: flex; flex-direction: column; max-width: 75%; }
	.msg.mine { align-self: flex-end; align-items: flex-end; }
	.bubble { background: #f1f5f9; padding: .75rem 1rem; border-radius: 12px; }
	.msg.mine .bubble { background: #4f46e5; color: white; }
	.sender { font-size: .75rem; opacity: .7; margin-bottom: .25rem; }
	.body { font-size: .9rem; line-height: 1.4; white-space: pre-wrap; }
	.price { font-size: .85rem; margin-top: .4rem; padding-top: .4rem; border-top: 1px solid rgba(0,0,0,.1); }
	.msg.mine .price { border-top-color: rgba(255,255,255,.2); }
	time { font-size: .7rem; color: #94a3b8; margin-top: .25rem; }
	.respond { background: white; padding: 1.5rem; border-radius: 8px; box-shadow: 0 1px 2px #0001; border-left: 3px solid #dc2626; display: flex; flex-direction: column; gap: 1rem; }
	.respond h3 { margin: 0; }
	.hint { color: #64748b; font-size: .85rem; margin: 0; }
	.actions-radio { display: flex; gap: .5rem; }
	.actions-radio label { flex: 1; padding: .75rem; border: 1px solid #e2e8f0; border-radius: 6px; cursor: pointer; text-align: center; font-size: .9rem; }
	.actions-radio label.active { background: #4f46e5; color: white; border-color: #4f46e5; }
	.actions-radio input { display: none; }
	.field { display: flex; flex-direction: column; gap: .3rem; font-size: .85rem; color: #475569; }
	.field span { font-weight: 600; color: #1e293b; }
	.field input, .field textarea { padding: .5rem .75rem; border: 1px solid #e2e8f0; border-radius: 6px; font-family: inherit; font-size: .9rem; }
	.btn-primary { padding: .6rem 1.5rem; background: #4f46e5; color: white; border: none; border-radius: 6px; cursor: pointer; font-weight: 600; align-self: flex-end; }
	.btn-primary:disabled { background: #94a3b8; }
	.banner { padding: 1rem 1.25rem; border-radius: 8px; }
	.banner.success { background: #dcfce7; color: #166534; }
	.banner.muted { background: #f1f5f9; color: #64748b; }
</style>
