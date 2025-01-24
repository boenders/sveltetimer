<script lang="ts">
  import Dropdown from "$lib/dropdown.svelte";

  const locationOptions = ['Home Office', 'At Company'];
  let currentLocation = $state('Home Office');
</script>

<div class="w-full md:6/12 lg:w-4/12 xl:w-3/12">
  <div class="flex flex-row">
    <div 
      class="w-1/2 h-36 box-border p-2 pr-1 pb-1"
    >
      <div class="w-full h-full rounded-2xl flex justify-center items-center bg-indigo-light dark:bg-indigo-dark bg-opacity-25 dark:bg-opacity-25">
        <p
          class="text-indigo-light dark:text-indigo-dark"
        >
          Start Work
        </p>
      </div>
    </div>
    <div class="flex flex-col w-1/2 h-36 box-border p-2 pl-1 pb-1">
      <div class="box-border pb-1">
      <Dropdown 
        label="Current Location" 
        value={currentLocation} 
        options={locationOptions} 
        onchange={(newValue) => currentLocation = newValue} 
      />
        </div>
      <div class="w-full h-1/2 pt-1">
        <button class={
            "w-full h-full flex justify-center items-center box-border rounded-2xl " +
            "bg-indigo-light dark:bg-indigo-dark bg-opacity-25 dark:bg-opacity-25 text-indigo-light dark:text-indigo-dark"
          }>
          Select Day
        </button>
      </div>
    </div>
  </div>
  <div  class="p-2 pt-1">
    <Dropdown 
      label="Current Project" 
      value={currentLocation} 
      options={locationOptions} 
      onchange={(newValue) => currentLocation = newValue} />
  </div>
</div>
