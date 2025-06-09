<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';
	import GradientBorder from './gradient-border.svelte';

	let {
		value = $bindable(),
		options,
		label,
		onChange,
		class: classList
	}: {
		value?: string;
		options: string[];
		label: Snippet<[option: string, active: boolean]>;
		onChange?: (newvalue: string) => void;
		class?: ClassValue;
	} = $props();

	const newValueSelected = (newValue: string) => {
		value = newValue;
		onChange?.(newValue);
	};
</script>

<div
	class={[
		'relative flex flex-row flex-wrap items-center justify-between gap-1 p-2',
		'bg-background-secondary-light/50 dark:bg-background-secondary-dark/50 rounded-2xl',
		classList
	]}
>
	{#each options as option (option)}
		<button class="group" data-active={value === option} onclick={() => newValueSelected(option)}>
			{@render label(option, value === option)}
		</button>
	{/each}
	<GradientBorder borderRadius={16} />
</div>
