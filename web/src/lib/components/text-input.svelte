<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';

	let { value = $bindable(), ...props }: HTMLInputAttributes = $props();
	const reducedProps = $derived(() => {
		const classlessProps = { ...props };
		delete classlessProps.class;
		return classlessProps;
	});
</script>

<div class="relative h-12 w-full outline-none">
	<input
		class={[
			'text-primary-text-dark bg-background-secondary-dark h-full w-full rounded-2xl p-2 outline-none',
			'border-neutral-gray/40 border-1'
		]}
		type="text"
		bind:value
		{...reducedProps()}
	/>
</div>
