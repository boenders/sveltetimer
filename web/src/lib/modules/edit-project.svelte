<script lang="ts">
	import { Button, ConfirmationModal, GradientBorder, TextInput } from '$lib/components';
	import { m } from '$lib/paraglide/messages';
	import type { Project } from '$lib/types';
	import { Dialog } from 'bits-ui';
	import type { Snippet } from 'svelte';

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
		ondelete: (project: Project) => void;
	} = $props();

	let isCreating = $derived(projectProp === undefined);
	let project = $state(
		projectProp
			? { ...projectProp }
			: {
					id: '',
					name: '',
					color: '',
					icon: '',
					createdAt: ''
				}
	);

	const close = () => {
		opened = false;
	};

	const deleteProject = () => {
		console.log('deleteProject');
		close();
	};
</script>

<Dialog.Root bind:open={opened}>
	<Dialog.Trigger class="focus:outline-none focus-visible:outline-none">
		{@render trigger()}
	</Dialog.Trigger>
	<Dialog.Portal>
		<Dialog.Overlay />
		<Dialog.Content
			class={[
				'bg-background-dark/75 w-108 box-border rounded-2xl p-8',
				'flex flex-col items-center justify-start backdrop-blur-2xl',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'fixed left-1/2 top-1/2 origin-center -translate-x-1/2 -translate-y-1/2'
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
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pb-2 pt-6"
				>
					{m.project_name()}
				</p>
				<TextInput bind:value={project.name} />
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pb-2 pt-6"
				>
					{m.project_color()}
				</p>
				<TextInput bind:value={project.color} />
				<p
					class="text-secondary-text-light dark:text-secondary-text-dark text-body self-start pb-2 pt-6"
				>
					{m.project_icon()}
				</p>
				<TextInput bind:value={project.icon} />
				{#if !isCreating}
					<div class="flex w-full flex-row items-center gap-4 pt-8">
						<ConfirmationModal
							title={m.delete_project()}
							description={m.delete_project_description()}
							onconfirm={deleteProject}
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
						<Button type="primary" class="w-full" onclick={close}>
							{m.save()}
						</Button>
					</div>
				{:else}
					<Button type="primary" class="mt-8 w-full" onclick={close}>
						{m.project_create()}
					</Button>
				{/if}
			</div>
			<GradientBorder borderRadius={16} />
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
