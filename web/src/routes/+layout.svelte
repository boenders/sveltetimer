<script lang="ts">
	import { browser } from '$app/environment';
	import { page } from '$app/state';
	import { Button } from '$lib/components';
	import { UserMenu } from '$lib/modules';
	import { m } from '$lib/paraglide/messages';
	import '../app.css';

	let { children } = $props();
	let isHomePage = $state(false);

	$effect(() => {
		isHomePage = page.url.pathname.includes('home');
	});
</script>

<!-- Page content -->
<div class="flex items-start justify-center">
	<div class="box-border w-screen p-4 xl:w-7xl">
		<div class="flex items-start justify-between">
			{#if isHomePage}
				<h1 class="text-primary-text-dark text-3xl font-bold">
					{m.app_name()}
				</h1>
			{:else}
				<div></div>
			{/if}
			<UserMenu />
		</div>
		{@render children()}
	</div>
</div>

<!-- Application background image-->
<img
	src="/background.svg"
	alt="background"
	class="absolute top-0 left-0 -z-50 h-screen w-screen object-cover"
/>
