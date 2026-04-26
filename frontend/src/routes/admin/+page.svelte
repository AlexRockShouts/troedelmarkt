<script lang="ts">
	import { onMount } from 'svelte';
	import { adminApi, type DashboardStats, type Transaction } from '$lib/api/admin.js';

	let stats: DashboardStats | null = null;
	let recent: Transaction[] = [];
	let loading = true;
	let error = '';

	onMount(async () => {
		try {
			const [s, tx] = await Promise.all([
				adminApi.dashboard(),
				adminApi.transactions({ page: 1 })
			]);
			stats = s;
			recent = tx.transactions?.slice(0, 10) ?? [];
		} catch {
			error = 'Failed to load dashboard.';
		} finally {
			loading = false;
		}
	});

	function fmt(n: number) {
		return new Intl.NumberFormat('de-CH', { style: 'currency', currency: 'CHF' }).format(n);
	}

	const statusColors: Record<string, string> = {
		completed: '#16a34a', disputed: '#dc2626', pending_payment: '#d97706',
		paid: '#2563eb', shipped: '#7c3aed', refunded: '#6b7280', cancelled: '#6b7280'
	};
</script>

<svelte:head><title>Dashboard — Admin</title></svelte:head>

<h1>Dashboard</h1>

{#if loading}
	<p>Loading…</p>
{:else if error}
	<p class="error">{error}</p>
{:else if stats}
	<div class="cards">
		<div class="card">
			<div class="label">Total Transactions</div>
			<div class="value">{stats.total_transactions}</div>
		</div>
		<div class="card">
			<div class="label">Completed this month</div>
			<div class="value">{stats.completed_this_month}</div>
		</div>
		<div class="card highlight">
			<div class="label">Total Volume</div>
			<div class="value">{fmt(stats.total_volume_chf)}</div>
		</div>
		<div class="card highlight">
			<div class="label">Platform Fees Collected</div>
			<div class="value">{fmt(stats.platform_fees_chf)}</div>
		</div>
		<div class="card">
			<div class="label">Active Negotiations</div>
			<div class="value">{stats.active_negotiations}</div>
		</div>
		<div class="card {stats.open_disputes > 0 ? 'warn' : ''}">
			<div class="label">Open Disputes</div>
			<div class="value">{stats.open_disputes}</div>
		</div>
		<div class="card">
			<div class="label">Registered Users</div>
			<div class="value">{stats.registered_users}</div>
		</div>
	</div>

	<h2>Recent Transactions</h2>
	<table>
		<thead>
			<tr>
				<th>Item</th><th>Buyer</th><th>Seller</th>
				<th>Amount</th><th>Fee</th><th>Status</th><th>Date</th>
			</tr>
		</thead>
		<tbody>
			{#each recent as tx}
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
				</tr>
			{/each}
		</tbody>
	</table>
	<p><a href="/admin/transactions">View all transactions →</a></p>
{/if}

<style>
	h1 { margin: 0 0 1.5rem; font-size: 1.5rem; }
	h2 { margin: 2rem 0 1rem; font-size: 1.1rem; }
	.cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: 1rem; margin-bottom: 2rem; }
	.card { background: white; border-radius: 8px; padding: 1.25rem; box-shadow: 0 1px 3px #0001; }
	.card.highlight { border-top: 3px solid #6366f1; }
	.card.warn { border-top: 3px solid #dc2626; }
	.label { font-size: .8rem; color: #64748b; margin-bottom: .4rem; }
	.value { font-size: 1.5rem; font-weight: 700; color: #1e293b; }
	table { width: 100%; border-collapse: collapse; background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px #0001; }
	th { text-align: left; padding: .75rem 1rem; background: #f1f5f9; font-size: .8rem; color: #64748b; text-transform: uppercase; letter-spacing: .05em; }
	td { padding: .75rem 1rem; border-top: 1px solid #f1f5f9; font-size: .875rem; }
	.badge { display: inline-block; color: white; padding: .2rem .5rem; border-radius: 4px; font-size: .75rem; font-weight: 600; }
	.error { color: #dc2626; }
	a { color: #6366f1; }
</style>
