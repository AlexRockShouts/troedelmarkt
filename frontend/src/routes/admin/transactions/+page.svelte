<script lang="ts">
	import { onMount } from 'svelte';
	import { adminApi, type Transaction } from '$lib/api/admin.js';

	let transactions: Transaction[] = [];
	let loading = true;
	let statusFilter = '';
	let resolveModal: { tx: Transaction; status: string; note: string } | null = null;
	let saving = false;

	const statuses = ['', 'pending_payment', 'paid', 'shipped', 'delivered', 'disputed', 'completed', 'refunded', 'cancelled'];

	async function load() {
		loading = true;
		try {
			const res = await adminApi.transactions({ status: statusFilter || undefined });
			transactions = res.transactions ?? [];
		} finally {
			loading = false;
		}
	}

	onMount(load);

	async function resolve() {
		if (!resolveModal) return;
		saving = true;
		try {
			await adminApi.resolveTransaction(resolveModal.tx.id, resolveModal.status, resolveModal.note);
			resolveModal = null;
			await load();
		} finally {
			saving = false;
		}
	}

	function fmt(n: number) {
		return new Intl.NumberFormat('de-CH', { style: 'currency', currency: 'CHF' }).format(n);
	}

	const statusColors: Record<string, string> = {
		completed: '#16a34a', disputed: '#dc2626', pending_payment: '#d97706',
		paid: '#2563eb', shipped: '#7c3aed', refunded: '#6b7280', cancelled: '#6b7280'
	};
</script>

<svelte:head><title>Transactions — Admin</title></svelte:head>

<div class="header">
	<h1>Transactions</h1>
	<select bind:value={statusFilter} on:change={load}>
		{#each statuses as s}
			<option value={s}>{s === '' ? 'All statuses' : s}</option>
		{/each}
	</select>
</div>

{#if loading}
	<p>Loading…</p>
{:else}
	<table>
		<thead>
			<tr>
				<th>Item</th><th>Buyer</th><th>Seller</th>
				<th>Amount</th><th>Fee</th><th>Status</th><th>Date</th><th></th>
			</tr>
		</thead>
		<tbody>
			{#each transactions as tx}
				<tr>
					<td>{tx.item_title}</td>
					<td>{tx.buyer_email}</td>
					<td>{tx.seller_email}</td>
					<td>{fmt(tx.final_price)}</td>
					<td>{fmt(tx.platform_fee)}</td>
					<td>
						<span class="badge" style="background:{statusColors[tx.status] ?? '#6b7280'}">
							{tx.status}
						</span>
					</td>
					<td>{new Date(tx.created_at).toLocaleDateString('de-CH')}</td>
					<td>
						{#if tx.status === 'disputed'}
							<button class="resolve-btn" on:click={() => resolveModal = { tx, status: 'completed', note: '' }}>
								Resolve
							</button>
						{/if}
					</td>
				</tr>
			{/each}
			{#if transactions.length === 0}
				<tr><td colspan="8" class="empty">No transactions found.</td></tr>
			{/if}
		</tbody>
	</table>
{/if}

{#if resolveModal}
	<div class="overlay" on:click|self={() => resolveModal = null} role="dialog" aria-modal="true">
		<div class="modal">
			<h2>Resolve: {resolveModal.tx.item_title}</h2>
			<p>Buyer: {resolveModal.tx.buyer_email} · Seller: {resolveModal.tx.seller_email}</p>
			<p>Amount: {fmt(resolveModal.tx.final_price)}</p>

			<label>
				New status
				<select bind:value={resolveModal.status}>
					<option value="completed">completed — release payment to seller</option>
					<option value="refunded">refunded — return payment to buyer</option>
					<option value="cancelled">cancelled</option>
				</select>
			</label>
			<label>
				Admin note
				<textarea bind:value={resolveModal.note} rows="3" placeholder="Reason for resolution…"></textarea>
			</label>
			<div class="modal-actions">
				<button on:click={() => resolveModal = null}>Cancel</button>
				<button class="primary" on:click={resolve} disabled={saving}>
					{saving ? 'Saving…' : 'Confirm'}
				</button>
			</div>
		</div>
	</div>
{/if}

<style>
	.header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 1.5rem; }
	h1 { margin: 0; font-size: 1.5rem; }
	select { padding: .5rem .75rem; border: 1px solid #ddd; border-radius: 6px; }
	table { width: 100%; border-collapse: collapse; background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px #0001; }
	th { text-align: left; padding: .75rem 1rem; background: #f1f5f9; font-size: .8rem; color: #64748b; text-transform: uppercase; letter-spacing: .05em; }
	td { padding: .75rem 1rem; border-top: 1px solid #f1f5f9; font-size: .875rem; }
	.empty { text-align: center; color: #94a3b8; padding: 2rem; }
	.badge { display: inline-block; color: white; padding: .2rem .5rem; border-radius: 4px; font-size: .75rem; font-weight: 600; }
	.resolve-btn { padding: .3rem .7rem; background: #dc2626; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: .8rem; }
	.resolve-btn:hover { background: #b91c1c; }
	.overlay { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
	.modal { background: white; border-radius: 10px; padding: 1.75rem; width: 480px; max-width: 95vw; }
	.modal h2 { margin: 0 0 .75rem; }
	.modal p { margin: .25rem 0; font-size: .875rem; color: #64748b; }
	.modal label { display: flex; flex-direction: column; gap: .4rem; margin: 1rem 0; font-size: .9rem; font-weight: 500; }
	.modal select, .modal textarea { padding: .6rem .8rem; border: 1px solid #ddd; border-radius: 6px; font-size: .9rem; width: 100%; }
	.modal-actions { display: flex; gap: .75rem; justify-content: flex-end; margin-top: 1.25rem; }
	.modal-actions button { padding: .6rem 1.25rem; border-radius: 6px; cursor: pointer; font-size: .9rem; border: 1px solid #ddd; background: white; }
	.modal-actions .primary { background: #4f46e5; color: white; border-color: #4f46e5; }
	.modal-actions .primary:hover { background: #4338ca; }
	.modal-actions .primary:disabled { opacity: .6; cursor: not-allowed; }
</style>
