<script lang="ts">
	import { browser } from '$app/environment';
	import { goto } from '$app/navigation';
	import { Button, GradientBorder } from '$lib/components';
	import { Login, SignUp } from '$lib/modules';
	import { m } from '$lib/paraglide/messages';

	let loginOpened = $state(false);
	let signUpOpened = $state(false);

	const gotoGettingStarted = () => {
		signUpOpened = true;
		setTimeout(() => (signUpOpened = false), 100);
	};
	const gotoLogin = () => {
		loginOpened = true;
		setTimeout(() => (loginOpened = false), 100);
	};
	const gotoYourPage = () => {
		goto('/home');
	};

	let clerkPromise: Promise<unknown> = (async () => {
		// If not in browser do not check authentication.
		if (!browser) return false;

		// If clerk is not available guess user is unauthenticated.
		const clerk = window.Clerk;
		if (!clerk) return false;

		// Await clerk load if not done yet and check if user is authenticated.
		if (!clerk.loaded) await clerk.load({});
		return clerk.user != null;
	})();
</script>

<div class="flex flex-col items-center">
	<h1 class="text-primary-text-dark/55 pt-[25vh] pb-[8vh] text-5xl font-bold tracking-[-0.15rem]">
		{m.app_name()}
	</h1>
	<h3 class="text-primary-text-dark/40 text-3xl font-bold">{m.app_subtitle()}</h3>
	<div class="flex items-center justify-center space-x-8 pt-[2vh]">
		{#await clerkPromise then loggedIn}
			{#if loggedIn}
				<Button type="primary" large class="min-w-72" onclick={gotoYourPage}>
					{m.to_your_page()}
				</Button>
			{:else}
				<Button type="primary" large class="min-w-72" onclick={gotoGettingStarted}>
					{m.get_started()}
				</Button>
				<Button type="secondary" large class="min-w-72" onclick={gotoLogin}>
					{m.log_in()}
				</Button>
			{/if}
		{/await}
	</div>
</div>

<Login bind:opened={loginOpened} />
<SignUp bind:opened={signUpOpened} />
