<script lang="ts">
	import '../app.css';
	let { children } = $props();
</script>

<div class="w-screen h-screen flex justify-center items-start bg-white dark:bg-black">
  {@render children()}
</div>
