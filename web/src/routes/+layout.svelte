<script lang="ts">
	import '../app.css';
	let { children } = $props();
</script>

<!-- Page content -->
<div class="flex items-start justify-center">
	<div class="box-border w-screen p-4 xl:w-7xl">
		{@render children()}
	</div>
</div>

<!-- Application background image-->
<img
	src="/background.svg"
	alt="background"
	class="absolute top-0 left-0 -z-50 h-screen w-screen object-cover"
/>
