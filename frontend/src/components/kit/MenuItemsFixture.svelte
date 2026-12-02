<script lang="ts">
  import { DropdownMenu } from "bits-ui";

  import type { MenuEntry } from "./menu";
  import MenuItems from "./MenuItems.svelte";

  // For kit.test.ts: a menu's entries rendered open and in place, since a server render leaves out the portal.
  let { items }: { items: MenuEntry[] } = $props();
</script>

<DropdownMenu.Root open>
  <DropdownMenu.ContentStatic forceMount class="k-float k-menu">
    <MenuItems {items} />
  </DropdownMenu.ContentStatic>
</DropdownMenu.Root>
