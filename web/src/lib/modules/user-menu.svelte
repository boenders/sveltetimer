<script lang="ts">
	import { DropdownMenu } from 'bits-ui';
	import { Button, GradientBorder } from '$lib/components';
	import { browser } from '$app/environment';

	let loggedIn = $state(false);
	let { open = $bindable(false), ...restProps } = $props();

	const logout = () => {
		if (!loggedIn) return;
		const clerk = window.Clerk;
		if (!clerk) return;
		clerk.signOut();
	};

	if (browser) {
		(async () => {
			const clerk = window.Clerk;
			if (!clerk) return;
			if (clerk && !clerk.loaded) await clerk.load({});
			if (clerk && clerk.user) loggedIn = true;
		})();
	}
	// Colorscheme picker needs to be implemented
</script>

<DropdownMenu.Root bind:open {...restProps}>
	<DropdownMenu.Trigger
		class={[
			'group h-10 w-10 cursor-pointer rounded-full outline-none transition-all duration-200 ease-out',
			'bg-background-dark/25 backdrop-blur-md',
			'hover:bg-background-secondary-dark/65 hover:scale-[1.1]',
			'active:bg-background-secondary-dark/65 active:scale-[1.1]',
			'not-active:data-[state=open]:bg-background-secondary-dark/65 not-active:data-[state=open]:scale-[1.1]'
		]}
	>
		<GradientBorder circular={true} borderWidth={1} class="h-full w-full">
			<div class="flex h-full w-full items-center justify-center">
				<span class="icon-[material-symbols--person] text-primary-text-dark text-xl"></span>
			</div>
		</GradientBorder>
	</DropdownMenu.Trigger>
	<DropdownMenu.Portal>
		<DropdownMenu.Content
			sideOffset={10}
			align="end"
			class={[
				'cursor-pointer rounded-2xl outline-none',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'dark:bg-background-secondary-dark/60 dark:text-primary-text-dark',
				'bg-background-secondary-light/60 text-primary-text-light'
			]}
		>
			<GradientBorder borderRadius={16}>
				<div class="p-2">
					<DropdownMenu.Item
						class={[
							loggedIn
								? 'text-secondary-text-dark hover:bg-background-secondary-dark'
								: 'text-tertiary-text-dark cursor-default',
							'flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none'
						]}
					>
						<span class="icon-[material-symbols--person-outline] text-lg"></span>
						<p class="pl-4">User Profile</p>
					</DropdownMenu.Item>
					<DropdownMenu.Item
						class={[
							loggedIn
								? 'text-secondary-text-dark hover:bg-background-secondary-dark'
								: 'text-tertiary-text-dark cursor-default',
							'flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none'
						]}
						onclick={logout}
					>
						<span class="icon-[material-symbols--logout] text-lg"></span>
						<p class="pl-4">Logout</p>
					</DropdownMenu.Item>
					<DropdownMenu.Sub>
						<DropdownMenu.SubTrigger
							class="text-secondary-text-dark hover:bg-background-secondary-dark flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none"
						>
							<span class="icon-[material-symbols--palette] text-lg"></span>
							<p class="pl-4 pr-8">Colorscheme</p>
							<span class="icon-[material-symbols--chevron-right] text-lg"></span>
						</DropdownMenu.SubTrigger>
						<DropdownMenu.SubContent class="cursor-pointer p-4">
							<GradientBorder borderRadius={16}>
								<div class="bg-background-dark rounded-xl p-2">
									<DropdownMenu.RadioGroup class="text-secondary-text-dark">
										<DropdownMenu.RadioItem
											value="Light"
											class="text-secondary-text-dark hover:bg-background-secondary-dark flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none"
										>
											<span class="icon-[material-symbols--light-mode] text-lg"></span>
											<p class="pl-4">light</p>
										</DropdownMenu.RadioItem>
										<DropdownMenu.RadioItem
											value="dark"
											class="text-secondary-text-dark hover:bg-background-secondary-dark flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none"
										>
											<span class="icon-[material-symbols--dark-mode] text-lg"></span>
											<p class="pl-4">Dark</p>
										</DropdownMenu.RadioItem>
										<DropdownMenu.RadioItem
											value="Auto"
											class="text-secondary-text-dark hover:bg-background-secondary-dark flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none"
										>
											<span class="icon-[material-symbols--refresh] text-lg"></span>
											<p class="pl-4">Auto</p>
										</DropdownMenu.RadioItem>
									</DropdownMenu.RadioGroup>
								</div>
							</GradientBorder>
						</DropdownMenu.SubContent>
					</DropdownMenu.Sub>
				</div>
			</GradientBorder>
		</DropdownMenu.Content>
	</DropdownMenu.Portal>
</DropdownMenu.Root>
