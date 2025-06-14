<script lang="ts">
	import { browser } from '$app/environment';
	import { page } from '$app/state';
	import { UserMenu } from '$lib/modules';
	import { m } from '$lib/paraglide/messages';
	import '../app.css';

	let { children } = $props();
	let isHomePage = $state(page.url.pathname.includes('home'));

	$effect(() => {
		isHomePage = page.url.pathname.includes('home');
	});
</script>

<!-- Page content -->
<div class="flex items-start justify-center">
	<div class="xl:w-7xl box-border w-screen p-4">
		<div class="flex items-start justify-between">
			{#if isHomePage}
				<h1 class="text-primary-text-dark text-3xl font-bold">
					{m.app_name()}
				</h1>
			{:else}
				<div></div>
			{/if}
			<UserMenu />
		</div>
		{@render children()}
	</div>
</div>

<!-- Application background image-->
<img
	src="/background.webp"
	alt="background"
	class="absolute left-0 top-0 -z-50 h-screen w-screen object-cover"
/>

<!-- 
This is a hack to make the iconify icons work 
The icons are preloaded in the layout, so that they are available for the home page.
Otherwise they would not be included during the build process.
 -->
{#if false}
	<span class="icon-[material-symbols--home-rounded] opacity-0"></span>
	<span class="icon-[material-symbols--domain-rounded] opacity-0"></span>
	<span class="icon-[material-symbols--hardware-rounded] opacity-0"></span>
	<span class="icon-[material-symbols--work] opacity-0"></span>
	<span class="icon-[material-symbols--business-center] opacity-0"></span>
	<span class="icon-[material-symbols--workspaces] opacity-0"></span>
	<span class="icon-[material-symbols--insights] opacity-0"></span>
	<span class="icon-[material-symbols--analytics] opacity-0"></span>
	<span class="icon-[material-symbols--assessment] opacity-0"></span>
	<span class="icon-[material-symbols--bug-report] opacity-0"></span>
	<span class="icon-[material-symbols--build] opacity-0"></span>
	<span class="icon-[material-symbols--calendar-month] opacity-0"></span>
	<span class="icon-[material-symbols--task-alt] opacity-0"></span>
	<span class="icon-[material-symbols--account-tree] opacity-0"></span>
	<span class="icon-[material-symbols--assignment] opacity-0"></span>
	<span class="icon-[material-symbols--checklist] opacity-0"></span>
	<span class="icon-[material-symbols--hub] opacity-0"></span>
	<span class="icon-[material-symbols--pending-actions] opacity-0"></span>
	<span class="icon-[material-symbols--timeline] opacity-0"></span>
	<span class="icon-[material-symbols--gantt-chart] opacity-0"></span>
	<span class="icon-[material-symbols--rule] opacity-0"></span>
	<span class="icon-[material-symbols--query-stats] opacity-0"></span>
	<span class="icon-[material-symbols--next-plan] opacity-0"></span>
	<span class="icon-[material-symbols--groups] opacity-0"></span>
	<span class="icon-[material-symbols--handshake] opacity-0"></span>
	<span class="icon-[material-symbols--support-agent] opacity-0"></span>
	<span class="icon-[material-symbols--forum] opacity-0"></span>
	<span class="icon-[material-symbols--quickreply] opacity-0"></span>
	<span class="icon-[material-symbols--add-comment] opacity-0"></span>
	<span class="icon-[material-symbols--share] opacity-0"></span>
	<span class="icon-[material-symbols--campaign] opacity-0"></span>
	<span class="icon-[material-symbols--present-to-all] opacity-0"></span>
	<span class="icon-[material-symbols--connect-without-contact] opacity-0"></span>
	<span class="icon-[material-symbols--folder] opacity-0"></span>
	<span class="icon-[material-symbols--folder-open] opacity-0"></span>
	<span class="icon-[material-symbols--description] opacity-0"></span>
	<span class="icon-[material-symbols--attachment] opacity-0"></span>
	<span class="icon-[material-symbols--cloud-upload] opacity-0"></span>
	<span class="icon-[material-symbols--cloud-download] opacity-0"></span>
	<span class="icon-[material-symbols--drive-file-move] opacity-0"></span>
	<span class="icon-[material-symbols--snippet-folder] opacity-0"></span>
	<span class="icon-[material-symbols--rule-folder] opacity-0"></span>
	<span class="icon-[material-symbols--file-present] opacity-0"></span>
{/if}
