<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	const {
		class: classList,
		borderWidth = 2,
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
</script>

<div
	class={['bg-gradient', borderStyle, circular ? 'circular-stencil' : 'rounded-stencil', classList]}
	style:--border-width={`${borderWidth}px`}
	style:--corner-radius={`${borderRadius}px`}
	style:--accent-color={`var(${accentColor})`}
	style:--base-color={`var(${baseColor})`}
	style:--border-rotation={`${borderRotation}deg`}
></div>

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

		clip-rule: evenodd;
	}

	.rounded-stencil {
		@include base-stencil;
		--border-width: 2px;
		--corner-radius: 16px;
		--inner-corner: calc(var(--corner-radius) + var(--border-width));
		clip-path: shape(
			from 50% 0px,
			line to calc(100% - var(--corner-radius)) 0px,
			curve to 100% var(--corner-radius) via 100% 0px,
			line to 100% calc(100% - var(--corner-radius)),
			curve to calc(100% - var(--corner-radius)) 100% via 100% 100%,
			line to var(--corner-radius) 100%,
			curve to 0px calc(100% - var(--corner-radius)) via 0px 100%,
			line to 0px var(--corner-radius),
			curve to var(--corner-radius) 0px via 0px 0px,
			line to 50% 0px,
			line to 50% var(--border-width),
			line to var(--inner-corner) var(--border-width),
			curve to var(--border-width) var(--inner-corner) via var(--border-width) var(--border-width),
			line to var(--border-width) calc(100% - var(--inner-corner)),
			curve to var(--inner-corner) calc(100% - var(--border-width)) via var(--border-width)
				calc(100% - var(--border-width)),
			line to calc(100% - var(--inner-corner)) calc(100% - var(--border-width)),
			curve to calc(100% - var(--border-width)) calc(100% - var(--inner-corner)) via
				calc(100% - var(--border-width)) calc(100% - var(--border-width)),
			line to calc(100% - var(--border-width)) var(--inner-corner),
			curve to calc(100% - var(--inner-corner)) var(--border-width) via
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
