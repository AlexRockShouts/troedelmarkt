<script lang="ts">
  import { onMount } from 'svelte'
  import { goto } from '$app/navigation'
  import { authStore } from '$lib/stores/auth'
  import { getAddresses, createAddress, updateAddress, deleteAddress, setDefaultShipping } from '$lib/api/addresses'
  import { enhance } from '$app/forms'

  let addresses: Address[] = []
  let loading = true
  let editingId: string | null = null
  let editForm: Partial<Address> = {}
  let newForm: Partial<Address> = { country: 'CH', is_default_shipping: false }

  $: user = $authStore.user

  onMount(async () => {
    if (!user) {
      goto('/login')
      return
    }
    addresses = await getAddresses()
    loading = false
  })

  const addAddress = async () => {
    await createAddress(newForm as any)
    addresses = await getAddresses()
    newForm = { country: 'CH', is_default_shipping: false }
  }

  const saveEdit = async () => {
    if (editingId) {
      await updateAddress(editingId, editForm as any)
      addresses = await getAddresses()
      editingId = null
    }
  }

  const removeAddress = async (id: string) => {
    await deleteAddress(id)
    addresses = await getAddresses()
  }

  const makeDefault = async (id: string) => {
    await setDefaultShipping(id)
    addresses = await getAddresses()
  }

  const cancelEdit = () => {
    editingId = null
  }
</script>

<svelte:head>
  <title>Profile - Troedelmarkt</title>
</svelte:head>

<div class="container mx-auto p-6 max-w-6xl">
  <h1 class="text-3xl font-bold gradient-text mb-8">Your Profile</h1>
  
  {#if loading}
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      {#each Array(3) as _, i}
        <div class="card skeleton h-32"></div>
      {/each}
    </div>
  {:else}
    <!-- Localization Tab -->
    <div class="card p-6 mb-8">
      <h2 class="text-2xl font-semibold mb-4">Localization</h2>
      <p>Preferred Language: {user?.preferred_lang || 'de'}</p>
      <p>Phone: {user?.phone || 'Not set'}</p>
      <!-- Update form stub -->
      <button class="btn-primary mt-4">Update</button>
    </div>

    <!-- Shipping Addresses -->
    <div class="card p-6 mb-8">
      <h2 class="text-2xl font-semibold mb-4">Shipping Addresses</h2>
      
      <!-- Add New Address Form -->
      <div class="form-group mb-6 p-4 border rounded-lg">
        <h3 class="font-medium mb-4">Add New Address</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <input bind:value={newForm.street} placeholder="Street" class="input" />
          <input bind:value={newForm.city} placeholder="City" class="input" />
          <input bind:value={newForm.postal_code} placeholder="ZIP" class="input" />
          <select bind:value={newForm.country} class="input">
            <option value="CH">Switzerland (CH)</option>
            <option value="DE">Germany (DE)</option>
            <option value="FR">France (FR)</option>
            <option value="IT">Italy (IT)</option>
          </select>
          <label class="flex items-center">
            <input type="checkbox" bind:checked={newForm.is_default_shipping} class="mr-2" />
            Set as default shipping
          </label>
        </div>
        <button onclick={addAddress} class="btn-primary mt-4">Add Address</button>
      </div>

      <!-- Addresses List -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {#each addresses as addr (addr.id)}
          <div class="card p-4 relative">
            {#if editingId === addr.id}
              <!-- Edit Form -->
              <div class="space-y-3">
                <input bind:value={editForm.street = addr.street} class="input" />
                <input bind:value={editForm.city = addr.city} class="input" />
                <input bind:value={editForm.postal_code = addr.postal_code} class="input" />
                <select bind:value={editForm.country = addr.country} class="input">
                  <option value="CH">Switzerland</option>
                  <option value="DE">Germany</option>
                  <option value="FR">France</option>
                  <option value="IT">Italy</option>
                </select>
                <div class="flex gap-2">
                  <button onclick={saveEdit} class="btn-primary text-xs px-3 py-1">Save</button>
                  <button onclick={cancelEdit} class="btn-secondary text-xs px-3 py-1">Cancel</button>
                </div>
              </div>
            {:else}
              <!-- View Mode -->
              <div class="space-y-2">
                {#if addr.label}
                  <h4 class="font-medium">{addr.label}</h4>
                {/if}
                <p class="text-sm opacity-80">{addr.street}</p>
                <p class="text-sm opacity-80">{addr.postal_code} {addr.city}</p>
                <p class="text-sm opacity-80">{addr.country}</p>
              </div>
              {#if addr.is_default_shipping}
                <div class="absolute top-3 right-3 badge badge-success">Default</div>
              {/if}
              <div class="flex gap-2 mt-4 pt-4 border-t">
                <button onclick={() => (editingId = addr.id, editForm = addr)} class="btn-secondary text-xs px-3 py-1 flex-1">Edit</button>
                <button onclick={() => makeDefault(addr.id)} class="btn-outline text-xs px-3 py-1 flex-1">
                  {addr.is_default_shipping ? 'Default' : 'Set Default'}
                </button>
                <button onclick={() => removeAddress(addr.id)} class="btn-danger text-xs px-3 py-1 flex-1">Delete</button>
              </div>
            {/if}
          </div>
        {/each}
      </div>
    </div>

    <!-- Payment -->
    <div class="card p-6">
      <h2 class="text-2xl font-semibold mb-4">Payment Information</h2>
      {#if user?.stripe_customer_id}
        <div class="badge badge-success p-4 rounded-lg text-center">
          <svg class="w-8 h-8 mb-2" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
          </svg>
          Payment method configured
        </div>
      {:else}
        <div class="text-center py-8">
          <p class="text-lg mb-4 opacity-80">No payment method added yet.</p>
          <button id="setup-stripe" class="btn-primary px-8 py-3 text-lg">Add Payment Method</button>
          <!-- Stripe stub -->
          <div id="stripe-element" class="mt-6 p-4 border rounded-lg hidden">
            <div id="card-element"></div>
            <button id="submit-card" class="btn-primary mt-4 w-full">Save Card</button>
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .gradient-text {
    background: linear-gradient(135deg, var(--primary-500) 0%, var(--primary-600) 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }
</style>