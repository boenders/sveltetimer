<script lang="ts">
  import { clerk } from './AuthService'
  let signinDialog: HTMLDialogElement;
  let signin: HTMLDivElement;
  let profileButton: HTMLDivElement;

  function openSignIn() {
		if (clerk == null) return;
    clerk.mountSignIn(signin);
    signinDialog.showModal();
  }

  if (clerk.user) {
    setTimeout(() => clerk.mountUserButton(profileButton))
  }
</script>

<div class="absolute top-2 right-2">
  {#if clerk && clerk.user}
    <div bind:this={profileButton} id="profile-button"></div>
  {:else}
    <button class="text-white" onclick={openSignIn}>
        Sign-In
    </button>
  {/if}
</div>

<dialog bind:this={signinDialog} class="bg-opacity-0 bg-white">
  <div bind:this={signin} id="sign-in"></div>
</dialog>
