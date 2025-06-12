<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	let { class: classList, isModal = false }: { class?: ClassValue | null; isModal?: boolean } =
		$props();
</script>

<div
	class={[
		'absolute left-0 top-0 h-full w-full rounded-2xl transition-all duration-200 ease-out',
		isModal
			? 'bg-background-light/50 dark:bg-background-dark/50 backdrop-blur-2xl'
			: 'bg-background-light/25 dark:bg-background-dark/25 group-hover:bg-background-light/35 dark:group-hover:bg-background-dark/35 backdrop-blur-lg',

		classList
	]}
></div>
