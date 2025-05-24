<script lang="ts">
	import { GradientBorder } from '$lib/components';
	import { m } from '$lib/paraglide/messages';

	let {
		onclick,
		isWorking,
		currentWorkTime
	}: {
		onclick: () => void;
		isWorking: boolean;
		currentWorkTime: string;
	} = $props();
</script>

<div
	class={[
		'bg-primary-35/80 box-border h-20 w-full rounded-3xl',
		'hover:bg-primary-35 transition-all duration-200 ease-out hover:scale-[1.02]',
		'active:scale-[0.98]'
	]}
>
	<GradientBorder
		class="h-full w-full"
		borderRadius={24}
		accentColor="--color-primary"
		baseColor="--color-primary-35"
	>
		<button
			class="flex h-full w-full cursor-pointer flex-col items-center justify-center gap-2 px-8"
			{onclick}
		>
			<h3 class="text-primary text-lg font-bold">{isWorking ? m.stop_work() : m.start_work()}</h3>
			<p class="text-primary">{currentWorkTime}</p>
		</button>
	</GradientBorder>
</div>
