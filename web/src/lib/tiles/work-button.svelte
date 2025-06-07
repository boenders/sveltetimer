<script lang="ts">
	import { GradientBorder } from '$lib/components';
	import { m } from '$lib/paraglide/messages';
	import type { WorkItem } from '$lib/types';
	import { formatDuration } from '$lib/utils';

	let {
		onclick,
		workitems
	}: {
		onclick: () => void;
		workitems: WorkItem[];
	} = $props();

	const isWorking = $derived(
		workitems.length > 0 && workitems[workitems.length - 1].endTime == null
	);

	const calculateWorkTime = () => {
		if (workitems.length === 0) {
			return '00:00';
		}

		const workTime = workitems
			.filter((workitem) => workitem.itemtype === 'work')
			.reduce((acc, workitem) => {
				return acc + (workitem.endTime ?? Date.now()) - workitem.startTime;
			}, 0);

		return formatDuration(workTime);
	};

	let currentWorkTime = $state(calculateWorkTime());
	$effect(() => {
		currentWorkTime = calculateWorkTime();
		if (workitems.length === 0) return;

		const interval = setInterval(() => {
			currentWorkTime = calculateWorkTime();
		}, 1000);
		return () => clearInterval(interval);
	});
</script>

<div
	class={[
		'relative box-border h-20 w-full rounded-3xl',
		'transition-all duration-200 ease-out hover:scale-[1.02]',
		isWorking ? 'bg-primary' : 'bg-primary-35/80 hover:bg-primary-35',
		'active:scale-[0.98]'
	]}
>
	<button
		class="flex h-full w-full cursor-pointer flex-col items-center justify-center gap-2 px-8"
		{onclick}
	>
		<h3
			class={[
				'text-lg/6 font-bold',
				isWorking ? 'text-primary-text-light dark:text-primary-text-dark' : 'text-primary'
			]}
		>
			{isWorking ? m.stop_work() : m.start_work()}
		</h3>
		<p
			class={[
				'text-body/4',
				isWorking ? 'text-primary-text-light dark:text-primary-text-dark' : 'text-primary'
			]}
		>
			{currentWorkTime}
		</p>
	</button>
	{#if !isWorking}
		<GradientBorder
			class="h-full w-full"
			borderRadius={24}
			accentColor="--color-primary"
			baseColor="--color-primary-35"
		/>
	{/if}
</div>
