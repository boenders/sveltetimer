<script lang="ts">
	import type { ClassValue } from 'svelte/elements';
	import { TimeField } from 'bits-ui';
	import { ZonedDateTime, fromAbsolute, getLocalTimeZone } from '@internationalized/date';

	let errorLabel: HTMLParagraphElement | undefined = $state(undefined);

	let {
		value = $bindable<number>(),
		onChange,
		minValue,
		maxValue,
		class: classList
	}: {
		value?: number;
		onChange?: (value: number) => void;
		minValue?: number;
		maxValue?: number;
		class?: ClassValue | null;
	} = $props();

	function onValueChange(newValue: ZonedDateTime | undefined) {
		if (!newValue) return;
		value = newValue.toDate().getTime();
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
	minValue={minValue == undefined ? undefined : fromAbsolute(minValue, getLocalTimeZone())}
	maxValue={maxValue == undefined ? undefined : fromAbsolute(maxValue, getLocalTimeZone())}
>
	<div
		class="relative overflow-visible transition-all duration-200 ease-out outline-none hover:scale-[1.02]"
	>
		<TimeField.Input
			class={[
				classList,
				'peer group relative box-border h-12 w-full cursor-pointer rounded-2xl outline-none',
				'border-neutral-gray/40 border-1 transition-all duration-300 ease-out',
				'dark:bg-background-secondary-dark dark:text-primary-text-dark',
				'bg-background-secondary-light text-primary-text-light',
				'data-invalid:border-negative data-invalid:text-negative data-invalid:border-2'
			]}
		>
			{#snippet children({ segments })}
				<div class="flex h-full w-full flex-row items-center justify-between px-4">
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
											'rounded-lg px-1 py-1 transition-all duration-200 ease-out outline-none',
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
		<div
			class="h-0 overflow-hidden transition-all duration-300 ease-out peer-data-invalid:h-[var(--height)]"
			style:--height={(errorLabel?.clientHeight ?? 20) + 'px'}
		>
			<p bind:this={errorLabel} class={['text-negative origin-top px-4 text-sm']}>
				This is an error message
			</p>
		</div>
	</div>
</TimeField.Root>
