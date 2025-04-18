<!-- 
@component
Basic wrapper component that adds a transparent looking background with a
circular gradient based border.
- The effect is added by three wrapping divs.
- The effect creates a bg-image sized to the screen for each element.
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';
	import { onMount } from 'svelte';
	import { on } from 'svelte/events';

	const {
		children,
		class: classList
	}: {
		children: Snippet;
		class?: ClassValue | null;
	} = $props();

	let card: HTMLDivElement | undefined;
	let leftOffset = $state(0);
	let topOffset = $state(0);
	let width = $state(1920);
	let height = $state(1080);

	onMount(() => {
		const observer = new IntersectionObserver(updatePosition);
		observer.observe(card!);
		const resizeObserver = on(window, 'resize', () => {
			updatePosition();
		});
		return () => {
			resizeObserver();
			observer.disconnect();
		};
	});

	const updatePosition = () => {
		if (card == null) return;

		const boundingRect = card.getBoundingClientRect();
		if (window.innerWidth / 16 >= window.innerHeight / 9) {
			width = window.innerWidth;
			height = (window.innerWidth / 16) * 9;

			leftOffset = width / 2 - (window.innerWidth / 2 - boundingRect.left);
			topOffset = height / 2 - (window.innerHeight / 2 - boundingRect.top);
		} else {
			width = (window.innerHeight / 9) * 16;
			height = window.innerHeight;

			leftOffset = width / 2 - (window.innerWidth / 2 - boundingRect.left);
			topOffset = height / 2 - (window.innerHeight / 2 - boundingRect.top);
		}
	};
</script>

<div
	bind:this={card}
	class={[classList, 'bg-image']}
	style:--left-offset={-leftOffset + 'px'}
	style:--top-offset={-topOffset + 'px'}
	style:--bg-width={width + 'px'}
	style:--bg-height={height + 'px'}
>
	{@render children()}
</div>

<style lang="scss">
	.bg-image {
		background-image: url('/background.svg');
		background-size: var(--bg-width) var(--bg-height);
		background-position: var(--left-offset) var(--top-offset);
	}
</style>
