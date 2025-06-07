<script lang="ts">
	import type { ClassValue } from 'svelte/elements';
	import { GradientBorder } from '.';
	import { TimeField } from 'bits-ui';
	import { ZonedDateTime, fromAbsolute, getLocalTimeZone } from '@internationalized/date';

	let {
		value = $bindable<number>(),
		onChange,
		class: classList
	}: {
		value?: number;
		onChange?: (value: number) => void;
		class?: ClassValue | null;
	} = $props();

	function onValueChange(newValue: ZonedDateTime | undefined) {
		if (!newValue) return;
		value = newValue.toDate().getTime();
		console.log(value);
		if (onChange) {
			onChange(value);
		}
	}
</script>

<TimeField.Root
	value={fromAbsolute(value, getLocalTimeZone())}
	{onValueChange}
	hourCycle={24}
	granularity="minute"
	hideTimeZone={true}
>
	<div
		class="relative h-12 w-full outline-none transition-all duration-200 ease-out hover:scale-[1.02]"
	>
		<TimeField.Input
			class={[
				classList,
				'group relative w-full cursor-pointer rounded-xl outline-none',
				'dark:bg-background-secondary-dark dark:text-primary-text-dark',
				'bg-background-secondary-light text-primary-text-light'
			]}
		>
			{#snippet children({ segments })}
				<div class="flex w-full flex-row items-center justify-between px-4 py-3">
					<div class="flex items-center">
						{#each segments as { part, value }, i (part + i)}
							<div class="inline-block select-none">
								{#if part === 'literal'}
									<TimeField.Segment {part} class="text-primary-text-dark px-1">
										{value}
									</TimeField.Segment>
								{:else}
									<TimeField.Segment
										{part}
										class={[
											'rounded-lg px-1 py-1 outline-none transition-all duration-200 ease-out',
											'hover:bg-neutral-gray/20 focus:bg-neutral-gray/20',
											'data-[placeholder]:text-primary-text-dark/50',
											'aria-[valuetext=Empty]:text-primary-text-dark/50'
										]}
									>
										{value}
									</TimeField.Segment>
								{/if}
							</div>
						{/each}
					</div>
					<span
						class="icon-[material-symbols--schedule] text-xl transition-transform duration-300 ease-out"
					></span>
				</div>
			{/snippet}
		</TimeField.Input>
		<GradientBorder borderWidth={1} />
	</div>
</TimeField.Root>
