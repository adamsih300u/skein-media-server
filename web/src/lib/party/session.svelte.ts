import { api, authHeaders, ensureOk, type PartyState } from "../api/client";
import { parseSse } from "./sse";
import type { PartyAction, Target } from "./sync";
import { targetNow } from "./sync";

type Status = "idle" | "connecting" | "live" | "closed";

const RETRIES = 5;

function isState(v: unknown): v is PartyState {
  const s = v as Partial<PartyState> | null;
  return typeof s === "object" && s !== null && typeof s.playing === "boolean" && typeof s.positionMs === "number" && Array.isArray(s.members);
}

/**
 * One member's connection to a watch-together room: the room's latest state,
 * and a way to ask it to play, pause or seek. The stream is read over fetch,
 * so the session token travels in a header.
 */
export class PartySession {
  state = $state<PartyState | null>(null);
  status = $state<Status>("idle");
  error = $state<string | null>(null);

  /** Called with each state as it arrives. */
  onstate: (s: PartyState) => void = () => {};

  #receivedAt = 0;
  #abort: AbortController | undefined;

  constructor(readonly id: string) {}

  /** The room's position now, or null before the first state. */
  target(now = performance.now()): Target | null {
    return this.state ? targetNow(this.state, this.#receivedAt, now) : null;
  }

  /** Joins and follows the room until `leave`, reconnecting after a dropped stream. */
  async join(): Promise<void> {
    this.#abort = new AbortController();
    const signal = this.#abort.signal;
    this.status = "connecting";
    for (let attempt = 0; attempt <= RETRIES && !signal.aborted; attempt++) {
      try {
        const res = await fetch(`/api/v1/parties/${this.id}/events`, { headers: authHeaders(), signal });
        if (!res.ok || !res.body) {
          this.#close(res.status === 409 ? "This room is full." : "This room is gone, or you can't join it.");
          return;
        }
        await this.#read(res.body.getReader(), signal);
        attempt = 0; // it worked for a while; a drop now starts the count again
      } catch {
        if (signal.aborted) return;
      }
      this.status = "connecting";
      await new Promise((r) => setTimeout(r, Math.min(500 * 2 ** attempt, 8000)));
    }
    if (!signal.aborted) this.#close("Lost the connection to the room.");
  }

  async #read(reader: ReadableStreamDefaultReader<Uint8Array>, signal: AbortSignal): Promise<void> {
    const decoder = new TextDecoder();
    let buffer = "";
    while (!signal.aborted) {
      const { done, value } = await reader.read();
      if (done) return;
      const parsed = parseSse(buffer + decoder.decode(value, { stream: true }));
      buffer = parsed.rest;
      for (const e of parsed.events) {
        if (e.event !== "state") continue;
        const s: unknown = JSON.parse(e.data);
        if (!isState(s)) continue;
        this.#receivedAt = performance.now();
        this.state = s;
        this.status = "live";
        this.onstate(s);
      }
    }
  }

  #close(message: string): void {
    this.status = "closed";
    this.error = message;
  }

  /** Asks the room to play, pause or seek. The room's reply comes back as a state. */
  async send(action: PartyAction, seconds: number): Promise<void> {
    ensureOk(
      await api.POST("/parties/{id}/commands", {
        params: { path: { id: this.id } },
        body: { action, positionMs: Math.max(Math.round(seconds * 1000), 0) },
      }),
    );
  }

  leave(): void {
    this.#abort?.abort();
    this.status = "idle";
  }
}
