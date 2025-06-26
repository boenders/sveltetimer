<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import type { WorkItem, Project, Location } from '$lib/types';
	import { Button, Select, TimeInput, ConfirmationModal, GradientBorder } from '$lib/components';
	import type { Snippet } from 'svelte';
	import { Dialog } from 'bits-ui';

	let {
		trigger,
		opened = $bindable(false),
		workitem: workitemProp,
		projects,
		locations,
		minStartDate,
		maxEndDate,
		onsave,
		ondelete
	}: {
		trigger: Snippet;
		opened?: boolean;
		workitem: WorkItem;
		projects: Project[];
		locations: Location[];
		minStartDate?: number;
		maxEndDate?: number;
		onsave: (workitem: WorkItem) => void;
		ondelete: (workitem: WorkItem) => void;
	} = $props();
	// eslint-disable-next-line svelte/prefer-writable-derived
	let workitem = $state({ ...workitemProp });
	$effect(() => {
		workitem = { ...workitemProp };
	});

	const close = () => {
		opened = false;
	};

	const save = () => {
		close();
		onsave(workitem);
	};

	const deleteWorkitem = () => {
		close();
		ondelete(workitem);
	};

	const projectOptions = $derived(new Map(projects.map((project) => [project.id, project.name])));
	const locationOptions = $derived(
		new Map(locations.map((location) => [location.id, location.name]))
	);

	const handleKeydown = (event: KeyboardEvent) => {
		if (!opened) return;
		if (event.key === 'Escape') {
			close();
		} else if (event.key === 'Enter') {
			save();
		}
	};
	const isValid = () => {
		return (
			(minStartDate ? minStartDate <= workitem.startTime : true) &&
			(maxEndDate && workitem.endTime ? maxEndDate >= workitem.endTime : true) &&
			(workitem.endTime ? workitem.startTime <= workitem.endTime : true)
		);
	};
</script>

<svelte:window onkeydown={handleKeydown} />

<Dialog.Root bind:open={opened}>
	<Dialog.Trigger class="focus:outline-none focus-visible:outline-none">
		{@render trigger()}
	</Dialog.Trigger>
	<Dialog.Portal>
		<Dialog.Overlay />
		<Dialog.Content
			class={[
				'bg-background-dark/75 box-border w-108 rounded-3xl p-8',
				'flex flex-col items-center justify-start backdrop-blur-2xl',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'fixed top-1/2 left-1/2 origin-center -translate-x-1/2 -translate-y-1/2'
			]}
		>
			<div class="flex w-full flex-row justify-between">
				<h3 class="text-primary-text-dark grow self-start text-2xl font-semibold">
					{m.edit_work_item()}
				</h3>
				<Dialog.Close class="focus:outline-none focus-visible:outline-none">
					<Button
						type="icon-circular"
						renderAsDiv
						class="flex h-10 w-10 items-center justify-center"
					>
						<span class="icon-[material-symbols--close-rounded] h-7 w-7 text-white"></span>
					</Button>
				</Dialog.Close>
			</div>
			<div class="flex w-full flex-col px-4">
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pt-6 pb-2"
				>
					{m.project()}
				</p>
				<Select bind:value={workitem.projectId} options={projectOptions} />
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pt-6 pb-2"
				>
					{m.location()}
				</p>
				<Select bind:value={workitem.locationId} options={locationOptions} />
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pt-6 pb-2"
				>
					{m.start_time()}
				</p>
				<TimeInput
					bind:value={workitem.startTime}
					minValue={minStartDate}
					maxValue={workitem.endTime}
				/>
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pt-6 pb-2"
				>
					{m.end_time()}
				</p>
				<TimeInput
					bind:value={workitem.endTime}
					minValue={workitem.startTime}
					maxValue={maxEndDate}
				/>

				<div class="flex w-full flex-row justify-between gap-4 pt-8">
					<ConfirmationModal
						title={m.delete_workitem()}
						description={m.delete_workitem_description()}
						onconfirm={deleteWorkitem}
					>
						{#snippet trigger()}
							<Button
								renderAsDiv
								type="icon-cubed-destructive"
								class="flex min-h-12 min-w-12 items-center justify-center"
							>
								<span class="icon-[material-symbols--delete] h-7 w-7 text-white"></span>
							</Button>
						{/snippet}
					</ConfirmationModal>
					<Button class="w-full" type="primary" onclick={save} disabled={!isValid()}>
						{m.save()}
					</Button>
				</div>
			</div>
			<GradientBorder borderRadius={24} />
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
