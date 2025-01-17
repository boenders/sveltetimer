<script lang="ts">
  let { label, options, value, onchange }: {
    label: string, 
    options: string[], 
    value: string, 
    onchange: (newValue: string) => void
  } = $props();


  let isModalOpen = $state(false);
  
  const openModal = () => {
    console.log('Modal open called')
    isModalOpen = !isModalOpen;
  }
  const valueSelected = (newValue: string) => {
    onchange(newValue);
  }
</script>

<div class="relative inline-block text-left">
  <div>
    <button 
      type="button" 
      class="inline-flex w-full justify-center gap-x-1.5 rounded-2xl px-4 py-3 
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
  -->
  <div 
    class={
    "absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white " +
    "shadow-lg ring-1 ring-black/5 focus:outline-none transition " +
    (isModalOpen ? "opacity-100 scale-100" : "opacity-0 scale-95")
    }
    role="menu" 
    aria-orientation="vertical" 
    aria-labelledby="menu-button" 
    tabindex="-1"
  >
    <div class="py-1" role="none">
      <!-- Active: "bg-gray-100 text-gray-900 outline-none", Not Active: "text-gray-700" -->
      <button 
        type="submit" 
        class="block w-full px-4 py-2 text-left text-sm text-gray-700" 
        role="menuitem" 
        tabindex="-1" 
        id="menu-item-0"
        onclick={() => valueSelected('Account Settings')}
      >Account Settings</button>
      <button type="submit" class="block w-full px-4 py-2 text-left text-sm text-gray-700" role="menuitem" tabindex="-1" id="menu-item-3">Support</button>
      <button type="submit" class="block w-full px-4 py-2 text-left text-sm text-gray-700" role="menuitem" tabindex="-1" id="menu-item-3">Licenses</button>
      <button type="submit" class="block w-full px-4 py-2 text-left text-sm text-gray-700" role="menuitem" tabindex="-1" id="menu-item-3">Sign out</button>
    </div>
  </div>
</div>

