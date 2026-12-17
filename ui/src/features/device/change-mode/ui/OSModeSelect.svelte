<script lang="ts">
  import { Button, Modal, ModalActions, Segment, Stack, Typography } from '@naco-ui/svelte'
  import { fsd } from 'feature-sliced-svelte'

  import { isKeysDirtyStore } from '$entities/keys'
  import { modeChanged, modeStore, type OSMode, osModeOptions } from '$shared/model'

  let selected: string = $modeStore
  let pendingMode: OSMode | null = null
  $: selected = $modeStore

  function handleChange (e: CustomEvent<string>) {
    const mode = e.detail as OSMode
    if ($isKeysDirtyStore) {
      pendingMode = mode
      return
    }
    modeChanged(mode)
  }

  function handleConfirm () {
    if (pendingMode) modeChanged(pendingMode)
    pendingMode = null
  }

  function handleCancel () {
    // Segment already shows the clicked option; put it back
    selected = $modeStore
    pendingMode = null
  }
</script>

<div use:fsd={'features/OSModeSelect'}>
  <Segment bind:value={selected} on:change={handleChange} options={osModeOptions} />
</div>

<Modal fixed open={pendingMode !== null} width={400}>
  <Typography>
    You have unsaved key changes. Switching mode will discard them.
  </Typography>
  <ModalActions slot="actions">
    <Stack gap="m" justify="end" direction="horizontal">
      <Button on:click={handleCancel}>Cancel</Button>
      <Button on:click={handleConfirm} color="error">Discard and switch</Button>
    </Stack>
  </ModalActions>
</Modal>
