<script lang="ts">
  import { onMount } from 'svelte';
  import { authApi } from '$lib/api/auth.js';
  import { getAddresses, createAddress, updateAddress, deleteAddress, setDefaultShipping, type Address } from '$lib/api/addresses.js';
  import { user } from '$lib/stores/auth.js';
  import { locale, SUPPORTED_LOCALES, t } from '$lib/i18n/index.js';
  import type { AuthUser } from '$lib/stores/auth.js';

  let profile: AuthUser | null = null;
  let loading = true;
  let saving = false;
  let error = '';
  let success = '';

  let firstName = '';
  let lastName = '';
  let salutation = '';
  let phone = '';
  let preferredLang = '';

  let avatarUploading = false;

  // Addresses
  let addresses: Address[] = [];
  let addrLoading = true;
  let editingAddr: Partial<Address> | null = null;
  let addrSaving = false;
  let addrError = '';

  const salutations = ['', 'Mr', 'Mrs', 'Ms', 'Dr', 'Prof'];

  async function loadAll() {
    loading = true;
    try {
      profile = await authApi.me();
      firstName = profile.firstName || '';
      lastName = profile.lastName || '';
      salutation = profile.salutation || '';
      phone = profile.phone || '';
      preferredLang = profile.preferredLang || $locale || 'de';
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      loading = false;
    }
    loadAddresses();
  }

  async function loadAddresses() {
    addrLoading = true;
    try {
      addresses = await getAddresses();
    } catch {
      addresses = [];
    } finally {
      addrLoading = false;
    }
  }

  async function saveProfile() {
    saving = true;
    error = '';
    success = '';
    try {
      const updated = await authApi.updateProfile({
        first_name: firstName,
        last_name: lastName,
        salutation,
        phone,
        preferred_lang: preferredLang
      });
      user.set(updated);
      if (preferredLang !== $locale) locale.set(preferredLang);
      profile = updated;
      success = $t('profile.updated');
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      saving = false;
    }
  }

  async function uploadAvatar(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    avatarUploading = true;
    error = '';
    try {
      const url = await authApi.uploadAvatar(file);
      // Refresh profile to get updated avatarUrl
      profile = await authApi.me();
      user.set(profile);
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      avatarUploading = false;
    }
  }

  function newAddress() {
    editingAddr = { country: 'CH', is_default_shipping: false, is_default_billing: false };
  }

  function editAddress(addr: Address) {
    editingAddr = { ...addr };
  }

  async function saveAddress() {
    if (!editingAddr) return;
    if (!editingAddr.street || !editingAddr.city || !editingAddr.postal_code || !editingAddr.country) {
      addrError = $t('profile.address_required');
      return;
    }
    addrSaving = true;
    addrError = '';
    try {
      const payload = {
        street: editingAddr.street!,
        city: editingAddr.city!,
        postal_code: editingAddr.postal_code!,
        country: editingAddr.country!,
        label: editingAddr.label,
        is_default_shipping: editingAddr.is_default_shipping ?? false,
        is_default_billing: editingAddr.is_default_billing ?? false,
      };
      if (editingAddr.id) {
        await updateAddress(editingAddr.id, payload);
      } else {
        await createAddress(payload);
      }
      editingAddr = null;
      await loadAddresses();
    } catch (e: unknown) {
      addrError = (e as Error).message;
    } finally {
      addrSaving = false;
    }
  }

  async function removeAddress(id: string) {
    if (!confirm($t('profile.delete_address_confirm'))) return;
    await deleteAddress(id);
    await loadAddresses();
  }

  async function markDefaultShipping(id: string) {
    await setDefaultShipping(id);
    await loadAddresses();
  }

  onMount(loadAll);

  function initials(): string {
    const f = firstName?.[0] || profile?.firstName?.[0] || '';
    const l = lastName?.[0] || profile?.lastName?.[0] || '';
    return (f + l).toUpperCase() || '?';
  }
</script>

<svelte:head><title>{$t('profile.title')} — {$t('app.name')}</title></svelte:head>

<div class="max-w-3xl mx-auto">
  <h1 class="text-2xl font-bold text-gray-900 mb-8">{$t('nav.profile')}</h1>

  {#if error}
    <div class="mb-6 p-4 bg-red-50 border border-red-200 text-red-700 rounded-lg text-sm">{error}</div>
  {/if}
  {#if success}
    <div class="mb-6 p-4 bg-green-50 border border-green-200 text-green-700 rounded-lg text-sm">{success}</div>
  {/if}

  {#if loading}
    <div class="text-center py-12 text-gray-500">{$t('common.loading')}</div>
  {:else if profile}
    <!-- Avatar & Name -->
    <div class="bg-white rounded-xl shadow-sm border p-6 mb-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-4">{$t('profile.personal_info')}</h2>

      <div class="flex items-start gap-4 mb-6">
        <div class="relative">
          {#if profile.avatarUrl}
            <img src={profile.avatarUrl} alt="" class="w-20 h-20 rounded-full object-cover border-2 border-gray-200" />
          {:else}
            <div class="w-20 h-20 bg-primary-600 text-white rounded-full flex items-center justify-center text-2xl font-bold">
              {initials()}
            </div>
          {/if}
          <label class="absolute -bottom-1 -right-1 w-8 h-8 bg-white border border-gray-300 rounded-full flex items-center justify-center cursor-pointer hover:bg-gray-50 shadow-sm">
            <input type="file" accept="image/*" class="hidden" on:change={uploadAvatar} />
            {#if avatarUploading}
              <span class="text-xs animate-pulse">…</span>
            {:else}
              <svg class="w-4 h-4 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 9a2 2 0 012-2h.93a2 2 0 001.664-.89l.812-1.22A2 2 0 0110.07 4h3.86a2 2 0 011.664.89l.812 1.22A2 2 0 0018.07 7H19a2 2 0 012 2v9a2 2 0 01-2 2H5a2 2 0 01-2-2V9z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 13a3 3 0 11-6 0 3 3 0 016 0z"/></svg>
            {/if}
          </label>
        </div>
        <div>
          <p class="text-lg font-medium text-gray-900">{salutation ? salutation + ' ' : ''}{firstName} {lastName}</p>
          <p class="text-sm text-gray-500">{profile.email}</p>
          <span class="inline-block mt-1 px-2 py-0.5 text-xs font-medium rounded-full {profile.role === 'admin' ? 'bg-amber-100 text-amber-700' : 'bg-gray-100 text-gray-600'}">{profile.role}</span>
        </div>
      </div>

      <div class="space-y-4">
        <div class="form-group">
          <label class="form-label">{$t('profile.salutation')}</label>
          <select class="select" bind:value={salutation}>
            {#each salutations as s}
              <option value={s}>{s ? $t(`profile.salutation.${s.toLowerCase()}`) : '—'}</option>
            {/each}
          </select>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div class="form-group">
            <label class="form-label">{$t('auth.first_name')}</label>
            <input class="input" bind:value={firstName} placeholder={$t('auth.first_name')} />
          </div>
          <div class="form-group">
            <label class="form-label">{$t('auth.last_name')}</label>
            <input class="input" bind:value={lastName} placeholder={$t('auth.last_name')} />
          </div>
        </div>
        <div class="form-group">
          <label class="form-label">{$t('auth.phone')}</label>
          <input class="input" bind:value={phone} placeholder="+41 79 123 45 67" />
        </div>
        <div class="form-group">
          <label class="form-label">{$t('auth.preferred_language')}</label>
          <select class="select" bind:value={preferredLang}>
            {#each SUPPORTED_LOCALES as l}
              <option value={l}>{l.toUpperCase()}</option>
            {/each}
          </select>
        </div>
        <button on:click={saveProfile} disabled={saving} class="btn-primary">
          {saving ? $t('wizard.saving') : $t('profile.save')}
        </button>
      </div>
    </div>

    <!-- Shipping Addresses -->
    <div class="bg-white rounded-xl shadow-sm border p-6">
      <div class="flex justify-between items-center mb-4">
        <h2 class="text-lg font-semibold text-gray-900">{$t('profile.addresses')}</h2>
        <button on:click={newAddress} class="btn-primary text-sm">{$t('profile.add_address')}</button>
      </div>

      {#if addrError}
        <div class="mb-4 p-3 bg-red-50 border border-red-200 text-red-700 rounded-lg text-sm">{addrError}</div>
      {/if}

      {#if editingAddr}
        <div class="mb-6 p-4 bg-gray-50 rounded-lg border">
          <h3 class="font-medium text-gray-900 mb-3">{editingAddr.id ? $t('profile.edit_address') : $t('profile.new_address')}</h3>
          <div class="space-y-3">
            <input class="input" bind:value={editingAddr.label} placeholder={$t('profile.address_label')} />
            <input class="input" bind:value={editingAddr.street} placeholder={$t('profile.street') + ' *'} />
            <div class="grid grid-cols-2 gap-3">
              <input class="input" bind:value={editingAddr.postal_code} placeholder={$t('profile.postal_code') + ' *'} />
              <input class="input" bind:value={editingAddr.city} placeholder={$t('transaction.city') + ' *'} />
            </div>
            <input class="input" bind:value={editingAddr.country} placeholder={$t('profile.country_placeholder') + ' *'} />
            <div class="flex gap-3">
              <button on:click={saveAddress} disabled={addrSaving} class="btn-primary text-sm">
                {addrSaving ? $t('wizard.saving') : $t('common.save')}
              </button>
              <button on:click={() => editingAddr = null} class="btn-secondary text-sm">{$t('common.cancel')}</button>
            </div>
          </div>
        </div>
      {/if}

      {#if addrLoading}
        <p class="text-gray-500 text-sm py-4">{$t('common.loading')}</p>
      {:else if addresses.length === 0}
        <p class="text-gray-400 text-sm py-4">{$t('profile.no_addresses')}</p>
      {:else}
        <div class="space-y-3">
          {#each addresses as addr}
            <div class="flex items-start justify-between p-3 border rounded-lg {addr.is_default_shipping ? 'border-primary-300 bg-primary-50' : 'border-gray-200'}">
              <div>
                <p class="font-medium text-gray-900 text-sm">
                  {addr.label || $t('profile.unnamed')}
                  {#if addr.is_default_shipping}
                    <span class="ml-2 px-1.5 py-0.5 text-xs bg-primary-100 text-primary-700 rounded">{$t('profile.default_badge')}</span>
                  {/if}
                </p>
                <p class="text-sm text-gray-600">{addr.street}, {addr.postal_code} {addr.city}, {addr.country}</p>
              </div>
              <div class="flex gap-1 shrink-0">
                {#if !addr.is_default_shipping}
                    <button on:click={() => markDefaultShipping(addr.id)} class="text-xs text-primary-600 hover:text-primary-700 px-2 py-1">{$t('profile.set_default')}</button>
                {/if}
                <button on:click={() => editAddress(addr)} class="text-xs text-gray-500 hover:text-gray-700 px-2 py-1">{$t('common.edit')}</button>
                <button on:click={() => removeAddress(addr.id)} class="text-xs text-red-500 hover:text-red-700 px-2 py-1">{$t('common.delete')}</button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>
