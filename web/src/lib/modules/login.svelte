<script lang="ts">
	import { GradientBorder, TextInput } from '$lib/components';
	import { m } from '$lib/paraglide/messages';

	let dialog: HTMLDialogElement;
	let email = $state('');
	let password = $state('');
	let errorMessage = $state('');
	let loginInProcess = $state(false);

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
		console.log('Received keydown event');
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

				location.reload();
				close();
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
	onkeydown={handleKeydown}
>
	<GradientBorder.Gradient class="box-border rounded-2xl">
		<div
			class={[
				'bg-background-dark box-border rounded-2xl p-8',
				'flex flex-col items-center justify-start'
			]}
		>
			<h3 class="text-primary-text-dark self-start pt-2 pb-8 text-2xl font-semibold">
				{m.login()}
			</h3>
			<p class="text-secondary-text-dark self-start pb-2">{m.email()}</p>
			<TextInput
				onchange={(newValue) => {
					email = newValue.currentTarget.value;
				}}
				type="text"
				placeholder="your@email.com"
				onkeydown={handleKeydown}
			/>
			<p class="text-secondary-text-dark self-start pt-4 pb-2">{m.password()}</p>
			<TextInput
				onchange={(newValue) => {
					password = newValue.currentTarget.value;
				}}
				onkeydown={handleKeydown}
				type="password"
				placeholder="******"
			/>
			{#if errorMessage.length !== 0}
				<p class="text-negative pt-4">{errorMessage}</p>
			{/if}
			<div class="text-primary-text-dark flex w-full flex-row justify-evenly pt-8 pb-2 text-lg">
				<button class="cursor-pointer" onclick={close}>{m.cancel()}</button>
				<button
					class="cursor-pointer"
					onclick={login}
					disabled={email.length === 0 || password.length === 0}
				>
					{m.confirm()}
				</button>
			</div>
		</div>
	</GradientBorder.Gradient>
</dialog>
