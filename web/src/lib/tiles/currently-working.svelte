<script lang="ts">
	import { GradientBorder, WorkItemRow } from '$lib/components';
	import { m } from '$lib/paraglide/messages';
	import type { WorkItem, Project, Location } from '$lib/types';
	import { formatTime } from '$lib/utils/formatter';

	let {
		items,
		projects,
		locations
	}: { items: WorkItem[]; projects: Project[]; locations: Location[] } = $props();

	const currentWorkItem = $derived(items[items.length - 1]);
	const currentProject = $derived(
		projects.find((project) => project.id === currentWorkItem.projectId)
	);
	const currentLocation = $derived(
		locations.find((location) => location.id === currentWorkItem.locationId)
	);
</script>

<div
	class={[
		'relative rounded-3xl backdrop-blur-md',
		'bg-background-secondary-light/45',
		'dark:bg-background-secondary-dark/45'
	]}
>
	<GradientBorder borderRadius={24} class="-z-20" />
	<div
		class="bg-linear-to-b from-primary to-primary/0 absolute top-0 -z-10 h-44 w-full rounded-3xl"
	></div>
	<div class={['flex w-full flex-col items-start justify-start px-5 py-3']}>
		<h1 class="text-primary-text-dark text-xl/7.5 pb-2 font-bold">Currently Working</h1>
		<div class="flex w-full flex-row items-center justify-between gap-4 pb-6 leading-6">
			<h3 class="text-secondary-text-dark text-lg font-bold">Time Remaining</h3>
			<span class="text-secondary-text-dark text-lg font-bold">00:00</span>
		</div>
		{#if items.length > 0}
			<div class="flex w-full flex-col items-start justify-start gap-1">
				<div class="flex w-full flex-row items-start justify-between gap-2">
					<div
						class="-ml-1 flex flex-row items-center justify-start gap-1 leading-6"
						style={`color: #${currentProject?.color}`}
					>
						<span class={`icon-[material-symbols--${currentProject?.icon}] h-6 w-6 font-bold`}
						></span>
						<span class="text-lg font-bold">{currentProject?.name}</span>
					</div>
					<span class="text-body text-primary-text-light dark:text-primary-text-dark leading-5">
						{formatTime(currentWorkItem.startTime)}
					</span>
				</div>
				<div
					class={[
						'flex w-full flex-row items-end justify-between leading-5',
						'text-tertiary-text-light dark:text-tertiary-text-dark'
					]}
				>
					<span>{currentLocation?.name}</span>
					<span class="text-body text-primary-text-light dark:text-primary-text-dark">
						{currentWorkItem.endTime ? formatTime(currentWorkItem.endTime) : '--:--'}
					</span>
				</div>
			</div>
		{/if}
	</div>
	{#each items as item}
		<div class="flex flex-col items-center justify-start gap-4 p-2">
			<WorkItemRow workItem={item} {projects} {locations} />
		</div>
	{/each}
</div>
