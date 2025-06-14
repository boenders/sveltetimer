<script lang="ts">
	import { GradientBorder, WorkItemRow } from '$lib/components';
	import { m } from '$lib/paraglide/messages';
	import type { WorkItem, User } from '$lib/types';
	import { formatDuration, formatTime } from '$lib/utils/formatter';
	import { EditWorkItem } from '$lib/modules';
	import type { WorkTimeService } from '$lib/services/WorkTimeService.svelte';
	import FrostedBackground from '$lib/components/frosted-background.svelte';

	type TileState = 'working' | 'not-working' | 'break';
	const TWO_HOURS_IN_MS = 2 * 60 * 60 * 1000;

	let { workTimeService, user }: { workTimeService: WorkTimeService; user: User } = $props();

	let items = workTimeService.getWorkItems();

	///////////////////////
	// Basic Tile State. //
	///////////////////////
	let editableWorkItem = $state<WorkItem | undefined>(undefined);
	const currentWorkItem = $derived(items[items.length - 1]);
	const tileState = $derived<TileState>(
		currentWorkItem
			? currentWorkItem.endTime
				? currentWorkItem.endTime > Date.now() - TWO_HOURS_IN_MS
					? 'break'
					: 'not-working'
				: 'working'
			: 'not-working'
	);
	const currentProject = $derived(
		currentWorkItem
			? user.projects.find((project) => project.id === currentWorkItem.projectId)
			: undefined
	);
	const currentLocation = $derived(
		currentWorkItem
			? user.locations.find((location) => location.id === currentWorkItem.locationId)
			: undefined
	);
	const displayedItems = $derived.by(() => {
		if (tileState === 'working') {
			return items.slice(0, -1).toReversed();
		}
		return items.toReversed();
	});
	/////////////////////
	// Time Remaining. //
	/////////////////////
	const calculateTimeRemaining = () => {
		console.log(tileState, user.worktime);
		if (tileState === 'not-working') {
			return formatDuration(user.worktime);
		}

		const workTime = items
			.filter((workitem) => workitem.itemtype === 'work')
			.reduce((acc, workitem) => {
				return acc + (workitem.endTime ?? Date.now()) - workitem.startTime;
			}, 0);
		console.log(user.worktime, workTime);
		return formatDuration(user.worktime - workTime);
	};
	let timeRemaining = $state(calculateTimeRemaining());
	$effect(() => {
		timeRemaining = calculateTimeRemaining();
		if (tileState === 'not-working') return;

		const interval = setInterval(() => {
			timeRemaining = calculateTimeRemaining();
		}, 1000);
		return () => clearInterval(interval);
	});
	/////////////////////
	// Edit Work Item. //
	/////////////////////
	const saveChanges = (workitem: WorkItem) => {
		editableWorkItem = undefined;
		workTimeService.updateWorkItem(workitem);
	};
	const deleteWorkItem = (workitem: WorkItem) => {
		editableWorkItem = undefined;
		workTimeService.deleteWorkItem(workitem.id);
	};
</script>

<div class={['relative rounded-3xl']}>
	<FrostedBackground class="rounded-3xl" />
	<GradientBorder borderRadius={24} />
	<div
		class={[
			'absolute top-0 h-44 w-full rounded-3xl',
			tileState === 'working' && 'bg-linear-to-b from-primary to-primary/0',
			tileState === 'break' && 'bg-linear-to-b from-complementary to-complementary/0',
			tileState === 'not-working' && 'bg-transparent'
		]}
	></div>
	<div class={['relative flex w-full flex-col items-start justify-start px-5 py-3']}>
		<h1 class="text-primary-text-dark text-xl/7.5 pb-2 font-bold">
			{tileState === 'working'
				? m.currently_working()
				: tileState === 'break'
					? m.currently_on_break()
					: m.currently_not_working()}
		</h1>
		<div class="flex w-full flex-row items-center justify-between gap-4 pb-6 leading-6">
			<h3 class="text-secondary-text-dark text-lg font-bold">
				{m.time_remaining()}
			</h3>
			<span class="text-secondary-text-dark text-lg font-bold">{timeRemaining}</span>
		</div>
		{#if tileState !== 'not-working'}
			<div class="flex w-full flex-col items-start justify-start gap-1">
				<div class="flex w-full flex-row items-start justify-between gap-2">
					<div
						class="-ml-1 flex flex-row items-center justify-start gap-1 leading-6"
						style={`color: #${currentProject?.color}`}
					>
						{#if tileState === 'working'}
							<span class={`icon-[material-symbols--${currentProject?.icon}] h-6 w-6 font-bold`}
							></span>
							<span class="text-lg font-bold">{currentProject?.name}</span>
						{:else}
							<span
								class="text-secondary-text-light dark:text-secondary-text-dark text-lg font-bold"
							>
								{m.on_break()}
							</span>
						{/if}
					</div>
					<span class="text-body text-primary-text-light dark:text-primary-text-dark leading-5">
						{tileState === 'working'
							? formatTime(currentWorkItem.startTime)
							: formatTime(currentWorkItem.endTime ?? Date.now())}
					</span>
				</div>
				<div
					class={[
						'flex w-full flex-row items-end justify-between leading-5',
						'text-secondary-text-light dark:text-secondary-text-dark'
					]}
				>
					<span>{tileState === 'working' ? currentLocation?.name : ''}</span>
					<span class="text-body text-primary-text-light dark:text-primary-text-dark">
						{tileState === 'working'
							? currentWorkItem.endTime
								? formatTime(currentWorkItem.endTime)
								: '--:--'
							: '--:--'}
					</span>
				</div>
			</div>
		{/if}
	</div>
	<div class="flex flex-col items-center justify-start gap-2 px-4 pb-3 pt-2 *:w-full">
		{#each displayedItems as item}
			<EditWorkItem
				workitem={item}
				projects={user.projects}
				locations={user.locations}
				onsave={saveChanges}
				ondelete={deleteWorkItem}
			>
				{#snippet trigger()}
					<WorkItemRow workItem={item} projects={user.projects} locations={user.locations} />
				{/snippet}
			</EditWorkItem>
		{/each}
	</div>
</div>
