<script lang="ts">
	import { goto } from '$app/navigation';
	import { t } from '$lib/i18n/index.js';
	import { user } from '$lib/stores/auth.js';
	import { authApi } from '$lib/api/auth.js';
	import { APIError } from '$lib/api/client.js';

	let email = '';
	let password = '';
	let error = '';
	let loading = false;

	async function submit() {
		error = '';
		loading = true;
		try {
			const u = await authApi.login(email, password);
			user.set(u);
			await goto(u.role === 'admin' ? '/admin' : '/');
		} catch (e) {
			error = e instanceof APIError && e.status === 401
				? $t('errors.invalid_email')
				: $t('errors.generic');
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head><title>{$t('auth.login')} — {$t('app.name')}</title></svelte:head>

<div class="card">
	<h1>{$t('auth.login')}</h1>

	{#if error}<p class="error">{error}</p>{/if}

	<form on:submit|preventDefault={submit}>
		<label>
			{$t('auth.email')}
			<input type="email" bind:value={email} required autocomplete="email" />
		</label>
		<label>
			{$t('auth.password')}
			<input type="password" bind:value={password} required autocomplete="current-password" />
		</label>
		<button type="submit" disabled={loading}>
			{loading ? $t('common.loading') : $t('auth.login')}
		</button>
	</form>

	<p class="switch">
		<a href="/register">{$t('auth.register')}</a>
	</p>
</div>

<style>
	.card { background: white; border-radius: 8px; padding: 2rem; box-shadow: 0 2px 8px #0001; }
	h1 { margin: 0 0 1.5rem; font-size: 1.4rem; }
	label { display: flex; flex-direction: column; gap: .4rem; margin-bottom: 1rem; font-size: .9rem; font-weight: 500; }
	input { padding: .6rem .8rem; border: 1px solid #ddd; border-radius: 6px; font-size: 1rem; }
	input:focus { outline: 2px solid #4f46e5; border-color: transparent; }
	button { width: 100%; padding: .75rem; background: #4f46e5; color: white; border: none; border-radius: 6px; font-size: 1rem; font-weight: 600; cursor: pointer; margin-top: .5rem; }
	button:disabled { opacity: .6; cursor: not-allowed; }
	button:hover:not(:disabled) { background: #4338ca; }
	.error { color: #dc2626; font-size: .875rem; margin-bottom: 1rem; }
	.switch { text-align: center; margin-top: 1.25rem; font-size: .875rem; }
	.switch a { color: #4f46e5; }
</style>
