import { describe, expect, it, vi } from "vitest";
import type { Playlist } from "../api/client";
import { playlistItems, trackItems } from "./trackMenu";

const list = (id: string, name: string): Playlist => ({ id, name, canEdit: true }) as Playlist;
const noop = (): void => undefined;

describe("trackItems", () => {
  it("lists the three actions in a fixed order", () => {
    const labels = trackItems({ playNext: noop, enqueue: noop, choosePlaylist: noop }).map((i) => i.label);
    expect(labels).toEqual(["Play next", "Add to queue", "Add to playlist…"]);
  });

  it("adds Remove, set apart, only when the playlist is editable", () => {
    const items = trackItems({ playNext: noop, enqueue: noop, choosePlaylist: noop, remove: noop });
    expect(items.at(-1)).toMatchObject({ label: "Remove from playlist", divider: true });
  });
});

describe("playlistItems", () => {
  it("numbers equal names so each label stays unique", () => {
    const items = playlistItems([list("1", "Road Trip"), list("2", "Road Trip")], noop, noop);
    expect(items.map((i) => i.label)).toEqual(["Road Trip", "Road Trip (2)", "New playlist…"]);
  });

  it("passes the chosen playlist to pick", () => {
    const pick = vi.fn();
    const a = list("1", "A");
    playlistItems([a], pick, noop)[0]?.run();
    expect(pick).toHaveBeenCalledWith(a);
  });

  it("offers only New playlist when there are none, without a divider", () => {
    expect(playlistItems([], noop, noop)).toEqual([{ label: "New playlist…", run: noop, divider: false }]);
  });
});
