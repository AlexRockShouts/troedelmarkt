<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import { transactionsApi, type Transaction, type ShippingMethod } from '$lib/api/transactions.js';
	import { user } from '$lib/stores/auth.js';

	let tx: Transaction | null = null;
	let loading = true;
	let error = '';
	let paying = false;
	let shipping = false;
	let methods: ShippingMethod[] = [];
	let methodsCarrier = '';

	let ship = {
		name: '',
		address: '',
		city: '',
		postal_code: '',
		country: 'CH',
		email: '',
		weight: '1.000',
		shipment_id: 0
	};
	let selectedMethodId = '';

	$: weightGrams = Math.round((parseFloat(ship.weight) || 1) * 1000);

	$: id = $page.params.id as string;
	$: role = tx && $user ? ($user.id === tx.buyer_id ? 'buyer' : 'seller') : null;

	async function load() {
		loading = true;
		try {
			tx = await transactionsApi.get(id);
		} catch (e: unknown) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}

	async function loadMethods() {
		try {
			const res = await transactionsApi.shippingMethods({
				from: 'CH',
				to: ship.country || 'CH',
				to_zip: ship.postal_code || undefined,
				weight: weightGrams
			});
			methods = res.methods ?? [];
			methodsCarrier = res.carrier;
		} catch (e) {
			methods = [];
			methodsCarrier = '';
			console.warn('shipping methods failed', e);
		}
	}

	async function pay() {
		if (!tx) return;
		paying = true;
		error = '';
		try {
			const res = await transactionsApi.pay(tx.id);
			alert(`Payment intent created. In a full integration this would open Stripe checkout. Client secret: ${res.client_secret.slice(0, 20)}…`);
			await load();
		} catch (e: unknown) {
			error = (e as Error).message;
		} finally {
			paying = false;
		}
	}

	async function createLabel() {
		if (!tx) return;
		// Sendcloud needs a numeric shipment_id; Swiss Post selections aren't
		// label-capable through the Product API, so we don't allow that path.
		if (methodsCarrier !== 'sendcloud' || !ship.shipment_id) {
			error = 'Automatic label generation is currently only available via Sendcloud. For Swiss Post, please frank manually using your Post account and update the tracking number afterwards.';
			return;
		}
		shipping = true;
		error = '';
		try {
			await transactionsApi.ship(tx.id, ship);
			await load();
		} catch (e: unknown) {
			error = (e as Error).message;
		} finally {
			shipping = false;
		}
	}

	onMount(async () => {
		await load();
		if (role === 'seller' && tx?.status === 'paid') await loadMethods();
	});
</script>

<svelte:head><title>Transaction — curiositytrove</title></svelte:head>

<a href="/transactions" class="back">← All transactions</a>

{#if loading}
	<p>Loading…</p>
{:else if error && !tx}
	<p class="error">{error}</p>
{:else if tx}
	<div class="header">
		<h1>{tx.item_title}</h1>
		<span class="status status-{tx.status}">{tx.status.replace(/_/g, ' ')}</span>
	</div>

	{#if error}<div class="banner err">{error}</div>{/if}

	<div class="layout">
		<div class="main">
			<section class="breakdown">
				<h3>Price breakdown</h3>
				<div class="line"><span>Final price</span><span>CHF {tx.final_price.toFixed(2)}</span></div>
				<div class="line"><span>Shipping</span><span>CHF {tx.shipping_cost.toFixed(2)}</span></div>
				{#if role === 'buyer'}
					<div class="line total"><span>You pay</span><span>CHF {tx.total_buyer_amount.toFixed(2)}</span></div>
				{:else}
					<div class="line"><span>Platform fee ({(tx.platform_fee_rate * 100).toFixed(2)}%)</span><span>− CHF {tx.platform_fee.toFixed(2)}</span></div>
					<div class="line total"><span>Your payout</span><span>CHF {tx.seller_payout.toFixed(2)}</span></div>
				{/if}
			</section>

			{#if role === 'buyer' && tx.status === 'pending_payment'}
				<section class="action">
					<h3>Complete payment</h3>
					<p>Click below to pay CHF {tx.total_buyer_amount.toFixed(2)} via Stripe.</p>
					<button class="btn-primary" on:click={pay} disabled={paying}>
						{paying ? 'Creating payment…' : `Pay CHF ${tx.total_buyer_amount.toFixed(2)}`}
					</button>
				</section>
			{:else if role === 'seller' && tx.status === 'paid'}
				<section class="action">
					<h3>Create shipping label</h3>
					<p>The buyer has paid. Generate a Sendcloud label below.</p>
					<form on:submit|preventDefault={createLabel} class="ship-form">
						<div class="row">
							<label><span>Recipient name</span><input bind:value={ship.name} required /></label>
							<label><span>Email</span><input type="email" bind:value={ship.email} required /></label>
						</div>
						<label><span>Address</span><input bind:value={ship.address} required /></label>
						<div class="row">
							<label><span>City</span><input bind:value={ship.city} required /></label>
							<label>
								<span>Postal code</span>
								<input bind:value={ship.postal_code} on:blur={loadMethods} required />
							</label>
							<label>
								<span>Country</span>
								<input bind:value={ship.country} on:blur={loadMethods} maxlength="2" required />
							</label>
						</div>
						<div class="row">
							<label>
								<span>Weight (kg)</span>
								<input bind:value={ship.weight} on:blur={loadMethods} required />
							</label>
							<label>
								<span>Service</span>
								<select bind:value={selectedMethodId} on:change={(e) => {
									const m = methods.find(x => x.id === (e.target as HTMLSelectElement).value);
									ship.shipment_id = m && /^\d+$/.test(m.id) ? parseInt(m.id) : 0;
								}}>
									<option value="">Select…</option>
									{#each methods as m}
										<option value={m.id}>
											{m.carrier === 'swiss_post' ? '🇨🇭' : '📦'} {m.name} — CHF {m.price_chf.toFixed(2)}
											{m.delivery_days ? ` (${m.delivery_days}d)` : ''}
										</option>
									{/each}
								</select>
							</label>
						</div>
						{#if methodsCarrier === 'swiss_post'}
							<p class="info">Swiss Post selected — generate the franking label from your Post account using the service code, then update the tracking number here.</p>
						{:else if methodsCarrier === 'sendcloud'}
							<p class="info">Sendcloud will generate a PDF label automatically.</p>
						{/if}
						<button type="submit" class="btn-primary" disabled={shipping || !selectedMethodId}>
							{shipping ? 'Processing…' : (methodsCarrier === 'sendcloud' ? 'Generate label' : 'Confirm shipment')}
						</button>
					</form>
				</section>
			{:else if tx.tracking_number}
				<section class="action">
					<h3>Tracking</h3>
					<p><strong>Number:</strong> {tx.tracking_number}</p>
					{#if tx.tracking_url}<p><a href={tx.tracking_url} target="_blank" rel="noopener">Track shipment →</a></p>{/if}
					{#if role === 'seller' && tx.sendcloud_label_url}
						<p><a href={tx.sendcloud_label_url} target="_blank" rel="noopener">Download shipping label →</a></p>
					{/if}
				</section>
			{/if}
		</div>

		<aside>
			<section class="meta">
				<h3>Parties</h3>
				<div><strong>Buyer:</strong> {tx.buyer_email}</div>
				<div><strong>Seller:</strong> {tx.seller_email}</div>
				<div><strong>Item:</strong> <a href={`/items/${tx.item_id}`}>{tx.item_title}</a></div>
				<div><strong>Created:</strong> {new Date(tx.created_at).toLocaleString('de-CH')}</div>
			</section>

			{#if tx.notes}
				<section class="meta">
					<h3>Admin notes</h3>
					<p>{tx.notes}</p>
				</section>
			{/if}
		</aside>
	</div>
{/if}

<style>
	.back { color: #4f46e5; text-decoration: none; font-size: .85rem; display: inline-block; margin-bottom: 1rem; }
	.error { color: #dc2626; }
	.header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1.5rem; }
	h1 { margin: 0; font-size: 1.4rem; }
	.status { padding: .25rem .75rem; border-radius: 6px; font-size: .75rem; text-transform: uppercase; font-weight: 600; }
	.status-pending_payment { background: #fee2e2; color: #b91c1c; }
	.status-paid { background: #fef3c7; color: #b45309; }
	.status-shipped, .status-delivered, .status-completed { background: #dcfce7; color: #166534; }
	.banner.err { padding: .75rem 1rem; background: #fef2f2; color: #dc2626; border-radius: 6px; margin-bottom: 1rem; }
	.layout { display: grid; grid-template-columns: 2fr 1fr; gap: 1.5rem; }
	@media (max-width: 768px) { .layout { grid-template-columns: 1fr; } }
	.main { display: flex; flex-direction: column; gap: 1.25rem; }
	section { background: white; padding: 1.25rem; border-radius: 8px; box-shadow: 0 1px 2px #0001; }
	section h3 { margin: 0 0 .75rem; font-size: .85rem; text-transform: uppercase; color: #64748b; letter-spacing: .05em; }
	.line { display: flex; justify-content: space-between; padding: .35rem 0; font-size: .9rem; }
	.line.total { font-weight: 700; color: #1e293b; padding-top: .75rem; border-top: 1px solid #e2e8f0; margin-top: .5rem; }
	.btn-primary { padding: .65rem 1.5rem; background: #4f46e5; color: white; border: none; border-radius: 6px; cursor: pointer; font-weight: 600; font-size: .9rem; }
	.btn-primary:disabled { background: #94a3b8; cursor: not-allowed; }
	.btn-primary:hover:not(:disabled) { background: #4338ca; }
	.ship-form { display: flex; flex-direction: column; gap: .75rem; margin-top: 1rem; }
	.ship-form label { display: flex; flex-direction: column; gap: .25rem; font-size: .8rem; color: #475569; }
	.ship-form span { font-weight: 600; color: #1e293b; }
	.ship-form input, .ship-form select { padding: .45rem .65rem; border: 1px solid #e2e8f0; border-radius: 4px; font-size: .85rem; font-family: inherit; }
	.row { display: grid; grid-template-columns: repeat(auto-fit, minmax(120px, 1fr)); gap: .75rem; }
	.info { font-size: .8rem; color: #0369a1; background: #f0f9ff; padding: .5rem .75rem; border-radius: 4px; margin: 0; }
	.meta { font-size: .85rem; }
	.meta div { padding: .25rem 0; color: #475569; }
	.meta a { color: #4f46e5; }
	.action p { font-size: .9rem; color: #475569; margin: 0 0 1rem; }
</style>
