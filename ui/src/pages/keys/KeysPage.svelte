<script lang="ts">
  import { Stack, Typography } from '@naco-ui/svelte'
  import { fsd } from 'feature-sliced-svelte'

  import { selectedKeyStore } from '$entities/keys'
  import { DeviceSupports, OSModeSelect } from '$features/device'
  import { EditMacroModal, SaveKeysButton } from '$features/keys'
  import { KeySettings, KeysNotSupported } from '$widgets'

  $: selectedKey = $selectedKeyStore
</script>

<div use:fsd={'pages/KeysPage'}>
  <Stack gap="m">
    <DeviceSupports capability="keys">
      <OSModeSelect />
      <KeySettings keyCode={selectedKey.code} />
      {#if selectedKey?.secondaryCode}
        <KeySettings keyCode={selectedKey.secondaryCode} secondary />
      {/if}
      {#if selectedKey?.tertiaryCode}
        <KeySettings keyCode={selectedKey.tertiaryCode} secondary shifted />
      {/if}
      {#if selectedKey.readonly && selectedKey.code !== 'none'}
        <Typography align="center" color="tertiary" variant="caption-m">
          This button is read-only. Its actions cannot be changed
        </Typography>
      {/if}
      <SaveKeysButton />
      <KeysNotSupported slot="not-supported" />
    </DeviceSupports>
  </Stack>
  <EditMacroModal />
</div>
