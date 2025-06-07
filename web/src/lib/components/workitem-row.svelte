<script lang="ts">
	import type { WorkItem, Project, Location } from '$lib/types';
	import GradientBorder from './gradient-border.svelte';
	import { formatTime } from '$lib/utils/formatter';
	import { m } from '$lib/paraglide/messages';

	let {
		workItem,
		projects,
		locations,
		onclick
	}: {
		workItem: WorkItem;
		projects: Project[];
		locations: Location[];
		onclick: () => void;
	} = $props();

	const project = $derived(projects.find((project) => project.id === workItem.projectId));
	const location = $derived(locations.find((location) => location.id === workItem.locationId));
</script>

<div
	class={[
		'bg-background-secondary-light/80 dark:bg-background-secondary-dark/80 relative w-full rounded-2xl',
		'focus:outline-none focus-visible:outline-none',
		workItem.itemtype === 'work' ? 'cursor-pointer hover:scale-[1.01]' : '',
		'transition-all duration-200 ease-out'
	]}
	{onclick}
	tabindex={-1}
	role="button"
	onkeydown={(e) => {
		if (e.key === 'Enter') {
			onclick();
		}
	}}
>
	<div class="flex w-full flex-col items-start justify-start px-3 py-1">
		<div class="flex w-full flex-row items-center justify-between">
			<div class="flex flex-row items-center" style={`color: #${project?.color}`}>
				{#if workItem.itemtype === 'work'}
					<span class={`icon-[material-symbols--${project?.icon}] text-xl font-bold`}></span>
					<span class="text-lg font-bold">{project?.name}</span>
				{:else}
					<span class="text-tertiary-text-light dark:text-tertiary-text-dark text-lg font-bold">
						{m.on_break()}
					</span>
				{/if}
			</div>
			<span
				class={[
					'text-body',
					workItem.itemtype === 'work'
						? 'text-primary-text-light dark:text-primary-text-dark'
						: 'text-secondary-text-light dark:text-secondary-text-dark'
				]}
			>
				{formatTime(workItem.startTime)}
			</span>
		</div>
		<div class="flex w-full flex-row items-center justify-between gap-2">
			<span class="text-body text-tertiary-text-light dark:text-tertiary-text-dark">
				{workItem.itemtype === 'work' ? location?.name : ''}
			</span>
			<span
				class={[
					'text-body',
					workItem.itemtype === 'work'
						? 'text-primary-text-light dark:text-primary-text-dark'
						: 'text-secondary-text-light dark:text-secondary-text-dark'
				]}
			>
				{workItem.endTime ? formatTime(workItem.endTime) : '--:--'}
			</span>
		</div>
	</div>
	<GradientBorder
		borderRadius={16}
		borderStyle="row-accent"
		class="w-full"
		accentColor={workItem.itemtype === 'work' ? '--color-primary' : '--color-complementary'}
	/>
</div>
