<script lang="ts">
  import Dropdown from "$lib/dropdown.svelte";

  const locationOptions = ['Home Office', 'At Company'];
  let currentLocation = $state('Home Office');
</script>

<div class="w-full md:6/12 lg:w-4/12 xl:w-3/12">
  <div 
    class="flex justify-center items-center w-1/2 h-28 rounded-3xl bg-indigo-light dark:bg-indigo-dark bg-opacity-25 dark:bg-opacity-25"
  >
    <p
      class="text-indigo-light dark:text-indigo-dark"
    >
      Start Work
    </p>

  </div>
  <Dropdown label="Current Location" value={currentLocation} options={locationOptions} onchange={(newValue) => currentLocation = newValue} />
</div>
