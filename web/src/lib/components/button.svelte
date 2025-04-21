<!--
@component
Button component supporting a primary and secondary design. Only one primary button
should be visible at one time to the user.
- The primary button is filled with the accent color at 100% opacity.
- The secondary button is using the transparent card design.
-->
<script lang="ts">
	import { type Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';
	import { GradientBorder } from './gradient-border';

	type ButtonType = 'primary' | 'secondary' | 'icon-circular';

	let {
		children,
		type = 'secondary',
		onclick = () => {},
		class: classList
	}: {
		children: Snippet;
		type?: ButtonType;
		onclick?: () => void;
		class?: ClassValue | null;
	} = $props();
</script>

{#if type === 'primary'}
	<button
		class={[
			classList,
			'bg-primary text-primary-text-light dark:text-primary-text-dark ' +
				'box-border cursor-pointer rounded-2xl px-8 py-4 text-2xl font-bold'
		]}
		{onclick}
	>
		{@render children()}
	</button>
{:else if type === 'secondary'}
	<GradientBorder.Gradient class={[classList, 'rounded-xl']}>
		<GradientBorder.BackgroundOverlay class="flex items-center justify-center rounded-xl">
			<button
				class={[
					'text-primary cursor-pointer px-8 py-4 text-2xl font-bold',
					'bg-background-dark/25 box-border h-full w-full backdrop-blur-md',
					'hover:bg-background-secondary-dark/45 rounded-xl'
				]}
				{onclick}
			>
				{@render children()}
			</button>
		</GradientBorder.BackgroundOverlay>
	</GradientBorder.Gradient>
{:else}
	<GradientBorder.Gradient class={[classList, 'rounded-full']}>
		<GradientBorder.BackgroundOverlay class="flex items-center justify-center rounded-full">
			<button
				class={[
					'text-primary-text box-border h-full w-full cursor-pointer p-2',
					'bg-background-dark/25 rounded-full backdrop-blur-md',
					'hover:bg-background-secondary-dark/45'
				]}
				{onclick}
			>
				{@render children()}
			</button>
		</GradientBorder.BackgroundOverlay>
	</GradientBorder.Gradient>
{/if}
