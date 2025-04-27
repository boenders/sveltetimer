<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { GradientBorder } from '.';

	const { value = $bindable(), ...props }: HTMLInputAttributes = $props();
	const reducedProps = $derived(() => {
		const classlessProps = { ...props };
		delete classlessProps.class;
		return classlessProps;
	});
</script>

<GradientBorder.Gradient class={['w-full rounded-xl', props.class]}>
	<input
		class={['text-primary-text-dark bg-background-secondary-dark w-full rounded-xl p-2']}
		type="text"
		{...reducedProps()}
	/>
</GradientBorder.Gradient>
