<script lang="ts">
	import { onMount } from 'svelte';
	import { adminApi, type AdminUser } from '$lib/api/admin.js';

	let users: AdminUser[] = [];
	let loading = true;
	let search = '';
	let searchInput = '';

	async function load() {
		loading = true;
		try {
			const res = await adminApi.users({ search: search || undefined });
			users = res.users ?? [];
		} finally {
			loading = false;
		}
	}

	onMount(load);

	function handleSearch() {
		search = searchInput;
		load();
	}

	async function deactivate(u: AdminUser) {
		if (!confirm(`Deactivate ${u.email}? They will no longer be able to log in.`)) return;
		await adminApi.deactivateUser(u.id);
		await load();
	}
</script>

<svelte:head><title>Users — Admin</title></svelte:head>

<div class="header">
	<h1>Users</h1>
	<form on:submit|preventDefault={handleSearch} class="search-form">
		<input type="search" bind:value={searchInput} placeholder="Search by email or name…" />
		<button type="submit">Search</button>
	</form>
</div>

{#if loading}
	<p>Loading…</p>
{:else}
	<table>
		<thead>
			<tr>
				<th>Email</th><th>Name</th><th>Role</th>
				<th>Transactions</th><th>Status</th><th>Registered</th><th></th>
			</tr>
		</thead>
		<tbody>
			{#each users as u}
				<tr class:inactive={!u.is_active}>
					<td>{u.email}</td>
					<td>{u.firstName} {u.lastName}</td>
					<td>
						<span class="role" class:admin={u.role === 'admin'}>{u.role}</span>
					</td>
					<td>{u.transaction_count}</td>
					<td>
						<span class="status" class:active={u.is_active}>
							{u.is_active ? 'Active' : 'Deactivated'}
						</span>
					</td>
					<td>{new Date(u.created_at).toLocaleDateString('de-CH')}</td>
					<td>
						{#if u.is_active && u.role !== 'admin'}
							<button class="deactivate-btn" on:click={() => deactivate(u)}>Deactivate</button>
						{/if}
					</td>
				</tr>
			{/each}
			{#if users.length === 0}
				<tr><td colspan="7" class="empty">No users found.</td></tr>
			{/if}
		</tbody>
	</table>
{/if}

<style>
	.header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 1.5rem; }
	h1 { margin: 0; font-size: 1.5rem; }
	.search-form { display: flex; gap: .5rem; }
	.search-form input { padding: .5rem .75rem; border: 1px solid #ddd; border-radius: 6px; width: 260px; }
	.search-form button { padding: .5rem 1rem; background: #4f46e5; color: white; border: none; border-radius: 6px; cursor: pointer; }
	table { width: 100%; border-collapse: collapse; background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px #0001; }
	th { text-align: left; padding: .75rem 1rem; background: #f1f5f9; font-size: .8rem; color: #64748b; text-transform: uppercase; letter-spacing: .05em; }
	td { padding: .75rem 1rem; border-top: 1px solid #f1f5f9; font-size: .875rem; }
	tr.inactive td { color: #94a3b8; }
	.empty { text-align: center; color: #94a3b8; padding: 2rem; }
	.role { display: inline-block; padding: .2rem .5rem; border-radius: 4px; font-size: .75rem; font-weight: 600; background: #e2e8f0; color: #475569; }
	.role.admin { background: #ddd6fe; color: #5b21b6; }
	.status { font-size: .8rem; font-weight: 600; color: #94a3b8; }
	.status.active { color: #16a34a; }
	.deactivate-btn { padding: .3rem .7rem; background: white; border: 1px solid #dc2626; color: #dc2626; border-radius: 4px; cursor: pointer; font-size: .8rem; }
	.deactivate-btn:hover { background: #fef2f2; }
</style>
