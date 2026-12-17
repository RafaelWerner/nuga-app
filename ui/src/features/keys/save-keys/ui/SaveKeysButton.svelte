<script lang="ts">
  import { Button } from '@naco-ui/svelte'
  import { fsd } from 'feature-sliced-svelte'

  import { isKeysDirtyStore, isKeysSavingStore, keysSaved } from '$entities/keys'
</script>

<div use:fsd={'features/SaveKeysButton'}>
  <Button
    disabled={!$isKeysDirtyStore || $isKeysSavingStore}
    on:click={() => keysSaved()}
  >
    {$isKeysSavingStore ? 'Saving…' : 'Save'}
  </Button>
</div>
