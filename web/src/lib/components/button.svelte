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

	type ButtonType =
		| 'primary'
		| 'secondary'
		| 'tertiary'
		| 'icon-circular'
		| 'icon-cubed-destructive';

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
</script>

{#if type === 'primary'}
	{#if renderAsDiv}
		<div
			class={[
				'text-primary-text-light bg-primary transition-all duration-200 ease-out',
				'dark:text-primary-text-dark',
				'hover:bg-primary/95 hover:scale-[1.02]',
				'box-border flex cursor-pointer items-center justify-center rounded-2xl',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				'focus:outline-none focus-visible:outline-none',
				classList
			]}
		>
			{#if loading}
				<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
				{@render children()}
			{:else}
				{@render children()}
			{/if}
		</div>
	{:else}
		<button
			class={[
				'text-primary-text-light bg-primary transition-all duration-200 ease-out',
				'dark:text-primary-text-dark',
				'hover:bg-primary/95 hover:scale-[1.02]',
				'box-border flex cursor-pointer items-center justify-center rounded-2xl',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				'focus:outline-none focus-visible:outline-none',
				classList
			]}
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
{:else if type === 'secondary'}
	{#if renderAsDiv}
		<div
			class={[
				'text-primary relative flex cursor-pointer items-center justify-center rounded-xl transition-all duration-200 ease-out',
				'bg-background-dark/25 box-border h-full w-full backdrop-blur-md',
				'hover:bg-background-secondary-dark/45 hover:scale-[1.02]',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				'focus:outline-none focus-visible:outline-none',
				classList
			]}
		>
			{#if loading}
				<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
				{@render children()}
			{:else}
				{@render children()}
			{/if}
			<GradientBorder borderWidth={1} />
		</div>
	{:else}
		<button
			class={[
				classList,
				'text-primary relative flex cursor-pointer items-center justify-center rounded-xl transition-all duration-200 ease-out',
				'bg-background-dark/25 box-border h-full w-full backdrop-blur-md',
				'hover:bg-background-secondary-dark/45 hover:scale-[1.02]',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				'focus:outline-none focus-visible:outline-none'
			]}
			onclick={clicked}
			disabled={disabled || loading}
		>
			{#if loading}
				<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
				{@render children()}
			{:else}
				{@render children()}
			{/if}
			<GradientBorder borderWidth={1} />
		</button>
	{/if}
{:else if type === 'tertiary'}
	{#if renderAsDiv}
		<div
			class={[
				'text-primary-text-dark relative flex cursor-pointer items-center justify-center rounded-xl transition-all duration-200 ease-out',
				'bg-background-secondary-dark box-border h-full w-full',
				'hover:bg-background-secondary-dark/45 hover:scale-[1.02]',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				'focus:outline-none focus-visible:outline-none',
				classList
			]}
		>
			{#if loading}
				<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
				{@render children()}
			{:else}
				{@render children()}
			{/if}
			<GradientBorder borderWidth={1} />
		</div>
	{:else}
		<button
			class={[
				classList,
				'text-primary-text-dark relative flex cursor-pointer items-center justify-center rounded-xl transition-all duration-200 ease-out',
				'bg-background-secondary-dark box-border h-full w-full',
				'hover:bg-background-secondary-dark/45 hover:scale-[1.02]',
				large ? 'px-8 py-4 text-2xl font-bold' : 'px-4 py-2 text-lg font-semibold',
				'focus:outline-none focus-visible:outline-none'
			]}
			onclick={clicked}
			disabled={disabled || loading}
		>
			{#if loading}
				<span class="icon-[svg-spinners--90-ring-with-bg] mr-2 size-6 fill-white"></span>
				{@render children()}
			{:else}
				{@render children()}
			{/if}
			<GradientBorder borderWidth={1} />
		</button>
	{/if}
{:else if type === 'icon-circular'}
	{#if renderAsDiv}
		<div
			class={[
				classList,
				'text-primary-text relative box-border cursor-pointer p-1 transition-all duration-200 ease-out',
				'bg-background-secondary-dark/60 rounded-full backdrop-blur-md',
				'hover:bg-background-secondary-dark/45 hover:scale-[1.05]',
				'focus:outline-none focus-visible:outline-none'
			]}
		>
			{@render children()}
			<GradientBorder circular={true} borderWidth={1} />
		</div>
	{:else}
		<button
			class={[
				classList,
				'text-primary-text relative box-border cursor-pointer p-1 transition-all duration-200 ease-out',
				'bg-background-secondary-dark/60 rounded-full backdrop-blur-md',
				'hover:bg-background-secondary-dark/45 hover:scale-[1.05]',
				'focus:outline-none focus-visible:outline-none'
			]}
			onclick={clicked}
			{disabled}
		>
			{@render children()}
			<GradientBorder circular={true} borderWidth={1} />
		</button>
	{/if}
{:else if type === 'icon-cubed-destructive'}
	{#if renderAsDiv}
		<div
			class={[
				classList,
				'text-primary-text relative box-border cursor-pointer p-2 transition-all duration-200 ease-out',
				'bg-negative rounded-2xl',
				'hover:scale-[1.05]',
				'focus:outline-none focus-visible:outline-none'
			]}
		>
			{@render children()}
		</div>
	{:else}
		<button
			class={[
				classList,
				'text-primary-text relative box-border cursor-pointer p-2 transition-all duration-200 ease-out',
				'bg-negative rounded-2xl',
				'hover:scale-[1.05]',
				'focus:outline-none focus-visible:outline-none'
			]}
			onclick={clicked}
			{disabled}
		>
			{@render children()}
		</button>
	{/if}
{/if}
