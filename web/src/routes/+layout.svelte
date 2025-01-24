<script lang="ts">
	import '../app.css';
  import { browser } from '$app/environment';
	import { type Component } from 'svelte';
  import AuthPlaceholder from '$lib/auth/auth-placeholder.svelte';
	let { children } = $props();

  let AuthComponent: Component = $state(AuthPlaceholder);
  if (browser) {
    import('$lib/auth/auth.svelte').then((imported) => {
      AuthComponent = imported.default;
    });
  }
</script>

<div class="w-screen h-screen flex flex-col justify-start items-start bg-white dark:bg-black">
  <div class="flex justify-center items-center w-full h-12 text-black dark:text-white text-2xl font-bold">
    Svelte Timer
  </div>

  {@render children()}

  {#if browser}
    <AuthComponent />
  {/if}
</div>

