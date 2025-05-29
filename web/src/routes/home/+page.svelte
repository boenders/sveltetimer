<script lang="ts">
	import { DatePicker, Dropdown, WorkButton } from '$lib/tiles';
	import { today, getLocalTimeZone } from '@internationalized/date';
	import type { PageProps } from './$types';
	import CurrentlyWorking from '$lib/tiles/currently-working.svelte';
	import { formatDuration } from '$lib/utils';

	let { data }: PageProps = $props();
	let userManagementService = data.userManagementService!;
	let workTimeService = data.workTimeService!;

	let user = userManagementService.getUser();

	let currentLocation = $state<string>(user.currentLocation.id);
	let currentProject = $state<string>(user.currentProject.id);
	let currentDate = $state(today(getLocalTimeZone()));

	const calculateWorkTime = () => {
		const workitems = workTimeService.getWorkItems();
		if (workitems.length === 0) {
			return '00:00';
		}
		const firstWorkItem = workitems[0];
		const lastWorkItem = workitems[workitems.length - 1];
		const workTime = (lastWorkItem.endTime ?? Date.now()) - firstWorkItem.startTime;
		return formatDuration(workTime);
	};

	let isWorking = $derived.by(() => {
		const workitems = workTimeService.getWorkItems();
		return workitems.length > 0 && workitems[workitems.length - 1].endTime == null;
	});
	$effect(() => {
		const newLocation = user.locations.find((location) => location.id === currentLocation)!;
		if (newLocation.id !== user.currentLocation.id) {
			workTimeService.changeLocation(newLocation);
		}
	});
	$effect(() => {
		const newProject = user.projects.find((project) => project.id === currentProject)!;
		if (newProject.id !== user.currentProject.id) {
			workTimeService.changeProject(newProject);
		}
	});

	let currentWorkTime = $state(calculateWorkTime());
	$effect(() => {
		const workitems = workTimeService.getWorkItems();
		if (workitems.length === 0) return;

		const interval = setInterval(() => {
			currentWorkTime = calculateWorkTime();
		}, 1000);
		return () => clearInterval(interval);
	});
</script>

<div class="flex w-full items-start justify-start gap-4">
	<div class="flex w-1/3 flex-col gap-4">
		<WorkButton
			{isWorking}
			{currentWorkTime}
			onclick={() => {
				if (isWorking) {
					workTimeService.stopWork();
				} else {
					workTimeService.startWork();
				}
			}}
		/>
		<Dropdown
			label="Current Project"
			options={new Map(user.projects.map((project) => [project.id, project.name]))}
			icons={new Map(user.projects.map((project) => [project.id, project.icon]))}
			bind:value={currentProject}
		/>
		<Dropdown
			label="Current Location"
			options={new Map(user.locations.map((location) => [location.id, location.name]))}
			icons={new Map(user.locations.map((location) => [location.id, location.icon]))}
			bind:value={currentLocation}
		/>
		<DatePicker label="Current Date" bind:value={currentDate} />
	</div>
	<div class="w-1/3">
		<CurrentlyWorking
			items={workTimeService.getWorkItems()}
			projects={user.projects}
			locations={user.locations}
		/>
	</div>
</div>
