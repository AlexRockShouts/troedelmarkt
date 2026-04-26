<script lang="ts">
	import { onMount } from 'svelte';
	import { notificationsApi, type Notification } from '$lib/api/notifications.js';
	import { t } from '$lib/i18n/index.js';

	let notifications: Notification[] = [];
	let unreadCount = 0;
	let loading = true;
	let unreadOnly = false;

	const typeIcons: Record<string, string> = {
		new_item_match: '🎯',
		negotiation_update: '💬',
		negotiation_rejected: '❌',
		deal_agreed: '✅',
		human_decision_required: '⚠️',
		payment_received: '💰',
		shipped: '📦'
	};

	async function load() {
		loading = true;
		try {
			const res = await notificationsApi.list(unreadOnly, 100);
			notifications = res.notifications ?? [];
			unreadCount = res.unread_count;
		} finally {
			loading = false;
		}
	}

	async function markRead(n: Notification) {
		if (n.is_read) return;
		await notificationsApi.markRead(n.id);
		await load();
	}

	async function markAll() {
		await notificationsApi.markAllRead();
		await load();
	}

	function destination(n: Notification): string | null {
		if (n.data?.negotiation_id) return `/negotiations/${n.data.negotiation_id}`;
		if (n.data?.transaction_id) return `/transactions/${n.data.transaction_id}`;
		if (n.data?.item_id) return `/items/${n.data.item_id}`;
		return null;
	}

	onMount(load);
</script>

<svelte:head><title>{$t('notifications.title')} — {$t('app.name')}</title></svelte:head>

<div class="header">
	<div>
		<h1>{$t('notifications.title')}</h1>
		{#if unreadCount > 0}<span class="badge">{$t('notifications.unread', { values: { count: unreadCount } })}</span>{/if}
	</div>
	<div class="controls">
		<label>
			<input type="checkbox" bind:checked={unreadOnly} on:change={load} />
			{$t('notifications.unread_only')}
		</label>
		{#if unreadCount > 0}
			<button on:click={markAll}>{$t('notifications.mark_all_read')}</button>
		{/if}
	</div>
</div>

{#if loading}
	<p>{$t('common.loading')}</p>
{:else if notifications.length === 0}
	<div class="empty">
		<p>{unreadOnly ? $t('notifications.no_unread') : $t('notifications.no_notifications')}</p>
	</div>
{:else}
	<div class="list">
		{#each notifications as n}
			{@const href = destination(n)}
			<svelte:element
				this={href ? 'a' : 'div'}
				class="row"
				class:unread={!n.is_read}
				href={href}
				on:click={() => markRead(n)}
			>
				<div class="icon">{typeIcons[n.type] ?? '🔔'}</div>
				<div class="body">
					<div class="title">{n.title}</div>
					<div class="message">{n.message}</div>
					<time>{new Date(n.created_at).toLocaleString('de-CH')}</time>
				</div>
				{#if !n.is_read}<div class="dot"></div>{/if}
			</svelte:element>
		{/each}
	</div>
{/if}

<style>
	.header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1.5rem; }
	.header > div:first-child { display: flex; align-items: center; gap: 1rem; }
	h1 { margin: 0; font-size: 1.5rem; }
	.badge { background: #4f46e5; color: white; padding: .15rem .6rem; border-radius: 12px; font-size: .8rem; font-weight: 600; }
	.controls { display: flex; align-items: center; gap: 1rem; font-size: .85rem; }
	.controls label { display: flex; align-items: center; gap: .35rem; color: #475569; }
	.controls button { padding: .4rem .8rem; background: white; border: 1px solid #e2e8f0; border-radius: 4px; font-size: .8rem; cursor: pointer; }
	.controls button:hover { background: #f8fafc; }
	.empty { text-align: center; padding: 4rem; color: #64748b; }
	.list { display: flex; flex-direction: column; gap: .5rem; }
	.row { display: flex; align-items: flex-start; gap: 1rem; padding: 1rem 1.25rem; background: white; border-radius: 8px; box-shadow: 0 1px 2px #0001; text-decoration: none; color: inherit; }
	.row:hover { background: #f8fafc; }
	.row.unread { border-left: 3px solid #4f46e5; background: #fafaff; }
	.icon { font-size: 1.5rem; flex-shrink: 0; }
	.body { flex: 1; min-width: 0; }
	.title { font-weight: 600; color: #1e293b; }
	.row.unread .title { color: #1e1b4b; }
	.message { font-size: .85rem; color: #64748b; margin: .25rem 0; }
	time { font-size: .75rem; color: #94a3b8; }
	.dot { width: 8px; height: 8px; background: #4f46e5; border-radius: 50%; flex-shrink: 0; margin-top: .5rem; }
</style>
