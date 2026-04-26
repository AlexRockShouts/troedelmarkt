<script lang="ts">
	import { onMount } from 'svelte';
	import { negotiationsApi, type Negotiation } from '$lib/api/negotiations.js';
	import { user } from '$lib/stores/auth.js';
	import { t } from '$lib/i18n/index.js';

	let negotiations: Negotiation[] = [];
	let loading = true;

	const statusColors: Record<string, string> = {
		active:                    '#d97706',
		awaiting_buyer_decision:   '#dc2626',
		awaiting_seller_decision:  '#dc2626',
		accepted:                  '#16a34a',
		rejected:                  '#94a3b8',
		expired:                   '#94a3b8'
	};

	$: statusLabel = (s: string): string => {
		const keys: Record<string, string> = {
			active: 'negotiation.active',
			awaiting_buyer_decision: 'negotiation.awaiting_your_decision',
			awaiting_seller_decision: 'negotiation.awaiting_your_decision',
			accepted: 'negotiation.accepted',
			rejected: 'negotiation.rejected',
			expired: 'negotiation.expired'
		};
		return $t(keys[s] || s);
	};

	async function load() {
		loading = true;
		try {
			const res = await negotiationsApi.listMine();
			negotiations = res.negotiations ?? [];
		} finally {
			loading = false;
		}
	}

	function role(n: Negotiation): 'buyer' | 'seller' {
		return $user?.id === n.buyer_id ? 'buyer' : 'seller';
	}

	function actionRequired(n: Negotiation): boolean {
		const r = role(n);
		return (r === 'buyer' && n.status === 'awaiting_buyer_decision') ||
		       (r === 'seller' && n.status === 'awaiting_seller_decision');
	}

	onMount(load);
</script>

<svelte:head><title>{$t('negotiation.negotiations')} — {$t('app.name')}</title></svelte:head>

<h1>{$t('negotiation.negotiations')}</h1>

{#if loading}
	<p>{$t('common.loading')}</p>
{:else if negotiations.length === 0}
	<div class="empty">
		<p>{$t('negotiation.no_negotiations')}</p>
	</div>
{:else}
	<div class="list">
		{#each negotiations as n}
			{@const s = statusColors[n.status] ?? '#64748b'}
			<a class="row" href={`/negotiations/${n.id}`} class:flag={actionRequired(n)}>
				<div class="info">
					<div class="title">{n.item_title}</div>
					<div class="meta">
						<span class="role">{role(n) === 'buyer' ? '🛒 Buying from' : '🏷️ Selling to'}</span>
						<span class="email">{role(n) === 'buyer' ? n.seller_email : n.buyer_email}</span>
					</div>
				</div>
				<div class="price">
					<div class="current">{$t('common.chf')} {n.current_price.toFixed(2)}</div>
					<div class="round">{$t('negotiation.round', { values: { round: n.round, max: n.max_rounds } })}</div>
				</div>
				<div class="status" style="background:{s}">{statusLabel(n.status)}</div>
			</a>
		{/each}
	</div>
{/if}

<style>
	h1 { margin: 0 0 1.5rem; font-size: 1.5rem; }
	.empty { text-align: center; padding: 4rem; color: #64748b; }
	.list { display: flex; flex-direction: column; gap: .5rem; }
	.row { display: grid; grid-template-columns: 1fr auto auto; gap: 1rem; align-items: center; padding: 1rem 1.25rem; background: white; border-radius: 8px; box-shadow: 0 1px 2px #0001; text-decoration: none; color: inherit; transition: transform .1s; }
	.row:hover { transform: translateY(-1px); box-shadow: 0 2px 6px #0001; }
	.row.flag { border-left: 3px solid #dc2626; }
	.title { font-weight: 600; color: #1e293b; }
	.meta { display: flex; gap: .5rem; font-size: .8rem; color: #64748b; margin-top: .25rem; }
	.email { font-family: monospace; }
	.price { text-align: right; }
	.current { font-weight: 700; color: #1e293b; }
	.round { font-size: .75rem; color: #64748b; }
	.status { padding: .25rem .6rem; border-radius: 4px; font-size: .7rem; color: white; text-transform: uppercase; font-weight: 600; white-space: nowrap; }
</style>
