<!--
@component
Confirmation modal for destructive actions. Displays a title and description with 
cancel and confirm buttons.
-->
<script lang="ts">
	import { Button, GradientBorder } from '$lib/components';
	import { m } from '$lib/paraglide/messages';

	let dialog: HTMLDialogElement;

	let {
		opened = $bindable(false),
		title,
		description,
		oncancel = () => {},
		onconfirm = () => {}
	}: {
		opened: boolean;
		title: string;
		description: string;
		oncancel?: () => void;
		onconfirm?: () => void;
	} = $props();

	$effect(() => {
		if (opened) {
			dialog.show();
		}
	});

	const handleKeydown = (event: KeyboardEvent) => {
		if (event.key === 'Escape') {
			close();
		} else if (event.key === 'Enter') {
			confirm();
		}
	};

	const close = () => {
		dialog.close();
		opened = false;
		oncancel();
	};

	const confirm = () => {
		dialog.close();
		opened = false;
		onconfirm();
	};
</script>

<svelte:window onkeydown={handleKeydown} />

<dialog
	bind:this={dialog}
	class="top-4/12 left-[calc(1/24*100%)] w-11/12 origin-center bg-transparent md:left-[calc(50%-12rem)] md:w-96"
>
	<div
		class={[
			'bg-background-dark/75 box-border rounded-2xl p-8',
			'flex flex-col items-center justify-start backdrop-blur-2xl'
		]}
	>
		<h3 class="text-primary-text-dark pb-4 text-center text-2xl font-semibold">
			{title}
		</h3>
		<p class="text-secondary-text-dark pb-8 text-center leading-relaxed">
			{description}
		</p>
		<div class="flex w-full flex-row justify-evenly gap-4 pb-2">
			<Button class="w-full" type="tertiary" onclick={close}>
				{m.cancel()}
			</Button>
			<Button type="primary" class="w-full" onclick={confirm}>
				{m.confirm()}
			</Button>
		</div>
	</div>
	<GradientBorder />
</dialog>
