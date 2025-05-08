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

	type ButtonType = 'primary' | 'secondary' | 'tertiary' | 'icon-circular' | 'no-border';

	let touched = $state(false);

	let {
		children,
		type = 'secondary',
		onclick = () => {},
		class: classList,
		large = false,
		loading = false,
		disabled = false
	}: {
		children: Snippet;
		type?: ButtonType;
		onclick?: () => void;
		class?: ClassValue | null;
		large?: boolean;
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
			'text-primary-text-light bg-primary',
			'dark:text-primary-text-dark',
			'hover:bg-primary/95',
			'box-border flex cursor-pointer items-center justify-center rounded-2xl',
			large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
			classList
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
{:else if type === 'secondary'}
	<GradientBorder class={['rounded-xl']}>
		<button
			class={[
				'text-primary flex cursor-pointer items-center justify-center rounded-xl',
				'bg-background-dark/25 box-border h-full w-full backdrop-blur-md',
				'hover:bg-background-secondary-dark/45',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				classList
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
	</GradientBorder>
{:else if type === 'tertiary'}
	<GradientBorder class={['rounded-xl']}>
		<button
			class={[
				'text-primary-text-dark flex cursor-pointer items-center justify-center rounded-xl',
				'bg-background-secondary-dark box-border h-full w-full',
				'hover:bg-background-secondary-dark/45',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				classList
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
	</GradientBorder>
{:else if type === 'icon-circular'}
	<GradientBorder circular={true} class="rounded-full">
		<button
			class={[
				classList,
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
{/if}
