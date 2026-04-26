<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { setupI18n, waitLocale, t } from '$lib/i18n/index.js';
	import { user } from '$lib/stores/auth.js';
	import { authApi } from '$lib/api/auth.js';

	export let data;
	user.set(data.user);
 setupI18n(data.user?.preferredLang);

	async function logout() {
		await authApi.logout();
		user.set(null);
		goto('/login');
	}

	const nav = [
		{ href: '/admin',              label: 'Dashboard'    },
		{ href: '/admin/transactions', label: 'Transactions' },
		{ href: '/admin/users',        label: 'Users'        },
		{ href: '/admin/audit-log',    label: 'Audit Log'    }
	];
</script>

{#await waitLocale()}
	<div aria-busy="true" />
{:then}
	<div class="shell">
		<aside>
			<div class="brand">
				<a href="/">← {$t('app.name')}</a>
				<span>{$t('admin.title')}</span>
			</div>
			<nav>
				{#each nav as item}
					<a href={item.href} class:active={$page.url.pathname === item.href}>{item.label}</a>
				{/each}
			</nav>
			<button class="logout" on:click={logout}>{$t('nav.logout')}</button>
		</aside>
		<main>
			<slot />
		</main>
	</div>
{/await}

<style>
	.shell { display: flex; min-height: 100vh; font-family: system-ui, sans-serif; }
	aside { width: 220px; flex-shrink: 0; background: #1e293b; color: white; display: flex; flex-direction: column; padding: 1.5rem 0; }
	.brand { padding: 0 1.25rem 1.5rem; border-bottom: 1px solid #334155; }
	.brand a { display: block; color: #94a3b8; text-decoration: none; font-size: .8rem; margin-bottom: .5rem; }
	.brand span { font-weight: 700; font-size: 1rem; }
	nav { flex: 1; padding: 1rem 0; }
	nav a { display: block; padding: .65rem 1.25rem; color: #cbd5e1; text-decoration: none; font-size: .9rem; border-left: 3px solid transparent; }
	nav a:hover { color: white; background: rgba(255,255,255,.05); }
	nav a.active { color: white; border-left-color: #6366f1; background: rgba(99,102,241,.1); }
	.logout { margin: 0 1.25rem; padding: .6rem; background: none; border: 1px solid #334155; color: #94a3b8; border-radius: 6px; cursor: pointer; font-size: .85rem; }
	.logout:hover { color: white; border-color: white; }
	main { flex: 1; padding: 2rem; background: #f8fafc; overflow-y: auto; }
</style>
