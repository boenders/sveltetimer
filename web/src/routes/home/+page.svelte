<script lang="ts">
	import { DatePicker, Dropdown, WorkButton } from '$lib/tiles';
	import type { PageProps } from './$types';
	import CurrentlyWorking from '$lib/tiles/currently-working.svelte';

	let { data }: PageProps = $props();
	let userManagementService = data.userManagementService!;
	let workTimeService = data.workTimeService!;

	let user = userManagementService.getUser();

	let currentLocation = $state<string>(user.currentLocation.id);
	let currentProject = $state<string>(user.currentProject.id);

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
</script>

<div class="flex w-full items-start justify-start gap-4">
	<div class="flex w-1/3 flex-col gap-4">
		<WorkButton
			workitems={workTimeService.getWorkItems()}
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
		<DatePicker
			label="Current Date"
			value={workTimeService.getActiveDay()}
			onChange={(date) => workTimeService.changeDate(date)}
		/>
	</div>
	<div class="w-1/3">
		<CurrentlyWorking
			items={workTimeService.getWorkItems()}
			projects={user.projects}
			locations={user.locations}
		/>
	</div>
</div>
