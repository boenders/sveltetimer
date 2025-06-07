<script lang="ts">
	import type { ClassValue } from 'svelte/elements';
	import { Select } from 'bits-ui';
	import { GradientBorder } from '.';

	let {
		options,
		value = $bindable(options.keys().next().value),
		placeholder = 'Select an option...',
		class: classList
	}: {
		options: Map<string, string>;
		value?: string;
		placeholder?: string;
		class?: ClassValue | null;
	} = $props();
</script>

<Select.Root type="single" bind:value>
	<Select.Trigger
		class={[
			classList,
			'group relative h-12 w-full cursor-pointer rounded-xl outline-none transition-all duration-200 ease-out',
			'dark:bg-background-secondary-dark dark:text-primary-text-dark',
			'bg-background-secondary-light text-primary-text-light',
			'hover:scale-[1.02]',
			'not-active:data-[state=open]:bg-background-secondary-dark/65 not-active:data-[state=open]:scale-[1.02]'
		]}
	>
		<div class="box-border flex w-full flex-row items-center justify-between px-4 py-3">
			<span class="text-primary-text-dark">
				{options.get(value) || placeholder}
			</span>
			<span
				class="icon-[material-symbols--keyboard-arrow-down] h-6 w-6 transition-transform duration-300 ease-out group-data-[state=open]:rotate-180"
			></span>
		</div>
		<GradientBorder borderWidth={1} borderRadius={16} />
	</Select.Trigger>

	<Select.Portal>
		<Select.Content
			align="start"
			sideOffset={8}
			class={[
				'min-w-[var(--bits-select-anchor-width)] origin-top rounded-2xl backdrop-blur-3xl',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'dark:bg-background-secondary-dark/60 dark:text-primary-text-dark',
				'bg-background-secondary-light/60 text-primary-text-light'
			]}
		>
			<Select.Viewport>
				<div class="flex h-full w-full flex-col p-2">
					{#each options.entries() as [key, optionValue]}
						<Select.Item
							class={[
								'flex cursor-pointer items-center justify-between rounded-lg px-2 py-1 outline-none',
								'transition-all duration-200 ease-out hover:scale-[1.02]',
								'hover:bg-neutral-gray/20 dark:hover:bg-neutral-gray/20',
								'data-selected:font-semibold'
							]}
							value={key}
							label={optionValue}
						>
							{#snippet children({ selected })}
								<span class="text-body">{optionValue}</span>
								{#if selected}
									<span class="icon-[material-symbols--check-rounded] text-xl"></span>
								{/if}
							{/snippet}
						</Select.Item>
					{/each}
				</div>
			</Select.Viewport>
			<GradientBorder borderWidth={1} />
		</Select.Content>
	</Select.Portal>
</Select.Root>
