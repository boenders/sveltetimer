<script lang="ts">
	import { goto } from '$app/navigation';
	import { Button, GradientBorder, TextInput } from '$lib/components';
	import FrostedBackground from '$lib/components/frosted-background.svelte';
	import { m } from '$lib/paraglide/messages';

	let dialog: HTMLDialogElement;
	let email = $state('');
	let password = $state('');
	let errorMessage = $state('');
	let loginInProcess = $state(false);
	let loginSuccessfull = $state(false);

	let {
		opened = $bindable(false)
	}: {
		opened: boolean;
	} = $props();

	$effect(() => {
		if (opened) {
			dialog.show();
		}
	});

	const handleKeydown = (event: KeyboardEvent) => {
		if (event.key === 'Enter' && email.length !== 0 && password.length !== 0) {
			login();
		} else if (event.key === 'Escape') {
			close();
		}
	};

	const close = () => {
		email = '';
		password = '';
		errorMessage = '';
		dialog.close();
		opened = false;
	};

	const login = async () => {
		const clerk = window.Clerk;
		// Should display an Error if it fails
		if (clerk == null || clerk.client == null || loginInProcess) return;

		try {
			loginInProcess = true;
			const signInAttempt = await clerk.client.signIn.create({
				identifier: email,
				password
			});

			if (signInAttempt.status === 'complete') {
				console.log('Sign In successfull');
				await clerk.setActive({ session: signInAttempt.createdSessionId });

				loginInProcess = false;
				loginSuccessfull = true;
				goto('/home');
			} else {
				// Should display an error to the user.
				console.error(signInAttempt.status);
			}
		} catch (error) {
			// Should display an error to the user.
			console.error('Got an error', JSON.stringify(error));
			const errorObject = error as Error;
			if (
				'errors' in errorObject &&
				Array.isArray(errorObject.errors) &&
				errorObject.errors.length > 0
			) {
				errorMessage = errorObject.errors[0].message as string;
			}
		} finally {
			loginInProcess = false;
		}
	};
</script>

<dialog
	bind:this={dialog}
	class="top-4/12 left-[calc(1/24*100%)] w-11/12 origin-center bg-transparent md:left-[calc(50%-12rem)] md:w-96"
>
	<FrostedBackground isModal class="rounded-3xl" />
	<div class={['relative box-border flex flex-col items-center justify-start rounded-3xl p-8']}>
		<h3 class="text-primary-text-dark self-start pb-8 pt-2 text-2xl font-semibold">
			{m.login()}
		</h3>
		<p class="text-secondary-text-dark self-start pb-2">{m.email()}</p>
		<TextInput
			bind:value={email}
			type="text"
			placeholder="your@email.com"
			onkeydown={handleKeydown}
		/>
		<p class="text-secondary-text-dark self-start pb-2 pt-4">{m.password()}</p>
		<TextInput
			bind:value={password}
			onkeydown={handleKeydown}
			type="password"
			placeholder="******"
		/>
		{#if errorMessage.length !== 0}
			<p class="text-negative pt-4">{errorMessage}</p>
		{/if}
		<div class="flex w-full flex-row justify-evenly gap-4 pb-2 pt-8">
			<Button class="min-w-32" type="secondary" onclick={close}>
				{m.cancel()}
			</Button>
			<Button
				type="secondary"
				class="min-w-32"
				onclick={login}
				disabled={email.length === 0 || password.length === 0}
				loading={loginInProcess}
			>
				{#if loginSuccessfull}
					<span class="icon-[material-symbols--check-circle] text-xl"></span>
				{:else}
					{m.confirm()}
				{/if}
			</Button>
		</div>
	</div>
	<GradientBorder borderRadius={24} />
</dialog>
