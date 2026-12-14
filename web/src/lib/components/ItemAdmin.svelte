<script lang="ts">
  import type { ItemKind } from "../api/client";
  import { listConvertProfiles, queueConversion } from "../api/endpoints";
  import { changeLanguageTitle } from "../api/languageEndpoints";
  import { adminEntries, isMusicKind } from "../adminMenu";
  import { queuedNote } from "./convert/queuedNote";
  import ContextMenu, { type MenuItem } from "./ContextMenu.svelte";
  import EditDialog from "./EditDialog.svelte";
  import TagDialog from "./TagDialog.svelte";

  // The admin actions for one item and the dialogs they open. The item page
  // menu and the poster menu both mount this, so they list the same actions.
  interface Props {
    id: string;
    kind: ItemKind;
    /** Where a profile list opens; null while no menu is open. */
    at: { x: number; y: number } | null;
    onsaved: () => void;
    /** A result or error for the person to read. */
    onnote: (text: string) => void;
  }
  const { id, kind, at, onsaved, onnote }: Props = $props();

  let edit = $state<EditDialog>();
  let tags = $state<TagDialog>();
  let profileMenu = $state<MenuItem[] | null>(null);
  // The first menu closes when an entry runs, so the list keeps its own spot.
  let profileAt = $state<{ x: number; y: number } | null>(null);

  const fail = (e: unknown): void => onnote(e instanceof Error ? e.message : String(e));

  async function filterLanguage(): Promise<void> {
    try {
      const n = await changeLanguageTitle(id, "add");
      onnote(n === 0 ? "Already in the language filter" : n === 1 ? "Added to the language filter" : `Added ${n} titles to the language filter`);
    } catch (e) {
      fail(e);
    }
  }

  // Lists the conversion profiles; picking one queues this title under it.
  async function chooseProfile(): Promise<void> {
    profileAt = at;
    try {
      const profiles = await listConvertProfiles();
      if (profiles.length === 0) {
        onnote("No conversion profiles. Add one in Admin, Transcode.");
        return;
      }
      profileMenu = profiles.map((p) => ({
        label: p.name,
        run: async () => {
          try {
            onnote(queuedNote(await queueConversion(p.id, [id])));
          } catch (e) {
            fail(e);
          }
        },
      }));
    } catch (e) {
      fail(e);
    }
  }

  /** The menu entries to list. */
  export function entries(): MenuItem[] {
    return adminEntries(kind, {
      edit: () => void edit?.show(),
      filterLanguage,
      queueConversion: chooseProfile,
      editTags: () => void tags?.show(),
    });
  }
</script>

{#if profileAt && profileMenu}<ContextMenu x={profileAt.x} y={profileAt.y} items={profileMenu} onclose={() => (profileMenu = null)} />{/if}
<EditDialog bind:this={edit} itemId={id} {onsaved} />
{#if isMusicKind(kind)}<TagDialog bind:this={tags} itemId={id} album={kind === "album"} {onsaved} />{/if}
