<script lang="ts">
	import { goto } from '$app/navigation';
	import { Button } from '$lib/components';
	import { m } from '$lib/paraglide/messages';

	const gotoGettingStarted = () => {
		// goto('/signup');
		goto('/home');
	};
	const gotoLogin = () => {
		goto('login');
	};
</script>

<div class="flex flex-col items-center">
	<h1 class="text-primary-text-dark/55 pt-[25vh] pb-[8vh] text-5xl font-bold tracking-[-0.15rem]">
		{m.app_name()}
	</h1>
	<h3 class="text-primary-text-dark/40 text-3xl font-bold">{m.app_subtitle()}</h3>
	<div class="flex items-center justify-center space-x-8 pt-[2vh]">
		<Button buttonType="primary" class="w-72" onclick={gotoGettingStarted}>
			{m.get_started()}
		</Button>
		<Button buttonType="secondary" class="w-72" onclick={gotoLogin}>
			{m.log_in()}
		</Button>
	</div>
</div>
