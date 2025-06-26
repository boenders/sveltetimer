<script lang="ts">
	import { Button, ConfirmationModal, GradientBorder, TextInput } from '$lib/components';
	import GridSelect from '$lib/components/grid-select.svelte';
	import { m } from '$lib/paraglide/messages';
	import type { Project } from '$lib/types';
	import { Dialog } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import { gentlePaletteHex, poppyPalette, resolveColor, workAndProjectIcons } from '$lib/utils';
	import { v4 as uuid } from 'uuid';

	let {
		trigger,
		opened = $bindable(false),
		project: projectProp,
		onsave,
		ondelete
	}: {
		trigger: Snippet;
		opened?: boolean;
		project?: Project;
		onsave: (project: Project) => void;
		ondelete: (project: string) => void;
	} = $props();

	let isCreating = $derived(projectProp === undefined);
	let project = $state<Project>(
		projectProp
			? { ...projectProp }
			: {
					id: uuid(),
					name: '',
					color: '',
					icon: '',
					workitems: [],
					daysWorked: 0,
					timeWorked: 0
				}
	);

	const deleteClicked = () => {
		ondelete(project.id);
		opened = false;
	};
	const saveClicked = () => {
		onsave({ ...project });
		opened = false;
	};

	const colorOptions = $derived([...gentlePaletteHex, ...poppyPalette.keys()]);
</script>

<Dialog.Root bind:open={opened}>
	<Dialog.Trigger class="focus:outline-none focus-visible:outline-none">
		{@render trigger()}
	</Dialog.Trigger>
	<Dialog.Portal>
		<Dialog.Overlay />
		<Dialog.Content
			class={[
				'bg-background-dark/75 box-border w-108 rounded-2xl p-8',
				'flex flex-col items-center justify-start backdrop-blur-2xl',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'fixed top-1/2 left-1/2 origin-center -translate-x-1/2 -translate-y-1/2'
			]}
		>
			<div class="flex w-full flex-row justify-between">
				<h3 class="text-primary-text-dark grow self-start text-2xl font-semibold">
					{isCreating ? m.create_project() : m.edit_project()}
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
					{m.project_name()}
				</p>
				<TextInput bind:value={project.name} />
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pt-6 pb-2"
				>
					{m.project_color()}
				</p>
				<GridSelect bind:value={project.color} options={colorOptions}>
					{#snippet label(option)}
						{@const color = resolveColor(option)}
						<div
							class={[
								'group-data-[active=true]:border-neutral-gray flex h-10 w-10 border-2',
								'box-border items-center justify-center rounded-full bg-clip-content p-1',
								'border-transparent transition-all duration-200 ease-out',
								'hover:not-group-data-[active=true]:border-neutral-gray/20 hover:cursor-pointer',
								'active:scale-95 active:cursor-pointer',
								'focus:outline-none focus-visible:outline-none'
							]}
							style:background-color={`#${color}`}
						></div>
					{/snippet}
				</GridSelect>
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pt-6 pb-2"
				>
					{m.project_icon()}
				</p>
				<GridSelect bind:value={project.icon} options={workAndProjectIcons}>
					{#snippet label(option)}
						<div
							class={[
								'flex items-center justify-center rounded-xl border-2 p-1',
								'group-data-[active=true]:border-neutral-gray border-transparent',
								'hover:bg-neutral-gray/20 transition-all duration-200 ease-out',
								'hover:cursor-pointer active:scale-95 active:cursor-pointer'
							]}
						>
							<span class={[`icon-[material-symbols--${option}]`, 'h-6 w-6 text-white']}></span>
						</div>
					{/snippet}
				</GridSelect>
				{#if !isCreating}
					<div class="flex w-full flex-row items-center gap-4 pt-8">
						<ConfirmationModal
							title={m.delete_project()}
							description={m.delete_project_description()}
							onconfirm={deleteClicked}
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
						<Button type="primary" class="w-full" onclick={saveClicked}>
							{m.save()}
						</Button>
					</div>
				{:else}
					<Button type="primary" class="mt-8 w-full" onclick={saveClicked}>
						{m.project_create()}
					</Button>
				{/if}
			</div>
			<GradientBorder borderRadius={16} />
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
