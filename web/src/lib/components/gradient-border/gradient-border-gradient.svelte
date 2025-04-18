<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';

	const {
		children,
		class: classList
	}: {
		children: Snippet;
		class?: ClassValue | null;
	} = $props();
</script>

<div class={[classList, 'bg-gradient p-0.5']}>
	{@render children()}
</div>

<style lang="scss">
	.bg-gradient {
		background-image: conic-gradient(
			var(--color-background-secondary-dark) 0deg,
			var(--color-neutral-gray) 60deg,
			var(--color-background-secondary-dark) 110deg,
			var(--color-background-secondary-dark) 180deg,
			var(--color-neutral-gray) 245deg,
			var(--color-background-secondary-dark) 285deg
		);
		background-size: cover;
	}
</style>
