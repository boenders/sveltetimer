<script lang="ts">
	import type { Project } from '$lib/types';
	import { GradientBorder, Button } from '$lib/components';
	import { m } from '$lib/paraglide/messages';
	import { EditProject } from '$lib/modules';

	let { projects }: { projects: Project[] } = $props();

	let editableProject: Project | undefined = $state(undefined);
	let createProjectModalOpened = $state(false);

	const saveChanges = (project: Project) => {
		console.log(project);
	};

	const deleteProject = (project: Project) => {
		console.log(project);
	};

	const createProject = (project: Project) => {
		console.log(project);
	};
</script>

<div
	class={[
		'relative rounded-3xl backdrop-blur-lg',
		'bg-background-secondary-light/45',
		'dark:bg-background-secondary-dark/45'
	]}
>
	<div class="flex w-full flex-col items-start justify-start px-4 py-3">
		<div class="flex w-full flex-row items-center justify-between">
			<h3 class="text-primary-text-dark text-xl/7.5 pb-2 font-bold">
				{m.projects()}
			</h3>

			<EditProject
				onclose={() => (editableProject = undefined)}
				onsave={saveChanges}
				ondelete={deleteProject}
			>
				{#snippet trigger()}
					<Button
						type="icon-circular"
						class="flex h-9 w-9 items-center justify-center"
						onclick={() => (createProjectModalOpened = true)}
					>
						<span class="icon-[material-symbols--add] h-7 w-7 text-white"></span>
					</Button>
				{/snippet}
			</EditProject>
		</div>
		<div class="flex w-full flex-col items-start justify-start gap-2 pt-4 *:w-full">
			{#each projects as project}
				<EditProject
					{project}
					onclose={() => (editableProject = undefined)}
					onsave={saveChanges}
					ondelete={deleteProject}
				>
					{#snippet trigger()}
						<div
							class={[
								'relative flex w-full flex-col items-start justify-start gap-1 p-2 transition-all duration-200 ease-out',
								'bg-background-secondary-light/80 dark:bg-background-secondary-dark/80',
								'cursor-pointer rounded-2xl',
								'focus:outline-none focus-visible:outline-none',
								'hover:bg-background-secondary-light/90 dark:hover:bg-background-secondary-dark/90 hover:scale-[1.02]'
							]}
							style:--project-color={`#${project.color}`}
						>
							<div
								class={['flex flex-row items-center justify-start gap-1']}
								style={`color: #${project.color}`}
							>
								<span class={`icon-[material-symbols--${project.icon}] h-6 w-6`}></span>
								<p class="text-lg font-bold">{project.name}</p>
							</div>
							<div
								class={[
									'flex w-full flex-row items-center justify-between gap-2 pl-7',
									'text-secondary-text-light dark:text-secondary-text-dark'
								]}
							>
								<p>{m.time_spent_on_project()}</p>
								<p>260h 50m</p>
							</div>
							<div
								class={[
									'flex w-full flex-row items-center justify-between gap-2 pl-7',
									'text-secondary-text-light dark:text-secondary-text-dark'
								]}
							>
								<p>{m.days_worked_on_project()}</p>
								<p>12</p>
							</div>
							<GradientBorder
								borderRadius={16}
								borderWidth={1}
								borderRotation={30}
								accentColor="--project-color"
							/>
						</div>
					{/snippet}
				</EditProject>
			{/each}
		</div>
	</div>

	<GradientBorder borderRadius={24} />
</div>
