<script lang="ts">
	import '../app.css';
	let { children } = $props();
</script>

{@render children()}

<img
	src="/background.svg"
	alt="background"
	class="absolute top-0 left-0 -z-50 h-screen w-screen object-cover"
/>
