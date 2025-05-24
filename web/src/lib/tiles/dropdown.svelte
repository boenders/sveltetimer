<script lang="ts">
	import GradientBorder from '$lib/components/gradient-border.svelte';
	import { Select } from 'bits-ui';
	import type { ClassValue } from 'svelte/elements';

	let {
		label,
		options,
		value = $bindable(options.keys().next().value),
		icons,
		class: classList
	}: {
		label: string;
		options: Map<string, string>;
		icons?: Map<string, string>;
		value: string;
		class?: ClassValue | null;
	} = $props();
</script>

<Select.Root type="single" bind:value>
	<Select.Trigger
		class={[
			classList,
			'group h-20 cursor-pointer rounded-3xl transition-all duration-200 ease-out',
			'dark:bg-background-secondary-dark/45  dark:text-primary-text-dark',
			'dark:hover:bg-background-secondary-dark/65',
			'bg-background-secondary-light/45',
			'hover:bg-background-secondary-light/65 hover:scale-[1.02] ',
			'not-active:data-[state=open]:bg-background-secondary-dark/65 not-active:data-[state=open]:scale-[1.02]'
		]}
	>
		<GradientBorder borderRadius={24} class={['']}>
			<div
				class={[
					'box-border flex flex-col items-start gap-1 rounded-3xl px-4 py-3 backdrop-blur-md'
				]}
			>
				<span class="text-tertiary-text-light dark:text-tertiary-text-dark text-sm leading-4">
					{label}
				</span>
				<div
					class="text-primary-text-light dark:text-primary-text-dark flex w-full flex-row items-center justify-between leading-6"
				>
					<div class="flex flex-row items-center gap-1">
						{#if icons}
							<span class={`icon-[material-symbols--${icons.get(value)}] text-xl`}></span>
						{/if}
						<span class="text-lg font-semibold">{options.get(value)}</span>
					</div>
					<span
						class="icon-[material-symbols--keyboard-arrow-down] text-2xl transition-transform duration-300 ease-out group-data-[state=open]:rotate-180"
					></span>
				</div>
			</div>
		</GradientBorder>
	</Select.Trigger>

	<Select.Portal>
		<Select.Content
			align="start"
			sideOffset={10}
			class={[
				'w-60 origin-top rounded-2xl',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'dark:bg-background-secondary-dark/60 dark:text-primary-text-dark',
				'bg-background-secondary-light/60 text-primary-text-light'
			]}
		>
			<GradientBorder>
				<Select.Viewport>
					<div
						class={[
							'box-border flex h-full w-full flex-col rounded-xl p-2 backdrop-blur-3xl',
							'border border-white/10 shadow-2xl shadow-purple-500/20'
						]}
					>
						{#each options.entries() as [key, value]}
							<Select.Item
								class={[
									'flex cursor-pointer items-center justify-between rounded-lg px-4 py-2 outline-none',
									'transition-all duration-200 ease-out hover:scale-[1.02]',
									'hover:bg-neutral-gray/20 dark:hover:bg-neutral-gray/20',
									'data-selected:font-semibold'
								]}
								value={key}
								label={value}
							>
								{#snippet children({ selected })}
									<div class="flex flex-row items-center justify-center gap-1">
										{#if icons}
											<span class={`icon-[material-symbols--${icons.get(key)}] text-xl`}></span>
										{/if}
										<span class=" text-body">{value}</span>
									</div>
									{#if selected}
										<span class="icon-[material-symbols--check-rounded] text-xl"></span>
									{/if}
								{/snippet}
							</Select.Item>
						{/each}
					</div>
				</Select.Viewport>
			</GradientBorder>
		</Select.Content>
	</Select.Portal>
</Select.Root>
