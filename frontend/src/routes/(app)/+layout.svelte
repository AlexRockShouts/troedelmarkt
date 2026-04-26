<script lang="ts">
  import { user } from '$lib/stores/auth.js';

  export let data;
  user.set(data.user);
</script>

<div class="container-main">
  <slot />
</div>
