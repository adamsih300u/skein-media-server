<script lang="ts">
  import type { ItemKind } from "../api/client";
  import { listConvertProfiles, queueConversion } from "../api/endpoints";
  import { clearConvertAuto, getConvertAuto, setConvertAuto } from "../api/convertAuto";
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
  // The first menu closes before its entry runs and `at` goes null, so the
  // list opens at the last spot the menu had.
  let profileAt = $state<{ x: number; y: number } | null>(null);
  let lastAt: { x: number; y: number } | null = null;
  $effect(() => {
    if (at) lastAt = at;
  });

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
    profileAt = lastAt;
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

  // Lists the profiles with the current one marked, and Off. Picking one sets
  // the show's auto-queue: its new episodes convert under that profile.
  async function chooseAuto(): Promise<void> {
    profileAt = lastAt;
    try {
      const [profiles, current] = await Promise.all([listConvertProfiles(), getConvertAuto(id)]);
      if (profiles.length === 0) {
        onnote("No conversion profiles. Add one in Admin, Transcode.");
        return;
      }
      const set = (label: string, ok: string, call: () => Promise<void>): MenuItem => ({
        label,
        run: async () => {
          try {
            await call();
            onnote(ok);
          } catch (e) {
            fail(e);
          }
        },
      });
      profileMenu = [
        ...profiles.map((p) =>
          set(p.id === current ? `${p.name} (on)` : p.name, `New episodes convert with ${p.name}`, () => setConvertAuto(id, p.id)),
        ),
        { ...set("Off", "New episodes are left as they are", () => clearConvertAuto(id)), divider: true },
      ];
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
      autoConvert: chooseAuto,
      editTags: () => void tags?.show(),
    });
  }
</script>

{#if profileAt && profileMenu}<ContextMenu x={profileAt.x} y={profileAt.y} items={profileMenu} onclose={() => (profileMenu = null)} />{/if}
<EditDialog bind:this={edit} itemId={id} {onsaved} />
{#if isMusicKind(kind)}<TagDialog bind:this={tags} itemId={id} album={kind === "album"} {onsaved} />{/if}
