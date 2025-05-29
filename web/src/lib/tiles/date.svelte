<script lang="ts">
	import GradientBorder from '$lib/components/gradient-border.svelte';
	import { DatePicker } from 'bits-ui';
	import {
		CalendarDateTime,
		DateFormatter,
		fromAbsolute,
		getLocalTimeZone,
		ZonedDateTime,
		type DateValue
	} from '@internationalized/date';
	import type { ClassValue } from 'svelte/elements';

	const locale = navigator.language;

	let {
		label,
		value = $bindable<number>(),
		onChange,
		class: classList
	}: {
		label: string;
		value: number;
		onChange?: (date: number) => void;
		class?: ClassValue | null;
	} = $props();

	// Initialize with today if no value provided
	if (!value) {
		value = Date.now();
	}

	// Format date for display
	function formatDate(date: number): string {
		if (!date) return 'Select date';
		// TODO: Update this later on to use the locale from the user's settings.
		const formatter = new DateFormatter(locale);
		return formatter.format(new Date(date));
	}

	function onValueChange(date: DateValue | undefined) {
		if (!date) return;
		value = date.toDate(getLocalTimeZone()).getTime();
		if (onChange) {
			onChange(value);
		}
	}
</script>

<!-- Does not disturb the type system outside of the component but fixes the issue here. -->
<DatePicker.Root
	value={fromAbsolute(value, getLocalTimeZone())}
	{onValueChange}
	{locale}
	weekdayFormat="short"
>
	<DatePicker.Trigger
		class={[
			classList,
			'group relative h-20 cursor-pointer rounded-3xl transition-all duration-200 ease-out',
			'dark:bg-background-secondary-dark/45 dark:text-primary-text-dark',
			'dark:hover:bg-background-secondary-dark/65',
			'bg-background-secondary-light/45',
			'hover:bg-background-secondary-light/65 hover:scale-[1.02]',
			'not-active:data-[state=open]:bg-background-secondary-dark/65 not-active:data-[state=open]:scale-[1.02]'
		]}
	>
		<div
			class={['box-border flex flex-col items-start gap-1 rounded-3xl px-4 py-3 backdrop-blur-md']}
		>
			<span class="text-tertiary-text-light dark:text-tertiary-text-dark text-sm leading-4">
				{label}
			</span>
			<div
				class="text-primary-text-light dark:text-primary-text-dark flex w-full flex-row items-center justify-between leading-6"
			>
				<div class="flex flex-row items-center gap-1">
					<span class="icon-[material-symbols--calendar-today] text-xl"></span>
					<span class="text-lg font-semibold">{formatDate(value)}</span>
				</div>
				<span
					class="icon-[material-symbols--keyboard-arrow-down] text-2xl transition-transform duration-300 ease-out group-data-[state=open]:rotate-180"
				></span>
			</div>
		</div>
		<GradientBorder borderRadius={24} />
	</DatePicker.Trigger>

	<DatePicker.Content
		align="start"
		sideOffset={10}
		class={[
			'w-80 origin-top rounded-2xl',
			'animate-bounce-in data-[state=closed]:animate-scale-out',
			'dark:bg-background-secondary-dark/60 dark:text-primary-text-dark',
			'bg-background-secondary-light/60 text-primary-text-light'
		]}
	>
		<div class={['box-border flex h-full w-full flex-col rounded-xl p-4 backdrop-blur-3xl']}>
			<DatePicker.Calendar class="w-full">
				{#snippet children({ months, weekdays })}
					<DatePicker.Header class="flex items-center justify-between pb-4">
						<DatePicker.PrevButton
							class={[
								'flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg',
								'transition-all duration-200 ease-out hover:scale-[1.02]',
								'hover:bg-neutral-gray/20 dark:hover:bg-neutral-gray/20'
							]}
						>
							<span class="icon-[material-symbols--chevron-left] text-xl"></span>
						</DatePicker.PrevButton>

						<DatePicker.Heading class="text-lg font-semibold" />

						<DatePicker.NextButton
							class={[
								'flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg',
								'transition-all duration-200 ease-out hover:scale-[1.02]',
								'hover:bg-neutral-gray/20 dark:hover:bg-neutral-gray/20'
							]}
						>
							<span class="icon-[material-symbols--chevron-right] text-xl"></span>
						</DatePicker.NextButton>
					</DatePicker.Header>

					{#each months as month}
						<DatePicker.Grid class="w-full">
							<DatePicker.GridHead>
								<DatePicker.GridRow class="mb-2 flex w-full">
									{#each weekdays as day}
										<DatePicker.HeadCell class="flex flex-1 items-center justify-center p-1">
											<span
												class="text-tertiary-text-light dark:text-tertiary-text-dark text-xs font-medium"
											>
												{day}
											</span>
										</DatePicker.HeadCell>
									{/each}
								</DatePicker.GridRow>
							</DatePicker.GridHead>

							<DatePicker.GridBody>
								{#each month.weeks as weekDates}
									<DatePicker.GridRow class="flex w-full">
										{#each weekDates as weekDate}
											<DatePicker.Cell
												date={weekDate}
												month={month.value}
												class={[
													'm-0.5 flex aspect-square flex-1 items-center justify-center p-0.5',
													'cursor-pointer rounded-lg transition-all duration-200 ease-out',
													'hover:bg-neutral-gray/20',
													'data-selected:bg-primary data-selected:font-semibold data-selected:rounded-full data-selected:text-white data-selected:delay-200',
													'not-data-selected:data-today:text-primary data-outside-month:duration-[0ms]',
													'data-outside-month:opacity-15 data-outside-month:pointer-events-none'
												]}
											>
												<DatePicker.Day>
													<span class="text-sm">{weekDate.day}</span>
												</DatePicker.Day>
											</DatePicker.Cell>
										{/each}
									</DatePicker.GridRow>
								{/each}
							</DatePicker.GridBody>
						</DatePicker.Grid>
					{/each}
				{/snippet}
			</DatePicker.Calendar>
		</div>
		<GradientBorder />
	</DatePicker.Content>
</DatePicker.Root>
