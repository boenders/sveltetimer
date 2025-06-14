<script lang="ts">
	import { DropdownMenu } from 'bits-ui';
	import { Button, GradientBorder } from '$lib/components';
	import { browser } from '$app/environment';
	import { getTheme, setTheme } from '$lib/utils/theme';
	import FrostedBackground from '$lib/components/frosted-background.svelte';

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
			clerk.addListener((event) => {
				loggedIn = clerk.user != null && event.user?.id === clerk.user.id;
			});
		})();
	}

	let selectedTheme = $state(getTheme());

	// Colorscheme picker needs to be implemented
	const selectTheme = (theme: string) => {
		setTheme(theme, 'user');
		selectedTheme = theme;
	};
</script>

<DropdownMenu.Root bind:open {...restProps}>
	<DropdownMenu.Trigger
		class={[
			'group outline-none transition-all duration-200 ease-out',
			'hover:scale-[1.1] active:scale-[1.1]',
			'not-active:data-[state=open]:scale-[1.1]'
		]}
	>
		<Button renderAsDiv type="icon-circular" class="h-10 w-10">
			<span class="icon-[material-symbols--person] text-primary-text-dark text-xl"></span>
		</Button>
	</DropdownMenu.Trigger>
	<DropdownMenu.Portal>
		<DropdownMenu.Content
			sideOffset={10}
			align="end"
			class={[
				'relative cursor-pointer rounded-3xl outline-none',
				'animate-bounce-in data-[state=closed]:animate-scale-out',
				'dark:text-primary-text-dark text-primary-text-light'
			]}
		>
			<FrostedBackground />
			<div class="relative p-2">
				<DropdownMenu.Item
					class={[
						loggedIn
							? 'text-secondary-text-dark hover:bg-background-secondary-dark/50'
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
							? 'text-secondary-text-dark hover:bg-background-secondary-dark/50'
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
						class="text-secondary-text-dark hover:bg-background-secondary-dark/50 flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none"
					>
						<span class="icon-[material-symbols--palette] text-lg"></span>
						<p class="pl-4 pr-8">Colorscheme</p>
						<span class="icon-[material-symbols--chevron-right] text-lg"></span>
					</DropdownMenu.SubTrigger>
					<DropdownMenu.SubContent class="cursor-pointer" sideOffset={16}>
						<div class="relative rounded-2xl p-2">
							<FrostedBackground />
							<DropdownMenu.RadioGroup class="text-secondary-text-dark relative">
								<DropdownMenu.RadioItem
									value="Light"
									class="text-secondary-text-dark hover:bg-background-secondary-dark/50 flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none"
									onclick={() => selectTheme('light')}
								>
									<span class="icon-[material-symbols--light-mode] text-lg"></span>
									<p class="pl-1 pr-4">light</p>
									{#if selectedTheme === 'light'}
										<span class="icon-[material-symbols--check] text-lg"></span>
									{/if}
								</DropdownMenu.RadioItem>
								<DropdownMenu.RadioItem
									value="dark"
									class="text-secondary-text-dark hover:bg-background-secondary-dark/50 flex w-full items-center justify-start rounded-lg px-2 py-1 outline-none"
									onclick={() => selectTheme('dark')}
								>
									<span class="icon-[material-symbols--dark-mode] text-lg"></span>
									<p class="pl-1 pr-4">Dark</p>
									{#if selectedTheme === 'dark'}
										<span class="icon-[material-symbols--check] text-lg"></span>
									{/if}
								</DropdownMenu.RadioItem>
							</DropdownMenu.RadioGroup>
							<GradientBorder />
						</div>
					</DropdownMenu.SubContent>
				</DropdownMenu.Sub>
			</div>
			<GradientBorder />
		</DropdownMenu.Content>
	</DropdownMenu.Portal>
</DropdownMenu.Root>
