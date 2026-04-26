<script lang="ts">
	import { onMount } from 'svelte';
	import { transactionsApi, type Transaction } from '$lib/api/transactions.js';
	import { user } from '$lib/stores/auth.js';
	import { t } from '$lib/i18n/index.js';

	let transactions: Transaction[] = [];
	let loading = true;
	let error = '';

	const statusColors: Record<string, string> = {
		pending_payment: '#dc2626',
		paid:            '#d97706',
		processing:      '#d97706',
		shipped:         '#2563eb',
		delivered:       '#16a34a',
		completed:       '#16a34a',
		disputed:        '#dc2626',
		refunded:        '#94a3b8',
		cancelled:       '#94a3b8'
	};

	async function load() {
		loading = true;
		error = '';
		try {
			const res = await transactionsApi.listMine();
			transactions = res.transactions ?? [];
		} catch (e: unknown) {
			error = (e as Error).message || 'Failed to load';
		} finally {
			loading = false;
		}
	}

	function role(tx: Transaction): 'buyer' | 'seller' {
		return $user?.id === tx.buyer_id ? 'buyer' : 'seller';
	}

	function statusText(s: string): string {
		return ($t(`transaction.status.${s}`) as string) || s.replace(/_/g, ' ');
	}

	onMount(load);
</script>

<svelte:head><title>{$t('transaction.transactions')} — {$t('app.name')}</title></svelte:head>

<h1>{$t('transaction.transactions')}</h1>

{#if loading}
	<p>{$t('common.loading')}</p>
{:else if error}
	<div class="empty"><p style="color:#dc2626">{error}</p></div>
{:else if transactions.length === 0}
	<div class="empty"><p>{$t('transaction.no_transactions')}</p></div>
{:else}
	<table>
		<thead>
			<tr>
				<th>{$t('transaction.item')}</th><th>{$t('admin.role')}</th><th>Counterparty</th>
				<th>{$t('admin.amount')}</th><th>{$t('admin.status')}</th><th>{$t('admin.date')}</th><th></th>
			</tr>
		</thead>
		<tbody>
			{#each transactions as tx}
				<tr>
					<td>{tx.item_title}</td>
					<td><span class="role role-{role(tx)}">{$t(`transaction.role_${role(tx)}`)}</span></td>
					<td>{role(tx) === 'buyer' ? tx.seller_email : tx.buyer_email}</td>
					<td>
						<strong>{$t('common.chf')} {(role(tx) === 'buyer' ? tx.total_buyer_amount : tx.seller_payout).toFixed(2)}</strong>
						{#if role(tx) === 'seller'}
							<small>{$t('transaction.after_fee', { values: { fee: tx.platform_fee.toFixed(2) } })}</small>
						{/if}
					</td>
					<td>
						<span class="status" style="background:{statusColors[tx.status] ?? '#94a3b8'}">
							{statusText(tx.status)}
						</span>
					</td>
					<td>{new Date(tx.created_at).toLocaleDateString('de-CH')}</td>
					<td><a href={`/transactions/${tx.id}`} class="view">{$t('transaction.view')} →</a></td>
				</tr>
			{/each}
		</tbody>
	</table>
{/if}

<style>
	h1 { margin: 0 0 1.5rem; font-size: 1.5rem; }
	.empty { text-align: center; padding: 4rem; color: #64748b; }
	table { width: 100%; border-collapse: collapse; background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px #0001; }
	th { text-align: left; padding: .75rem 1rem; background: #f1f5f9; font-size: .75rem; color: #64748b; text-transform: uppercase; letter-spacing: .05em; }
	td { padding: .75rem 1rem; border-top: 1px solid #f1f5f9; font-size: .875rem; }
	td small { display: block; font-size: .7rem; color: #94a3b8; }
	.role { padding: .15rem .5rem; border-radius: 4px; font-size: .7rem; font-weight: 600; text-transform: uppercase; }
	.role-buyer { background: #dbeafe; color: #1d4ed8; }
	.role-seller { background: #dcfce7; color: #166534; }
	.status { padding: .15rem .5rem; border-radius: 4px; font-size: .7rem; color: white; text-transform: uppercase; font-weight: 600; }
	.view { color: #4f46e5; text-decoration: none; font-size: .8rem; }
</style>
