<script lang="ts">
	import { PinInput, REGEXP_ONLY_DIGITS, type PinInputRootSnippetProps } from 'bits-ui';
	import type { HTMLInputAttributes } from 'svelte/elements';

	type CellProps = PinInputRootSnippetProps['cells'][0];
	let { value = $bindable(), ...props }: HTMLInputAttributes = $props();
</script>

<PinInput.Root maxlength={6} pattern={REGEXP_ONLY_DIGITS} bind:value>
	{#snippet children({ cells })}
		<div class="flex">
			{#each cells as cell}
				{@render Cell(cell)}
			{/each}
		</div>
	{/snippet}
</PinInput.Root>

{#snippet Cell(cell: CellProps)}
	<PinInput.Cell
		{cell}
		class={[
			'focus-override',
			'relative h-14 w-10 text-[2rem]',
			'flex items-center justify-center',
			'transition-all duration-75',
			'border-y border-r first:rounded-l-md first:border-l last:rounded-r-md',
			'border-neutral-gray text-primary-text-dark',
			'outline-0',
			'data-active:outline-1 data-active:outline-white'
		]}
	>
		{#if cell.char !== null}
			<div>
				{cell.char}
			</div>
		{/if}
		{#if cell.hasFakeCaret}
			<div
				class="animate-caret-blink pointer-events-none absolute inset-0 flex items-center justify-center"
			>
				<div class="h-8 w-px bg-white"></div>
			</div>
		{/if}
	</PinInput.Cell>
{/snippet}
