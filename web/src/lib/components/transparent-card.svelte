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
		circular = false,
		width,
		height
	}: {
		children: Snippet;
		circular?: boolean;
		width?: number;
		height?: number;
	} = $props();

	let card: HTMLDivElement | undefined;
	let leftOffset = $state(0);
	let topOffset = $state(0);
	let screenWidth = $state(1920);
	let screenHeight = $state(1080);

	$effect(() => {
		updatePosition();
	});

	onMount(() => {
		return on(window, 'resize', (event) => {
			updatePosition();
		});
	});

	const updatePosition = () => {
		if (card == null) return;

		const boundingRect = card.getBoundingClientRect();
		if (window.innerWidth / 16 >= window.innerHeight / 9) {
			screenWidth = window.innerWidth;
			screenHeight = (window.innerWidth / 16) * 9;

			leftOffset = screenWidth / 2 - (window.innerWidth / 2 - boundingRect.left);
			topOffset = screenHeight / 2 - (window.innerHeight / 2 - boundingRect.top);
		} else {
			screenWidth = (window.innerHeight / 9) * 16;
			screenHeight = window.innerHeight;

			leftOffset = screenWidth / 2 - (window.innerWidth / 2 - boundingRect.left);
			topOffset = screenHeight / 2 - (window.innerHeight / 2 - boundingRect.top);
		}
	};

	let radius = $derived(() => (circular ? 'rounded-full' : 'rounded-2xl'));
	let derivedWidth = $derived(() => (width ? `w-${width}` : undefined));
	let derivedHeight = $derived(() => (height ? `h-${height}` : undefined));
</script>

<div class={[radius(), derivedWidth(), derivedHeight(), 'bg-gradient box-border p-0.5']}>
	<div
		bind:this={card}
		class={[radius(), 'bg-image box-border h-full w-full']}
		style:--left-offset={-leftOffset + 'px'}
		style:--top-offset={-topOffset + 'px'}
		style:--bg-width={screenWidth + 'px'}
		style:--bg-height={screenHeight + 'px'}
	>
		<div
			class={[
				radius(),
				'box-border flex h-full w-full grow items-center justify-center  bg-[#272E2F]/25 backdrop-blur-md'
			]}
		>
			{@render children()}
		</div>
	</div>
</div>

<style lang="scss">
	.bg-gradient {
		background-image: conic-gradient(
			var(--color-background-secondary-dark) 0deg,
			var(--color-neutral-gray) 60deg,
			var(--color-background-secondary-dark) 110deg,
			var(--color-background-secondary-dark) 180deg,
			var(--color-neutral-gray) 245deg,
			var(--color-background-secondary-dark) 285deg
		);
		background-size: cover;
	}

	.bg-image {
		// background-image: url(data:image/svg+xml,%3Csvg%20id%3D%22visual%22%20viewBox%3D%220%200%201920%201080%22%20width%3D%221920%22%20height%3D%221080%22%20xmlns%3D%22http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg%22%20xmlns%3Axlink%3D%22http%3A%2F%2Fwww.w3.org%2F1999%2Fxlink%22%20version%3D%221.1%22%3E%3Crect%20x%3D%220%22%20y%3D%220%22%20width%3D%221920%22%20height%3D%221080%22%20fill%3D%22%23000%22%3E%3C%2Frect%3E%3Cpath%20d%3D%22M0%20450L80%20464.3C160%20478.7%20320%20507.3%20480%20475.8C640%20444.3%20800%20352.7%20960%20316.2C1120%20279.7%201280%20298.3%201440%20341.3C1600%20384.3%201760%20451.7%201840%20485.3L1920%20519L1920%201081L1840%201081C1760%201081%201600%201081%201440%201081C1280%201081%201120%201081%20960%201081C800%201081%20640%201081%20480%201081C320%201081%20160%201081%2080%201081L0%201081Z%22%20fill%3D%22%233c337e%22%3E%3C%2Fpath%3E%3Cpath%20d%3D%22M0%20536L80%20547.5C160%20559%20320%20582%20480%20543.8C640%20505.7%20800%20406.3%20960%20341.8C1120%20277.3%201280%20247.7%201440%20259.7C1600%20271.7%201760%20325.3%201840%20352.2L1920%20379L1920%201081L1840%201081C1760%201081%201600%201081%201440%201081C1280%201081%201120%201081%20960%201081C800%201081%20640%201081%20480%201081C320%201081%20160%201081%2080%201081L0%201081Z%22%20fill%3D%22%23342c71%22%3E%3C%2Fpath%3E%3Cpath%20d%3D%22M0%20363L80%20431.7C160%20500.3%20320%20637.7%20480%20667.3C640%20697%20800%20619%20960%20605C1120%20591%201280%20641%201440%20606.3C1600%20571.7%201760%20452.3%201840%20392.7L1920%20333L1920%201081L1840%201081C1760%201081%201600%201081%201440%201081C1280%201081%201120%201081%20960%201081C800%201081%20640%201081%20480%201081C320%201081%20160%201081%2080%201081L0%201081Z%22%20fill%3D%22%232d2664%22%3E%3C%2Fpath%3E%3Cpath%20d%3D%22M0%20485L80%20541C160%20597%20320%20709%20480%20763.3C640%20817.7%20800%20814.3%20960%20754.8C1120%20695.3%201280%20579.7%201440%20569.5C1600%20559.3%201760%20654.7%201840%20702.3L1920%20750L1920%201081L1840%201081C1760%201081%201600%201081%201440%201081C1280%201081%201120%201081%20960%201081C800%201081%20640%201081%20480%201081C320%201081%20160%201081%2080%201081L0%201081Z%22%20fill%3D%22%23262058%22%3E%3C%2Fpath%3E%3Cpath%20d%3D%22M0%20929L80%20897.2C160%20865.3%20320%20801.7%20480%20771.7C640%20741.7%20800%20745.3%20960%20769.7C1120%20794%201280%20839%201440%20858.5C1600%20878%201760%20872%201840%20869L1920%20866L1920%201081L1840%201081C1760%201081%201600%201081%201440%201081C1280%201081%201120%201081%20960%201081C800%201081%20640%201081%20480%201081C320%201081%20160%201081%2080%201081L0%201081Z%22%20fill%3D%22%231f1a4c%22%3E%3C%2Fpath%3E%3Cpath%20d%3D%22M0%20904L80%20925.7C160%20947.3%20320%20990.7%20480%201008.3C640%201026%20800%201018%20960%201021.7C1120%201025.3%201280%201040.7%201440%201006.2C1600%20971.7%201760%20887.3%201840%20845.2L1920%20803L1920%201081L1840%201081C1760%201081%201600%201081%201440%201081C1280%201081%201120%201081%20960%201081C800%201081%20640%201081%20480%201081C320%201081%20160%201081%2080%201081L0%201081Z%22%20fill%3D%22%23181440%22%3E%3C%2Fpath%3E%3C%2Fsvg%3E);
		background-image: url('/background.svg');
		background-size: var(--bg-width) var(--bg-height);
		background-position: var(--left-offset) var(--top-offset);
	}
</style>
