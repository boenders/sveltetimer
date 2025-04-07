<!--
@component
Button component supporting a primary and secondary design. Only one primary button
should be visible at one time to the user.
- The primary button is filled with the accent color at 100% opacity.
- The secondary button is using the transparent card design.
-->
<script lang="ts">
	import { type Snippet } from 'svelte';
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import TransparentCard from './transparent-card.svelte';

	type ButtonType = 'primary' | 'secondary' | 'icon-circular';

	let props: HTMLButtonAttributes & { children: Snippet; buttonType: ButtonType } = $props();
</script>

{#if props.buttonType === 'primary'}
	<div class={['flex', props.class]}>
		<button
			class="bg-primary text-primary-text-light dark:text-primary-text-dark box-border grow cursor-pointer rounded-2xl px-8 py-4 text-2xl font-bold"
			onclick={props.onclick}
		>
			{@render props.children()}
		</button>
	</div>
{:else if props.buttonType === 'secondary'}
	<TransparentCard>
		<button
			class="text-primary cursor-pointer px-8 py-4 text-2xl font-bold"
			onclick={props.onclick}
		>
			{@render props.children()}
		</button>
	</TransparentCard>
{:else}
	<TransparentCard width={12} height={12} circular={true}>
		<button class="text-primary-text cursor-pointer p-1" onclick={props.onclick}>
			{@render props.children()}
		</button>
	</TransparentCard>
{/if}
