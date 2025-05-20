<script lang="ts">
	import { GradientBorder, TextInput, PinInput } from '$lib/components';
	import Button from '$lib/components/button.svelte';
	import { m } from '$lib/paraglide/messages';
	import { UserManagementService } from '$lib/services/UserManagementService.svelte';

	let dialog: HTMLDialogElement;
	let email = $state('');
	let password = $state('');
	let errorMessage = $state('');
	let step = $state<'initial' | 'verify'>('initial');
	let emailCode = $state('');
	let signUpInProcess = $state(false);
	let signUpSuccessfull = $state(false);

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
			signUp();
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
		step = 'initial';
		emailCode = '';
	};

	const signUp = async () => {
		const clerk = window.Clerk;
		// Should display an Error if it fails
		if (clerk == null || clerk.client == null || signUpInProcess) return;

		try {
			signUpInProcess = true;
			await clerk.client.signUp.create({ emailAddress: email, password });
			await clerk.client.signUp.prepareEmailAddressVerification();
			step = 'verify';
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
			signUpInProcess = false;
			errorMessage = '';
		}
	};

	const verifyEmail = async () => {
		const clerk = window.Clerk;
		// Should display an Error if it fails
		if (clerk == null || clerk.client == null || signUpInProcess) return;

		try {
			const attempt = await clerk.client.signUp.attemptEmailAddressVerification({
				code: emailCode
			});

			if (attempt.status === 'complete') {
				await clerk.setActive({ session: attempt.createdSessionId });
				signUpInProcess = false;
				signUpSuccessfull = true;
				await UserManagementService.createUser(attempt.createdUserId as string);

				setTimeout(() => {
					location.reload();
				}, 500);
			} else {
				// Should display an error to the user.
				console.error(attempt.status);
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
			signUpInProcess = false;
		}
	};
</script>

<dialog
	bind:this={dialog}
	class="top-4/12 left-[calc(1/24*100%)] w-11/12 origin-center bg-transparent md:left-[calc(50%-12rem)] md:w-96"
	onkeydown={handleKeydown}
>
	<GradientBorder class="box-border rounded-2xl">
		<div
			class={[
				'bg-background-dark/90 box-border rounded-2xl p-8',
				'flex flex-col items-center justify-start backdrop-blur-lg'
			]}
		>
			{#if step === 'initial'}
				<h3 class="text-primary-text-dark self-start pb-8 pt-2 text-2xl font-semibold">
					{m.sign_up()}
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
				<div class="flex w-full flex-row justify-evenly pb-2 pt-8">
					<Button type="tertiary" class="min-w-32" onclick={close}>{m.cancel()}</Button>
					<Button
						type="tertiary"
						class="min-w-32"
						loading={signUpInProcess}
						onclick={signUp}
						disabled={email.length === 0 || password.length === 0}
					>
						{m.confirm()}
					</Button>
				</div>
			{:else if step === 'verify'}
				<h3 class="text-primary-text-dark self-start pb-8 pt-2 text-2xl font-semibold">
					{m.verify_email()}
				</h3>
				<p class="text-secondary-text-dark self-start pb-2">{m.email_code()}</p>
				<PinInput
					bind:value={emailCode}
					type="text"
					placeholder="123456"
					onkeydown={handleKeydown}
				/>
				{#if errorMessage.length !== 0}
					<p class="text-negative pt-4">{errorMessage}</p>
				{/if}
				<div class="flex w-full flex-row justify-evenly pb-2 pt-8">
					<Button type="tertiary" class="min-w-32" onclick={close}>{m.cancel()}</Button>
					<Button
						type="tertiary"
						class="min-w-32"
						onclick={verifyEmail}
						disabled={emailCode.length === 0}
						loading={signUpInProcess}
					>
						{#if signUpSuccessfull}
							<span class="icon-[material-symbols--check-circle] text-xl"></span>
						{:else}
							{m.confirm()}
						{/if}
					</Button>
				</div>
			{/if}
		</div>
	</GradientBorder>
</dialog>
