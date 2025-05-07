<!--
@component
Button component supporting a primary, secondary and no-border design. Only one primary button
should be visible at one time to the user.
- The primary button is filled with the accent color at 100% opacity.
- The secondary button is using the transparent card design.
-->
<script lang="ts">
	import { type Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';
	import { GradientBorder } from '.';

	type ButtonType = 'primary' | 'secondary' | 'icon-circular' | 'no-border';

	let touched = $state(false);

	let {
		children,
		type = 'secondary',
		onclick = () => {},
		class: classList,
		loading = false,
		disabled = false
	}: {
		children: Snippet;
		type?: ButtonType;
		onclick?: () => void;
		class?: ClassValue | null;
		loading?: boolean;
		disabled?: boolean;
	} = $props();

	const mouseClicked = (event: Event) => {
		event?.preventDefault();
		if (touched) return;
		onclick();
	};
	const touchStarted = () => {
		touched = true;
	};
	const clicked = () => {
		touched = false;
		onclick();
	};
</script>

{#if type === 'primary'}
	<button
		class={[
			classList,
			'text-primary-text-light bg-primary',
			'dark:text-primary-text-dark',
			'hover:bg-primary/95',
			'box-border cursor-pointer rounded-2xl px-8 py-4 text-2xl font-bold'
		]}
		onmousedown={mouseClicked}
		ontouchstart={touchStarted}
		onclick={clicked}
		disabled={disabled || loading}
	>
		{#if loading}
			<span class="loading loading-spinner loading-sm"></span>
		{:else}
			{@render children()}
		{/if}
	</button>
{:else if type === 'secondary'}
	<GradientBorder class={[classList, 'rounded-xl']}>
		<button
			class={[
				'text-primary cursor-pointer rounded-xl px-8 py-4 text-2xl font-bold',
				'bg-background-dark/25 box-border h-full w-full backdrop-blur-md',
				'hover:bg-background-secondary-dark/45'
			]}
			onmousedown={mouseClicked}
			ontouchstart={touchStarted}
			onclick={clicked}
			disabled={disabled || loading}
		>
			{#if loading}
				<span class="loading loading-spinner loading-sm"></span>
			{:else}
				{@render children()}
			{/if}
		</button>
	</GradientBorder>
{:else if type === 'icon-circular'}
	<GradientBorder circular={true} class={[classList, 'rounded-full']}>
		<button
			class={[
				'text-primary-text box-border h-full w-full cursor-pointer p-2',
				'bg-background-dark/25 rounded-full backdrop-blur-md',
				'hover:bg-background-secondary-dark/45'
			]}
			onmousedown={mouseClicked}
			ontouchstart={touchStarted}
			onclick={clicked}
			{disabled}
		>
			{@render children()}
		</button>
	</GradientBorder>
{:else}
	<button
		class={[
			classList,
			'text-primary-text dark:text-primary-text  box-border flex cursor-pointer items-center',
			'justify-center px-8 py-4 text-xl font-bold'
		]}
		onmousedown={mouseClicked}
		ontouchstart={touchStarted}
		onclick={clicked}
		disabled={disabled || loading}
	>
		{#if loading}
			<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
			{@render children()}
		{:else}
			{@render children()}
		{/if}
	</button>
{/if}
