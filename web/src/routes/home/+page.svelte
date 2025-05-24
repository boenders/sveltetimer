<script lang="ts">
	import { DatePicker, Dropdown, WorkButton } from '$lib/tiles';
	import { today, getLocalTimeZone } from '@internationalized/date';
	import type { PageProps } from './$types';

	export const ssr = false;

	let { data }: PageProps = $props();
	let userManagementService = data.userManagementService!;
	let workTimeService = data.workTimeService!;

	let user = userManagementService.getUser();

	let currentLocation = $state<string>(user.currentLocation.id);
	let currentProject = $state<string>(user.currentProject.id);
	let currentDate = $state(today(getLocalTimeZone()));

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

<div class="flex w-full items-center justify-between gap-4">
	<div class="flex w-1/3 flex-col gap-4">
		<WorkButton />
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
</div>
