<script lang="ts">
	import { DatePicker, Dropdown, WorkButton, CurrentlyWorking, ProjectList } from '$lib/tiles';
	import type { PageProps } from './$types';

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

<div class="flex w-full flex-wrap items-start justify-start">
	<div class="box-border flex w-full flex-col gap-4 p-2 md:w-1/2 xl:w-1/3">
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
	<div class="box-border w-full p-2 md:w-1/2 xl:w-1/3">
		<CurrentlyWorking {workTimeService} {user} />
	</div>
	<div class="box-border w-full p-2 md:w-1/2 xl:w-1/3">
		<ProjectList {userManagementService} projects={user.projects} />
	</div>
</div>
