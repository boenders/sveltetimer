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
	import FrostedBackground from './frosted-background.svelte';

	type ButtonType = 'primary' | 'secondary' | 'icon-circular' | 'icon-cubed-destructive';

	let touched = $state(false);

	let {
		children,
		type = 'secondary',
		onclick = () => {},
		class: classList,
		large = false,
		loading = false,
		disabled = false,
		renderAsDiv = false
	}: {
		children: Snippet;
		type?: ButtonType;
		onclick?: () => void;
		class?: ClassValue | null;
		large?: boolean;
		loading?: boolean;
		disabled?: boolean;
		renderAsDiv?: boolean;
	} = $props();

	const clicked = () => {
		onclick();
	};

	const styles = {
		primary: [
			'text-primary-text-light bg-primary transition-all duration-200 ease-out',
			'dark:text-primary-text-dark',
			'hover:bg-primary/95 hover:scale-[1.02]',
			'box-border flex cursor-pointer items-center justify-center rounded-2xl',
			large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
			'focus:outline-none focus-visible:outline-none',
			classList
		],
		secondary: [
			'text-secondary-text-light dark:text-secondary-text-dark relative flex',
			'cursor-pointer items-center justify-center rounded-2xl transition-all duration-200 ease-out',
			'box-border h-full w-full',
			'hover:scale-[1.02]',
			large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
			'focus:outline-none focus-visible:outline-none',
			classList
		],
		'icon-circular': [
			'text-primary-text relative box-border cursor-pointer p-1 transition-all duration-200 ease-out',
			'rounded-full hover:scale-[1.05]',
			'focus:outline-none focus-visible:outline-none',
			classList
		],
		'icon-cubed-destructive': [
			'text-primary-text relative box-border cursor-pointer p-2 transition-all',
			'duration-200 ease-out bg-negative rounded-2xl',
			'hover:scale-[1.05]',
			'focus:outline-none focus-visible:outline-none',
			classList
		]
	};
</script>

{#if renderAsDiv}
	<div class={styles[type]}>
		{#if type === 'secondary' || type === 'icon-circular'}
			<FrostedBackground class={type === 'icon-circular' ? 'rounded-full' : ''} />
		{/if}
		<p class="relative flex h-full w-full items-center justify-center">
			{#if loading}
				<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
				{@render children()}
			{:else}
				{@render children()}
			{/if}
		</p>
		{#if type !== 'primary'}
			<GradientBorder circular={type === 'icon-circular'} borderWidth={1} />
		{/if}
	</div>
{:else}
	<button class={styles[type]} onclick={clicked} disabled={disabled || loading}>
		{#if type === 'secondary' || type === 'icon-circular'}
			<FrostedBackground class={type === 'icon-circular' ? 'rounded-full' : ''} />
		{/if}
		<p class="relative flex h-full w-full items-center justify-center">
			{#if loading}
				<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
				{@render children()}
			{:else}
				{@render children()}
			{/if}
		</p>
		{#if type === 'secondary' || type === 'icon-circular'}
			<GradientBorder circular={type === 'icon-circular'} borderWidth={1} />
		{/if}
	</button>
{/if}
