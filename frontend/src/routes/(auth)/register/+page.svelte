<script lang="ts">
	import { goto } from '$app/navigation';
	import { t } from '$lib/i18n/index.js';
	import { user } from '$lib/stores/auth.js';
	import { authApi } from '$lib/api/auth.js';
	import { APIError } from '$lib/api/client.js';
	import { SUPPORTED_LOCALES } from '$lib/i18n/index.js';

	let email = '', password = '', firstName = '', lastName = '', phone = '', lang = 'de';
	let error = '';
	let loading = false;

	async function submit() {
		error = '';
		loading = true;
		try {
			const u = await authApi.register({
				email, password,
				first_name: firstName, last_name: lastName,
				phone, preferred_lang: lang
			});
			user.set(u);
			await goto('/');
		} catch (e) {
			error = e instanceof APIError && e.status === 409
				? 'This email is already registered.'
				: $t('errors.generic');
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head><title>{$t('auth.register')} — {$t('app.name')}</title></svelte:head>

<div class="card">
	<h1>{$t('auth.register')}</h1>

	{#if error}<p class="error">{error}</p>{/if}

	<form on:submit|preventDefault={submit}>
		<div class="row">
			<label>
				{$t('auth.first_name')} *
				<input type="text" bind:value={firstName} required autocomplete="given-name" />
			</label>
			<label>
				{$t('auth.last_name')} *
				<input type="text" bind:value={lastName} required autocomplete="family-name" />
			</label>
		</div>
		<label>
			{$t('auth.email')} *
			<input type="email" bind:value={email} required autocomplete="email" />
		</label>
		<label>
			{$t('auth.password')} * <span class="hint">(min. 8 characters)</span>
			<input type="password" bind:value={password} required minlength="8" autocomplete="new-password" />
		</label>
		<label>
			{$t('auth.phone')}
			<input type="tel" bind:value={phone} autocomplete="tel" />
		</label>
		<label>
			{$t('auth.preferred_language')}
			<select bind:value={lang}>
				{#each SUPPORTED_LOCALES as l}
					<option value={l}>{l.toUpperCase()}</option>
				{/each}
			</select>
		</label>
		<button type="submit" disabled={loading}>
			{loading ? $t('common.loading') : $t('auth.register')}
		</button>
	</form>

	<p class="switch">
		<a href="/login">{$t('auth.login')}</a>
	</p>
</div>

<style>
	.card { background: white; border-radius: 8px; padding: 2rem; box-shadow: 0 2px 8px #0001; }
	h1 { margin: 0 0 1.5rem; font-size: 1.4rem; }
	.row { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }
	label { display: flex; flex-direction: column; gap: .4rem; margin-bottom: 1rem; font-size: .9rem; font-weight: 500; }
	.hint { font-weight: 400; color: #6b7280; font-size: .8rem; }
	input, select { padding: .6rem .8rem; border: 1px solid #ddd; border-radius: 6px; font-size: 1rem; }
	input:focus, select:focus { outline: 2px solid #4f46e5; border-color: transparent; }
	button { width: 100%; padding: .75rem; background: #4f46e5; color: white; border: none; border-radius: 6px; font-size: 1rem; font-weight: 600; cursor: pointer; margin-top: .5rem; }
	button:disabled { opacity: .6; cursor: not-allowed; }
	button:hover:not(:disabled) { background: #4338ca; }
	.error { color: #dc2626; font-size: .875rem; margin-bottom: 1rem; }
	.switch { text-align: center; margin-top: 1.25rem; font-size: .875rem; }
	.switch a { color: #4f46e5; }
</style>
