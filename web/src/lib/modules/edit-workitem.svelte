<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import type { WorkItem, Project, Location } from '$lib/types';
	import { Button, Select, TimeInput, ConfirmationModal, GradientBorder } from '$lib/components';

	let {
		opened = $bindable(false),
		workitem: workitemProp,
		projects,
		locations,
		onclose,
		onsave,
		ondelete
	}: {
		opened: boolean;
		workitem: WorkItem;
		projects: Project[];
		locations: Location[];
		onclose: () => void;
		onsave: (workitem: WorkItem) => void;
		ondelete: (workitem: WorkItem) => void;
	} = $props();

	let workitem = $state({ ...workitemProp });

	$effect(() => {
		if (opened) {
			dialog.show();
		}
	});

	const handleKeydown = (event: KeyboardEvent) => {
		if (event.key === 'Escape') {
			close();
		} else if (event.key === 'Enter') {
			save();
		}
	};

	const close = () => {
		dialog.close();
		opened = false;
		onclose();
	};

	const save = () => {
		onsave(workitem);
		close();
	};

	const deleteWorkitem = () => {
		ondelete(workitem);
		close();
	};

	let dialog: HTMLDialogElement;

	const projectOptions = $derived(new Map(projects.map((project) => [project.id, project.name])));
	const locationOptions = $derived(
		new Map(locations.map((location) => [location.id, location.name]))
	);
</script>

<dialog
	bind:this={dialog}
	class="top-1/12 md:top-3/12 md:w-108 left-[calc(1/24*100%)] w-11/12 origin-center bg-transparent md:left-[calc(50%-13.5rem)]"
	onkeydown={handleKeydown}
>
	<div
		class={[
			'bg-background-dark/75 box-border rounded-2xl p-8',
			'flex flex-col items-center justify-start backdrop-blur-2xl'
		]}
	>
		<div class="flex w-full flex-row justify-between">
			<h3 class="text-primary-text-dark grow self-start text-2xl font-semibold">
				{m.edit_work_item()}
			</h3>
			<Button
				type="icon-circular"
				class="flex h-10 w-10 items-center justify-center"
				onclick={close}
			>
				<span class="icon-[material-symbols--close-rounded] h-7 w-7 text-white"></span>
			</Button>
		</div>
		<div class="flex w-full flex-col px-4">
			<p
				class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pb-2 pt-6"
			>
				{m.project()}
			</p>
			<Select bind:value={workitem.projectId} options={projectOptions} />
			<p
				class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pb-2 pt-6"
			>
				{m.location()}
			</p>
			<Select bind:value={workitem.locationId} options={locationOptions} />
			<p
				class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pb-2 pt-6"
			>
				{m.start_time()}
			</p>
			<TimeInput bind:value={workitem.startTime} />
			<p
				class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pb-2 pt-6"
			>
				{m.end_time()}
			</p>
			<TimeInput bind:value={workitem.endTime} />

			<div class="flex w-full flex-row justify-between gap-4 pt-8">
				<!-- <Button
					class="flex min-h-12 min-w-12 items-center justify-center"
					type="icon-cubed-destructive"
					onclick={() => (deleteModalOpened = true)}
				>
					<span class="icon-[material-symbols--delete] h-7 w-7 text-white"></span>
				</Button> -->
				<ConfirmationModal
					title={m.delete_workitem()}
					description={m.delete_workitem_description()}
					onconfirm={deleteWorkitem}
				>
					{#snippet trigger()}
						<Button
							type="icon-cubed-destructive"
							class="flex min-h-12 min-w-12 items-center justify-center"
						>
							<span class="icon-[material-symbols--delete] h-7 w-7 text-white"></span>
						</Button>
					{/snippet}
				</ConfirmationModal>
				<Button class="w-full" type="primary" onclick={save}>
					{m.save()}
				</Button>
			</div>
		</div>
		<GradientBorder borderRadius={24} />
	</div>
</dialog>
