<script lang="ts">
  import { onMount } from 'svelte';
  import { itemsApi, type Item, type CreateItemPayload, type ItemSuggestions, type ItemImage, type SellerAgentConfig } from '$lib/api/items.js';
  import { t } from '$lib/i18n/index.js';

  export let data;

  type Step = 'photos' | 'details' | 'agent' | 'publish';

  let step: Step = 'photos';
  let item: Item | null = null;
  let suggestions: ItemSuggestions | null = null;
  let loading = false;
  let error = '';
  let useAI = true; // false = manual mode
  let isResume = false; // true when editing an existing draft

  // Photo upload state
  let files: File[] = [];
  let uploadedImages: ItemImage[] = [];
  let uploading = false;
  let analyzing = false;
  let uploadProgress = 0;

  // Detail form state
  let title = '';
  let description = '';
  let category = '';
  let subcategory = '';
  let condition = 'good';
  let askingPrice = 0;
  let minPrice = 0;
  let labels: string[] = [];
  let rarityScore = 0;
  let priceRangeMin = 0;
  let priceRangeMax = 0;
  let saveDisabled = false;

  // Agent config
  let strategy = 'balanced';
  let floorPrice = 0;
  let maxRounds = 5;
  let autoNegotiate = true;

  // AI chat refine
  type ChatMsg = { role: 'user' | 'assistant'; text: string };
  let chatMessages: ChatMsg[] = [];
  let chatInput = '';
  let chatSending = false;

  const categories = ['Electronics', 'Clothing', 'Furniture', 'Books', 'Sports', 'Toys', 'Art', 'Jewelry', 'Vehicles', 'Home', 'Garden', 'Other'];
  const conditions = ['new', 'like_new', 'good', 'fair', 'poor'];

  async function sendChatMessage() {
    const msg = chatInput.trim();
    if (!msg || !item) return;
    chatMessages = [...chatMessages, { role: 'user', text: msg }];
    chatInput = '';
    chatSending = true;
    error = '';
    try {
      const updated = await itemsApi.refine(item.ID, msg);
      if (updated) {
        title = updated.title || title;
        description = updated.description || description;
        category = updated.category || category;
        subcategory = updated.subcategory || subcategory;
        condition = updated.condition || condition;
        askingPrice = updated.asking_price || askingPrice;
        minPrice = updated.min_acceptable_price || minPrice;
        labels = updated.labels || labels;
        rarityScore = updated.rarity_score || rarityScore;
      }
      chatMessages = [...chatMessages, { role: 'assistant', text: $t('wizard.chat_updated') }];
    } catch (e: unknown) {
      chatMessages = [...chatMessages, { role: 'assistant', text: $t('wizard.chat_error') + (e as Error).message }];
    } finally {
      chatSending = false;
    }
  }

  // Resume editing an existing draft
  onMount(async () => {
    const id = data.editId;
    if (!id) return;
    isResume = true;
    loading = true;
    try {
      const existing = await itemsApi.get(id);
      if (!existing) {
        error = $t('wizard.item_not_found');
        loading = false;
        return;
      }
      if (existing.Status !== 'draft') {
        error = $t('wizard.already_published');
        loading = false;
        return;
      }
      item = existing;
      title = existing.Title !== 'Draft listing' ? existing.Title : '';
      description = existing.Description || '';
      category = existing.Category !== 'Other' ? existing.Category : '';
      subcategory = existing.Subcategory || '';
      condition = existing.Condition || 'good';
      askingPrice = existing.AskingPrice > 0.01 ? existing.AskingPrice : 0;
      minPrice = existing.MinAcceptablePrice || 0;
      labels = existing.AITags || [];
      rarityScore = existing.RarityScore || 0;
      priceRangeMin = existing.PriceRangeMin || 0;
      priceRangeMax = existing.PriceRangeMax || 0;
      uploadedImages = existing.Images || [];
      // Load agent config
      try {
        const cfg = await itemsApi.getAgentConfig(id);
        if (cfg) {
          strategy = cfg.strategy || 'balanced';
          floorPrice = cfg.min_price || minPrice;
          maxRounds = cfg.max_negotiation_rounds || maxRounds;
          autoNegotiate = cfg.auto_negotiate ?? true;
        }
      } catch { /* use defaults */ }
      // Jump to details step since photos are already uploaded
      if (uploadedImages.length > 0) {
        step = title ? 'details' : 'photos';
      }
      useAI = false; // don't show AI suggested badges for existing edits
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      loading = false;
    }
  });

  function handleFiles(e: Event) {
    const input = e.target as HTMLInputElement;
    if (input.files) files = [...files, ...Array.from(input.files)];
    error = '';
  }

  function removeFile(i: number) {
    files.splice(i, 1);
    files = files;
  }

  async function uploadAndAnalyze() {
    if (files.length === 0 && !item) {
      error = $t('wizard.select_photo');
      return;
    }
    uploading = true;
    error = '';
    try {
      if (!item) {
        // Create draft item with placeholder data
        item = await itemsApi.create({ title: '', description: '', category: '', condition: '', asking_price: 0 });
      }
      // Upload photos
      for (let i = 0; i < files.length; i++) {
        uploadProgress = i + 1;
        const img = await itemsApi.uploadImage(item.ID, files[i]);
        uploadedImages = [...uploadedImages, img];
      }
      files = [];
      // Refresh item to get AI data from first-image analysis
      item = await itemsApi.get(item.ID);
      // Run comprehensive AI analysis on all images
      analyzing = true;
      suggestions = await itemsApi.analyze(item.ID);
      if (suggestions && !isResume) {
        applySuggestions();
        // Push AI follow-up questions into chat
        if (suggestions.follow_up_questions?.length) {
          const questionLines = suggestions.follow_up_questions.map((q, i) => `${i + 1}. ${q}`).join('\n');
          chatMessages = [{ role: 'assistant', text: `I analyzed your photos. To make your listing more accurate, can you answer these questions?\n\n${questionLines}` }];
        }
      }
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      uploading = false;
      analyzing = false;
    }
  }

  function applySuggestions() {
    if (!suggestions) return;
    title = suggestions.title || '';
    description = suggestions.description || '';
    category = suggestions.category || '';
    subcategory = suggestions.subcategory || '';
    condition = suggestions.condition || 'good';
    askingPrice = suggestions.asking_price || 0;
    minPrice = suggestions.min_acceptable_price || 0;
    labels = suggestions.labels || [];
    rarityScore = suggestions.rarity_score || 0;
    if (suggestions.asking_price) floorPrice = Math.round(suggestions.asking_price * 0.7 * 100) / 100;
    // Pre-fill agent floor price
    floorPrice = suggestions.min_acceptable_price || Math.round((suggestions.asking_price || 0) * 0.7 * 100) / 100;
    priceRangeMin = item?.PriceRangeMin || 0;
    priceRangeMax = item?.PriceRangeMax || 0;
  }

  function startManualMode() {
    useAI = false;
    title = '';
    description = '';
    category = '';
    subcategory = '';
    condition = 'good';
    askingPrice = 0;
    minPrice = 0;
    labels = [];
    goToStep('details');
  }

  function goToStep(s: Step) {
    error = '';
    step = s;
    // Load agent config when entering agent step
    if (s === 'agent' && item) {
      loadAgentConfig();
    }
  }

  async function saveDetails() {
    if (!item) return;
    saveDisabled = true;
    error = '';
    try {
      const payload: CreateItemPayload = {
        title,
        description,
        category,
        subcategory: subcategory || undefined,
        condition,
        asking_price: askingPrice,
        min_acceptable_price: minPrice || undefined
      };
      await itemsApi.update(item.ID, payload);
      item = await itemsApi.get(item.ID);
      goToStep('agent');
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      saveDisabled = false;
    }
  }

  async function loadAgentConfig() {
    if (!item) return;
    try {
      const cfg = await itemsApi.getAgentConfig(item.ID);
      if (cfg) {
        strategy = cfg.strategy || 'balanced';
        floorPrice = cfg.min_price || floorPrice;
        maxRounds = cfg.max_negotiation_rounds || 5;
        autoNegotiate = cfg.auto_negotiate ?? true;
      }
    } catch { /* use defaults */ }
  }

  async function saveAgent() {
    if (!item) return;
    loading = true;
    error = '';
    try {
      await itemsApi.updateAgentConfig(item.ID, {
        min_price: floorPrice,
        max_negotiation_rounds: maxRounds,
        auto_negotiate: autoNegotiate,
        strategy
      });
      goToStep('publish');
    } catch (e: unknown) {
      error = (e as Error).message;
    } finally {
      loading = false;
    }
  }

  async function publish() {
    if (!item) return;
    loading = true;
    error = '';
    try {
      await itemsApi.publish(item.ID);
      window.location.href = '/sell';
    } catch (e: unknown) {
      error = (e as Error).message;
      loading = false;
    }
  }

  function formatChf(n: number): string {
    return 'CHF ' + n.toFixed(2);
  }
</script>

<svelte:head><title>{$t('items.new')} — curiositytrove</title></svelte:head>

<div class="max-w-3xl mx-auto">
  <!-- Progress steps -->
  <div class="flex items-center justify-center mb-10 gap-1 text-sm">
    {#each ['photos', 'details', 'agent', 'publish'] as s, i}
      <button
        on:click={() => (s === 'details' || s === 'agent' || s === 'publish') && item && goToStep(s as Step)}
        class="flex items-center gap-1.5 px-3 py-1.5 rounded-full transition-colors"
        class:bg-primary-600={step === s}
        class:text-white={step === s}
        class:bg-primary-50={step !== s && ((s === 'details' || s === 'agent' || s === 'publish') && item)}
        class:text-primary-700={step !== s && ((s === 'details' || s === 'agent' || s === 'publish') && item)}
        class:text-gray-400={step !== s && !((s === 'details' || s === 'agent' || s === 'publish') && item)}
        class:font-semibold={step === s}
        disabled={!(s === 'photos' || (item && (s === 'details' || s === 'agent' || s === 'publish')))}
      >
        <span class="w-5 h-5 rounded-full border flex items-center justify-center text-xs"
          class:border-white={step === s}
          class:border-primary-600={step !== s}
          class:border-gray-300={step !== s && !item}
        >{i + 1}</span>
        {s === 'photos' ? $t('wizard.photos') : s === 'details' ? $t('wizard.details') : s === 'agent' ? $t('wizard.agent') : $t('wizard.publish')}
      </button>
      {#if i < 3}
        <span class="text-gray-300">→</span>
      {/if}
    {/each}
  </div>

  {#if error}
    <div class="mb-6 p-4 bg-red-50 border border-red-200 text-red-700 rounded-lg text-sm">{error}</div>
  {/if}

  <!-- STEP 1: UPLOAD PHOTOS -->
  {#if step === 'photos'}
    <div class="bg-white rounded-xl shadow-sm border p-8">
      <h2 class="text-2xl font-bold text-gray-900 mb-2">
        {isResume ? $t('wizard.edit_photos') : $t('wizard.upload_photos')}
      </h2>
      <p class="text-gray-500 mb-8">
        {isResume
          ? $t('wizard.edit_photos_desc')
          : $t('wizard.upload_photos_desc')}
      </p>

      {#if loading}
        <div class="text-center py-12">
          <div class="inline-block w-10 h-10 border-4 border-primary-200 border-t-primary-600 rounded-full animate-spin mb-3"></div>
          <p class="text-gray-500">{$t('wizard.loading')}</p>
        </div>
      {:else if uploading || analyzing}
        <div class="text-center py-12">
          <div class="inline-block w-12 h-12 border-4 border-primary-200 border-t-primary-600 rounded-full animate-spin mb-4"></div>
          <p class="text-gray-700 font-medium">
            {uploading ? $t('wizard.uploading', { values: { current: uploadProgress, total: files.length } }) : $t('wizard.analyzing')}
          </p>
          <p class="text-gray-400 text-sm mt-1">{$t('wizard.analyzing_hint')}</p>
        </div>
      {:else if suggestions && !isResume}
        <!-- AI results (new item only) -->
        <div class="bg-primary-50 rounded-xl p-6 border border-primary-100">
          <div class="flex items-center gap-2 mb-4">
            <span class="text-2xl">🤖</span>
            <h3 class="text-lg font-bold text-primary-800">{$t('wizard.ai_complete')}</h3>
          </div>
          <div class="grid grid-cols-2 gap-4 text-sm mb-6">
            <div>
              <span class="text-gray-500">{$t('item.suggested_title')}</span>
              <p class="font-medium text-gray-900">{suggestions.title}</p>
            </div>
            <div>
              <span class="text-gray-500">{$t('items.category')}</span>
              <p class="font-medium text-gray-900">{suggestions.category}{suggestions.subcategory ? ` · ${suggestions.subcategory}` : ''}</p>
            </div>
            <div>
              <span class="text-gray-500">{$t('items.condition')}</span>
              <p class="font-medium text-gray-900 capitalize">{suggestions.condition.replace('_', ' ')}</p>
            </div>
            <div>
              <span class="text-gray-500">{$t('items.price_range')}</span>
              <p class="font-medium text-gray-900">{formatChf(suggestions.min_acceptable_price)} – {formatChf(suggestions.asking_price)}</p>
            </div>
            <div>
              <span class="text-gray-500">{$t('item.rarity_label')}</span>
              <p class="font-medium text-gray-900">{(suggestions.rarity_score * 100).toFixed(0)}%</p>
            </div>
            <div>
              <span class="text-gray-500">{$t('item.ai_labels')}</span>
              <div class="flex flex-wrap gap-1 mt-1">
                {#each suggestions.labels as label}
                  <span class="px-2 py-0.5 bg-primary-100 text-primary-700 text-xs rounded-full">{label}</span>
                {/each}
              </div>
            </div>
          </div>
          <div class="flex gap-3">
            <button on:click={() => goToStep('details')} class="btn-primary flex-1">{$t('wizard.review_edit')} →</button>
            <button on:click={startManualMode} class="btn-secondary">{$t('wizard.start_manual')}</button>
          </div>
        </div>
      {:else}
        <!-- Show existing photos (resume) or upload area -->
        {#if uploadedImages.length > 0}
          <div class="mb-6">
            <h3 class="font-semibold text-gray-700 mb-3">{uploadedImages.length === 1 ? $t('wizard.photos_uploaded', { values: { n: uploadedImages.length } }) : $t('wizard.photos_uploaded_plural', { values: { n: uploadedImages.length } })}</h3>
            <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
              {#each uploadedImages as img}
                <img src={img.url} alt="" class="w-full h-32 object-cover rounded-lg border" />
              {/each}
            </div>
          </div>
        {/if}

        <!-- Upload area (always show) -->
        <label
          class="block border-2 border-dashed border-gray-300 rounded-xl p-8 text-center cursor-pointer hover:border-primary-400 hover:bg-primary-50/30 transition-all"
          on:dragover={(e) => e.preventDefault()}
          on:drop={(e) => { e.preventDefault(); files = [...files, ...Array.from(e.dataTransfer?.files || [])]; files = files; }}
        >
          <input type="file" multiple accept="image/*" class="hidden" on:change={handleFiles} />
          <div class="text-3xl mb-2">{isResume ? '📸' : '📸'}</div>
          <p class="font-medium text-gray-700">{isResume ? $t('wizard.add_more_photos') : $t('wizard.drop_photos')}</p>
          <p class="text-sm text-gray-400 mt-1">{$t('wizard.formats')}</p>
        </label>

        {#if files.length > 0}
          <div class="mt-4">
            <h4 class="text-sm font-medium text-gray-600 mb-2">{files.length === 1 ? $t('wizard.new_photos', { values: { n: files.length } }) : $t('wizard.new_photos_plural', { values: { n: files.length } })}</h4>
            <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3 mb-4">
              {#each files as file, i}
                <div class="relative group">
                  <img src={URL.createObjectURL(file)} alt="" class="w-full h-32 object-cover rounded-lg border" />
                  <button
                    on:click={() => removeFile(i)}
                    class="absolute top-1 right-1 w-6 h-6 bg-red-500 text-white rounded-full flex items-center justify-center text-xs opacity-0 group-hover:opacity-100 transition-opacity"
                  >×</button>
                </div>
              {/each}
            </div>
          </div>
        {/if}

        <div class="flex gap-3 mt-6">
          {#if files.length > 0}
            <button on:click={uploadAndAnalyze} disabled={uploading} class="btn-primary flex-1">
              {uploading ? $t('wizard.uploading', { values: { current: uploadProgress, total: files.length } }) : analyzing ? $t('wizard.analyzing') : $t('wizard.upload_analyze')}
            </button>
          {:else if isResume && uploadedImages.length > 0}
            <button on:click={() => goToStep('details')} class="btn-primary flex-1">{$t('wizard.continue')} →</button>
          {/if}
          {#if !isResume}
            <button on:click={startManualMode} disabled={uploading || files.length === 0} class="btn-secondary">
              {$t('wizard.start_manual')}
            </button>
          {/if}
        </div>
      {/if}
    </div>
  {/if}

  <!-- STEP 2: REVIEW DETAILS -->
  {#if step === 'details' && item}
    <div class="grid grid-cols-1 lg:grid-cols-[1fr_320px] gap-6 items-start">
      <!-- Left: form -->
      <div class="bg-white rounded-xl shadow-sm border p-8">
        <h2 class="text-2xl font-bold text-gray-900 mb-2">
          {useAI ? $t('wizard.review_ai') : $t('wizard.describe_item')}
        </h2>
        <p class="text-gray-500 mb-8">
          {useAI ? $t('wizard.review_ai_desc') : $t('wizard.describe_item_desc')}
        </p>

        {#if useAI}
          <button on:click={applySuggestions} class="text-sm text-primary-600 hover:text-primary-700 mb-6 inline-flex items-center gap-1">
            ↻ {$t('wizard.reset_ai')}
          </button>
        {/if}

        <div class="space-y-5">
          <div class="form-group">
            <label class="form-label">
              {$t('items.title')} *
              {#if useAI}<span class="ml-2 px-2 py-0.5 text-xs bg-primary-100 text-primary-700 rounded-full">{$t('wizard.ai_suggested')}</span>{/if}
            </label>
            <input class="input" bind:value={title} placeholder={$t('wizard.title_placeholder')} />
          </div>

          <div class="form-group">
            <label class="form-label">
              {$t('items.description')}
              {#if useAI}<span class="ml-2 px-2 py-0.5 text-xs bg-primary-100 text-primary-700 rounded-full">{$t('wizard.ai_suggested')}</span>{/if}
            </label>
            <textarea class="input" rows={5} bind:value={description} placeholder={$t('wizard.desc_placeholder')}></textarea>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div class="form-group">
              <label class="form-label">
                {$t('items.category')} *
                {#if useAI}<span class="ml-2 px-2 py-0.5 text-xs bg-primary-100 text-primary-700 rounded-full">{$t('wizard.ai_suggested')}</span>{/if}
              </label>
              <select class="select" bind:value={category}>
                <option value="">{$t('wizard.select_category')}</option>
                {#each categories as c}
                  <option value={c}>{c}</option>
                {/each}
              </select>
              {#if category}
                <input class="input mt-2" bind:value={subcategory} placeholder={$t('wizard.subcategory_placeholder')} />
              {/if}
            </div>

            <div class="form-group">
              <label class="form-label">
                {$t('items.condition')} *
                {#if useAI}<span class="ml-2 px-2 py-0.5 text-xs bg-primary-100 text-primary-700 rounded-full">{$t('wizard.ai_suggested')}</span>{/if}
              </label>
              <select class="select" bind:value={condition}>
                {#each conditions as c}
                  <option value={c}>{$t(`items.condition.${c}`)}</option>
                {/each}
              </select>
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div class="form-group">
              <label class="form-label">
                {$t('items.price')} (CHF) *
                {#if useAI}<span class="ml-2 px-2 py-0.5 text-xs bg-primary-100 text-primary-700 rounded-full">{$t('wizard.ai_suggested')}</span>{/if}
              </label>
              <input class="input" type="number" bind:value={askingPrice} min="0" step="0.01" placeholder={$t('wizard.price_placeholder')} />
            </div>

            <div class="form-group">
              <label class="form-label">
                {$t('items.min_price')} (CHF)
                {#if useAI}<span class="ml-2 px-2 py-0.5 text-xs bg-primary-100 text-primary-700 rounded-full">{$t('wizard.ai_suggested')}</span>{/if}
              </label>
              <input class="input" type="number" bind:value={minPrice} min="0" step="0.01" placeholder={$t('wizard.min_price_placeholder')} />
            </div>
          </div>

          {#if labels.length > 0}
            <div class="form-group">
              <label class="form-label">
                {$t('item.tags_header')}
                {#if useAI}<span class="ml-2 px-2 py-0.5 text-xs bg-primary-100 text-primary-700 rounded-full">{$t('wizard.ai_suggested')}</span>{/if}
              </label>
              <div class="flex flex-wrap gap-2">
                {#each labels as label}
                  <span class="px-3 py-1 bg-gray-100 text-gray-700 text-sm rounded-full">{label}</span>
                {/each}
              </div>
            </div>
          {/if}

          <div class="flex gap-3 pt-4">
            <button on:click={() => goToStep('photos')} class="btn-secondary">← {$t('wizard.back')}</button>
            <button on:click={saveDetails} disabled={saveDisabled || !title || !category || askingPrice <= 0} class="btn-primary flex-1">
              {saveDisabled ? $t('wizard.saving') : $t('wizard.save_continue')}
            </button>
          </div>
        </div>
      </div>

      <!-- Right: AI chat panel -->
      <div class="bg-white rounded-xl shadow-sm border flex flex-col h-[600px] lg:sticky lg:top-24">
        <div class="p-4 border-b border-gray-100 flex items-center gap-2">
          <span class="text-lg">🤖</span>
          <span class="font-semibold text-gray-900 text-sm">{$t('wizard.ai_assistant')}</span>
        </div>
        <div class="flex-1 overflow-y-auto p-4 space-y-3">
          {#if chatMessages.length === 0}
            <div class="text-center text-gray-400 text-sm py-8">
              <p>{$t('wizard.chat_hint')}</p>
              <p class="mt-2 text-xs">Example: <em>{$t('wizard.chat_example')}</em></p>
            </div>
          {:else}
            {#each chatMessages as msg}
              <div class="flex {msg.role === 'user' ? 'justify-end' : ''}">
                <div class="max-w-[85%] rounded-xl px-3 py-2 text-sm {msg.role === 'user' ? 'bg-primary-600 text-white rounded-br-sm' : 'bg-gray-100 text-gray-800 rounded-bl-sm'}">
                  {msg.text}
                </div>
              </div>
            {/each}
          {/if}
          {#if chatSending}
            <div class="flex justify-start">
              <div class="bg-gray-100 rounded-xl px-3 py-2 text-sm text-gray-400 animate-pulse">{$t('wizard.chat_thinking')}</div>
            </div>
          {/if}
        </div>
        <form on:submit|preventDefault={sendChatMessage} class="p-3 border-t border-gray-100 flex gap-2">
          <input
            bind:value={chatInput}
            placeholder={$t('wizard.chat_placeholder')}
            class="flex-1 px-3 py-2 text-sm border border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
            disabled={chatSending}
          />
          <button type="submit" disabled={chatSending || !chatInput.trim()} class="px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-lg hover:bg-primary-700 disabled:opacity-50 transition-colors">
            {$t('wizard.chat_send')}
          </button>
        </form>
      </div>
    </div>
  {/if}

  <!-- STEP 3: AGENT CONFIG -->
  {#if step === 'agent' && item}
    <div class="bg-white rounded-xl shadow-sm border p-8">
      <h2 class="text-2xl font-bold text-gray-900 mb-2">{$t('agent.seller.setup')}</h2>
      <p class="text-gray-500 mb-8">
        {$t('agent.seller.config_desc')}
      </p>

      <div class="space-y-5">
        <div class="form-group">
          <label class="form-label">{$t('agent.seller.strategy')}</label>
          <select class="select" bind:value={strategy}>
            <option value="aggressive">{$t('agent.seller.strategy.aggressive')}</option>
            <option value="balanced">{$t('agent.seller.strategy.balanced')}</option>
            <option value="flexible">{$t('agent.seller.strategy.flexible')}</option>
          </select>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
          <div class="form-group">
            <label class="form-label">{$t('agent.seller.hard_floor')}</label>
            <input class="input" type="number" bind:value={floorPrice} min="0" step="0.01" placeholder="Absolute minimum the agent can accept" />
            <p class="text-xs text-gray-400 mt-1">{$t('agent.seller.hard_floor_hint')}</p>
          </div>

          <div class="form-group">
            <label class="form-label">{$t('agent.seller.max_rounds')}</label>
            <input class="input" type="number" bind:value={maxRounds} min="1" max="10" />
            <p class="text-xs text-gray-400 mt-1">{$t('agent.seller.max_rounds_hint')}</p>
          </div>
        </div>

        <div class="form-group">
          <label class="flex items-center gap-3 cursor-pointer">
            <input type="checkbox" bind:checked={autoNegotiate} class="w-5 h-5" />
            <span class="text-sm font-medium text-gray-700">{autoNegotiate ? $t('agent.seller.auto_desc_on') : $t('agent.seller.auto_desc_off')}</span>
          </label>
        </div>

        <div class="flex gap-3 pt-4">
          <button on:click={() => goToStep('details')} class="btn-secondary">← {$t('wizard.back')}</button>
          <button on:click={saveAgent} disabled={loading} class="btn-primary flex-1">
            {loading ? $t('wizard.saving') : $t('wizard.save_agent')}
          </button>
        </div>
      </div>
    </div>
  {/if}

  <!-- STEP 4: PUBLISH -->
  {#if step === 'publish' && item}
    <div class="bg-white rounded-xl shadow-sm border p-8">
      <h2 class="text-2xl font-bold text-gray-900 mb-2">{$t('items.publish')}</h2>
      <p class="text-gray-500 mb-8">{$t('wizard.publish_review')}</p>

      <div class="bg-gray-50 rounded-xl p-6 space-y-3 text-sm">
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_title')}</span>
          <span class="font-medium text-gray-900 text-right max-w-xs">{title || item.Title}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_category')}</span>
          <span class="font-medium text-gray-900">{category || item.Category}{subcategory ? ` · ${subcategory}` : ''}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_condition')}</span>
          <span class="font-medium text-gray-900 capitalize">{(condition || item.Condition).replace('_', ' ')}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_asking_price')}</span>
          <span class="font-bold text-gray-900">{formatChf(askingPrice || item.AskingPrice)}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_min_price')}</span>
          <span class="font-medium text-gray-900">{formatChf(minPrice || item.MinAcceptablePrice)}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_strategy')}</span>
          <span class="font-medium text-gray-900 capitalize">{strategy}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_negotiation')}</span>
          <span class="font-medium text-gray-900">{autoNegotiate ? $t('wizard.review_auto') : $t('wizard.review_manual')} · {maxRounds} rounds</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">{$t('wizard.review_photos')}</span>
          <span class="font-medium text-gray-900">{$t('wizard.review_uploaded', { values: { n: uploadedImages.length || item.Images?.length || 0 } })}</span>
        </div>
      </div>

      <div class="flex gap-3 pt-6">
        <button on:click={() => goToStep('agent')} class="btn-secondary">← {$t('wizard.back')}</button>
        <button on:click={publish} disabled={loading} class="btn-primary flex-1 text-lg">
          {loading ? $t('wizard.publishing') : '🚀 ' + $t('wizard.publish_button')}
        </button>
      </div>
    </div>
  {/if}
</div>
