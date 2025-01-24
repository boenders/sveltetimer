<script lang="ts">
  let { label, options, value, onchange }: {
    label: string, 
    options: string[], 
    value: string, 
    onchange: (newValue: string) => void
  } = $props();


  let dropdownContainer: HTMLDivElement;
  let popover: HTMLDivElement;

  let popoverTop = $state(0);
  let popoverLeft = $state(0);
  
  const openModal = () => {
    console.log('Modal open called')
    popoverTop = dropdownContainer.offsetTop + dropdownContainer.clientHeight + 8;
    popoverLeft = dropdownContainer.offsetLeft;
    popover.showPopover();
  }
  const valueSelected = (newValue: string) => {
    onchange(newValue);
    popover.hidePopover();
  }
</script>

<div bind:this={dropdownContainer} class="w-full h-18 relative text-left">
  <div>
    <button 
      type="button" 
      class="inline-flex align-center w-full justify-start gap-x-1.5 rounded-2xl px-5 py-3 
      text-sm font-semibold text-gray-900 shadow-sm

      bg-indigo-light bg-opacity-25 dark:bg-indigo-dark dark:bg-opacity-25
      text-indigo-light dark:text-indigo-dark border-none
      "
      id="menu-button" 
      aria-expanded="true" 
      aria-haspopup="true"
      onclick={openModal}
    >
      <div class="flex flex-col justify-center items-start">
        <p class="text-sm opacity-60" >{ label }</p>
        <p class="text-md">{ value }</p>
      </div>
    </button>
  </div>

  <!--
    Dropdown menu, show/hide based on menu state.

    Entering: "transition ease-out duration-100"
      From: "transform opacity-0 scale-95"
      To: "transform opacity-100 scale-100"
    Leaving: "transition ease-in duration-75"
      From: "transform opacity-100 scale-100"
      To: "transform opacity-0 scale-95"


    (isModalOpen ? "opacity-100 scale-100" : "opacity-0 scale-95")
  -->
  <div 
    bind:this={popover}
    popover="auto"
    class={
    "relative z-10 mt-2 w-56 origin-[30%_0%] rounded-md bg-gray-light-100 dark:bg-gray-dark-100 " +
    "shadow-lg ring-1 ring-black/5 focus:outline-none" }
    style="margin-left: {popoverLeft}px; margin-top: {popoverTop}px"
    role="menu" 
    aria-orientation="vertical" 
    aria-labelledby="menu-button" 
    tabindex="-1"
  >
    <div class="py-1" role="none">
      <!-- Active: "bg-gray-100 text-gray-900 outline-none", Not Active: "text-gray-700" -->
      {#each options as option}
      <button 
        type="submit" 
        class="block w-full px-4 py-2 text-left text-sm text-black dark:text-white  "
        role="menuitem" 
        tabindex="-1" 
        id="menu-item-0"
        onclick={() => valueSelected(option)}
      >{option}</button>
      {/each}
    </div>
  </div>
</div>

<style>
[popover]:popover-open {
  opacity: 1;
  transform: scaleX(1);
}
@starting-style {
  [popover]:popover-open {
    opacity: 0;
    transform: scale(0);
  }
}
[popover] {
  opacity: 0;
  transform: scale(0);

  transition: 
    opacity 0.4s,
    transform 0.4s,
    overlay 0.4s allow-discrete,
    display 0.4s allow-discrete;
}
</style>
