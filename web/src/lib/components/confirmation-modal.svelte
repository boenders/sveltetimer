<!--
@component
Confirmation modal for destructive actions. Displays a title and description with 
cancel and confirm buttons.
-->
<script lang="ts">
	import { Button, GradientBorder } from '$lib/components';
	import { m } from '$lib/paraglide/messages';
	import { AlertDialog } from 'bits-ui';
	import type { Snippet } from 'svelte';

	let {
		opened = $bindable(false),
		trigger,
		title,
		description,
		onconfirm = () => {}
	}: {
		opened?: boolean;
		trigger: Snippet;
		title: string;
		description: string;
		onconfirm?: () => void;
	} = $props();

	const handleKeydown = (event: KeyboardEvent) => {
		if (!opened) return;
		if (event.key === 'Escape') {
			close();
		} else if (event.key === 'Enter') {
			console.log('confirm');
			confirm();
		}
	};
	const confirm = () => {
		opened = false;
		onconfirm();
	};
</script>

<svelte:window onkeydown={handleKeydown} />

<AlertDialog.Root bind:open={opened}>
	<AlertDialog.Trigger class="focus:outline-none focus-visible:outline-none">
		{@render trigger()}
	</AlertDialog.Trigger>
	<AlertDialog.Portal>
		<AlertDialog.Overlay />
		<AlertDialog.Content
			class={[
				'm-auto w-96 rounded-2xl px-6 py-4',
				'bg-background-light/75 dark:bg-background-dark/75 backdrop-blur-2xl',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'fixed left-1/2 top-1/2 origin-center -translate-x-1/2 -translate-y-1/2'
			]}
		>
			<AlertDialog.Title class="text-primary-text-dark pb-2 text-xl font-semibold">
				{title}
			</AlertDialog.Title>
			<AlertDialog.Description class="text-secondary-text-dark text-body pb-4">
				{description}
			</AlertDialog.Description>
			<div class="flex w-full flex-row justify-evenly gap-4 pb-2">
				<AlertDialog.Cancel>
					<Button type="tertiary" renderAsDiv>{m.cancel()}</Button>
				</AlertDialog.Cancel>
				<AlertDialog.Action onclick={confirm}>
					<Button type="primary" renderAsDiv>{m.confirm()}</Button>
				</AlertDialog.Action>
			</div>
			<GradientBorder borderRadius={24} />
		</AlertDialog.Content>
	</AlertDialog.Portal>
</AlertDialog.Root>
