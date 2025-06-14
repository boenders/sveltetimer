<script lang="ts">
	import { browser } from '$app/environment';
	import type { ClassValue } from 'svelte/elements';

	const {
		class: classList,
		borderWidth = 1,
		borderRadius = 16,
		borderRotation = 0,
		circular = false,
		borderStyle = 'default',
		accentColor = '--color-neutral-gray',
		baseColor = '--color-background-secondary-dark'
	}: {
		class?: ClassValue | null;
		borderWidth?: number;
		borderRadius?: number;
		borderRotation?: number;
		circular?: boolean;
		borderStyle?: 'default' | 'row-accent';
		accentColor?: string;
		baseColor?: string;
	} = $props();

	let element: HTMLDivElement | undefined = $state(undefined);
	const hasShapeSupport = browser
		? CSS.supports('clip-path: shape(from 0px 0px, curve to 0px 0px with 0px 0px, close)')
		: false;
	let pathReady = $state(false);

	const calculatePath = () => {
		if (!element) return null;
		if (hasShapeSupport) return null;
		const width = element.clientWidth;
		const height = element.clientHeight;
		let path = '';

		if (circular) {
			path = `path('M ${width / 2},0 \
		A ${width / 2},${height / 2} 0 0 0 ${width / 2},${height} \
		A ${width / 2},${height / 2} 0 0 0 ${width / 2},0 \
		L ${width / 2},${borderWidth} \
		A ${width / 2 - borderWidth * 2},${height / 2 - borderWidth * 2} 0 0 1 ${width / 2},${height - borderWidth} \
		A ${width / 2 - borderWidth * 2},${height / 2 - borderWidth * 2} 0 0 1 ${width / 2},${borderWidth} \
		Z')
			`;
		} else {
			path = `path('M ${width / 2},0 L ${width - borderRadius},0 \
		S ${width},0 ${width},${borderRadius} L ${width},${height - borderRadius} \
		S ${width},${height} ${width - borderRadius},${height} L ${borderRadius},${height} \
		S 0,${height} 0,${height - borderRadius} L 0,${borderRadius} \
		S 0,0 ${borderRadius},0 L ${width / 2},0 L ${width / 2},${borderWidth} \
		L ${borderRadius + borderWidth},${borderWidth} \
		S ${borderWidth},${borderWidth} ${borderWidth},${borderRadius + borderWidth} \
		L ${borderWidth},${height - borderRadius - borderWidth} \
		S ${borderWidth},${height - borderWidth} ${borderRadius + borderWidth},${height - borderWidth} \
		L ${width - borderRadius - borderWidth},${height - borderWidth} \
		S ${width - borderWidth},${height - borderWidth} ${width - borderWidth},${height - borderRadius - borderWidth} \
		L ${width - borderWidth},${borderRadius + borderWidth} \
		S ${width - borderWidth},${borderWidth} ${width - borderWidth - borderRadius},${borderWidth} \
		L ${width / 2},${borderWidth} \
		Z')`;
		}
		pathReady = width > 0 && height > 0;

		return path;
	};
	let path = $state(calculatePath());

	if (browser && !hasShapeSupport) {
		console.log('Environment is browser and does not support shape');
		const intersectionObserver = new IntersectionObserver(() => (path = calculatePath()));
		const resizeObserver = new ResizeObserver(() => (path = calculatePath()));
		$effect(() => {
			if (element) {
				const heldElement = element;
				intersectionObserver.observe(heldElement);
				resizeObserver.observe(heldElement);
				return () => {
					intersectionObserver.unobserve(heldElement);
					resizeObserver.unobserve(heldElement);
				};
			}
			return;
		});
	}
</script>

<div
	bind:this={element}
	class={[
		'bg-gradient duration 200 transition-opacity ease-out',
		borderStyle,
		circular ? 'circular-stencil' : 'rounded-stencil',
		!hasShapeSupport && !pathReady ? 'opacity-0' : 'opacity-100',
		classList
	]}
	style={path ? 'clip-path: ' + path : 'inherit'}
	style:--border-width={`${borderWidth}px`}
	style:--corner-radius={`${borderRadius}px`}
	style:--accent-color={`var(${accentColor})`}
	style:--base-color={`var(${baseColor})`}
	style:--border-rotation={`${borderRotation}deg`}
></div>

<!-- style:opacity={path ? 1 : 0}
	style={'clip-path: ' + path} -->

<style lang="scss">
	.bg-gradient {
		&.default {
			background-image: conic-gradient(
				var(--base-color) calc(var(--border-rotation) + 40deg),
				var(--accent-color) calc(var(--border-rotation) + 75deg),
				var(--base-color) calc(var(--border-rotation) + 100deg),
				var(--base-color) calc(var(--border-rotation) + 210deg),
				var(--accent-color) calc(var(--border-rotation) + 260deg),
				var(--base-color) calc(var(--border-rotation) + 280deg)
			);
		}

		&.row-accent {
			background-image: conic-gradient(
				var(--base-color) calc(var(--border-rotation) + 0deg),
				var(--base-color) calc(var(--border-rotation) + 245deg),
				var(--accent-color) calc(var(--border-rotation) + 270deg),
				var(--base-color) calc(var(--border-rotation) + 295deg)
			);
		}
		background-size: cover;
	}
	@mixin base-stencil {
		position: absolute;
		top: 0;
		left: 0; /* Adjust position as needed */
		width: 100%;
		height: 100%;
	}

	.rounded-stencil {
		@include base-stencil;
		--border-width: 2px;
		--corner-radius: 16px;
		--inner-corner: calc(var(--corner-radius) + var(--border-width));
		clip-rule: evenodd;
		clip-path: shape(
			from 50% 0px,
			line to calc(100% - var(--corner-radius)) 0px,
			curve to 100% var(--corner-radius) with 100% 0px,
			line to 100% calc(100% - var(--corner-radius)),
			curve to calc(100% - var(--corner-radius)) 100% with 100% 100%,
			line to var(--corner-radius) 100%,
			curve to 0px calc(100% - var(--corner-radius)) with 0px 100%,
			line to 0px var(--corner-radius),
			curve to var(--corner-radius) 0px with 0px 0px,
			line to 50% 0px,
			line to 50% var(--border-width),
			line to var(--inner-corner) var(--border-width),
			curve to var(--border-width) var(--inner-corner) with var(--border-width) var(--border-width),
			line to var(--border-width) calc(100% - var(--inner-corner)),
			curve to var(--inner-corner) calc(100% - var(--border-width)) with var(--border-width)
				calc(100% - var(--border-width)),
			line to calc(100% - var(--inner-corner)) calc(100% - var(--border-width)),
			curve to calc(100% - var(--border-width)) calc(100% - var(--inner-corner)) with
				calc(100% - var(--border-width)) calc(100% - var(--border-width)),
			line to calc(100% - var(--border-width)) var(--inner-corner),
			curve to calc(100% - var(--inner-corner)) var(--border-width) with
				calc(100% - var(--border-width)) var(--border-width),
			line to 50% var(--border-width),
			close
		);
	}

	.circular-stencil {
		@include base-stencil;

		--border-width: 2px;
		clip-path: shape(
			from 50% 0px,
			arc to 100% 50% of 50% cw,
			arc to 50% 100% of 50% cw,
			arc to 0px 50% of 50% cw,
			arc to 50% 0px of 50% cw,
			line to 50% var(--border-width),
			arc to var(--border-width) 50% of calc(50% - var(--border-width)),
			arc to 50% calc(100% - var(--border-width)) of calc(50% - var(--border-width)),
			arc to calc(100% - var(--border-width)) 50% of calc(50% - var(--border-width)),
			arc to 50% var(--border-width) of calc(50% - var(--border-width)),
			close
		);
	}
</style>
