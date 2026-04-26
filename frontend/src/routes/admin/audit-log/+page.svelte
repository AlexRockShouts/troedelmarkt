<script lang="ts">
	import { onMount } from 'svelte';
	import { adminApi, type AuditEntry } from '$lib/api/admin.js';

	let entries: AuditEntry[] = [];
	let loading = true;
	let entityFilter = '';

	const entityTypes = ['', 'user', 'item', 'negotiation', 'transaction'];

	const actionColors: Record<string, string> = {
		deactivated_by_admin:    '#dc2626',
		status_changed_by_admin: '#d97706',
		created:                 '#16a34a',
		updated:                 '#2563eb',
		agent_decision:          '#7c3aed',
		deal_agreed:             '#16a34a',
	};

	async function load() {
		loading = true;
		try {
			const res = await adminApi.auditLog({ entity_type: entityFilter || undefined });
			entries = res.entries ?? [];
		} finally {
			loading = false;
		}
	}

	onMount(load);
</script>

<svelte:head><title>Audit Log — Admin</title></svelte:head>

<div class="header">
	<h1>Audit Log</h1>
	<select bind:value={entityFilter} on:change={load}>
		{#each entityTypes as t}
			<option value={t}>{t === '' ? 'All entities' : t}</option>
		{/each}
	</select>
</div>

{#if loading}
	<p>Loading…</p>
{:else}
	<div class="log">
		{#each entries as e}
			<div class="entry">
				<div class="meta">
					<span class="action" style="color:{actionColors[e.action] ?? '#475569'}">{e.action}</span>
					<span class="entity">{e.entity_type} · {e.entity_id.slice(0, 8)}…</span>
				</div>
				<div class="detail">
					<span class="actor">
						{e.actor_type}
						{#if e.actor_email}— <em>{e.actor_email}</em>{/if}
					</span>
					{#if Object.keys(e.details).length > 0}
						<code>{JSON.stringify(e.details)}</code>
					{/if}
				</div>
				<div class="time">{new Date(e.created_at).toLocaleString('de-CH')}</div>
			</div>
		{/each}
		{#if entries.length === 0}
			<p class="empty">No audit entries found.</p>
		{/if}
	</div>
{/if}

<style>
	.header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 1.5rem; }
	h1 { margin: 0; font-size: 1.5rem; }
	select { padding: .5rem .75rem; border: 1px solid #ddd; border-radius: 6px; }
	.log { display: flex; flex-direction: column; gap: .5rem; }
	.entry { background: white; border-radius: 8px; padding: 1rem 1.25rem; box-shadow: 0 1px 2px #0001; display: grid; grid-template-columns: 1fr 1fr auto; align-items: center; gap: 1rem; }
	.meta { display: flex; flex-direction: column; gap: .2rem; }
	.action { font-weight: 700; font-size: .875rem; font-family: monospace; }
	.entity { font-size: .8rem; color: #64748b; font-family: monospace; }
	.detail { display: flex; flex-direction: column; gap: .3rem; }
	.actor { font-size: .8rem; color: #475569; }
	code { font-size: .75rem; background: #f1f5f9; padding: .2rem .4rem; border-radius: 4px; color: #334155; word-break: break-all; }
	.time { font-size: .8rem; color: #94a3b8; text-align: right; white-space: nowrap; }
	.empty { text-align: center; color: #94a3b8; padding: 2rem; }
</style>
