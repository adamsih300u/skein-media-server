// The device's clock. Reading `now` inside a derived value or a template keeps
// it current, so an end time slides later while playback is paused.
import { createSubscriber } from "svelte/reactivity";

const subscribe = createSubscriber((update) => {
  const timer = setInterval(update, 5000);
  return () => clearInterval(timer);
});

export const wallClock = {
  get now(): number {
    subscribe();
    return Date.now();
  },
};
