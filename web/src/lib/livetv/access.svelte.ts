// How many channels the signed-in account may watch, so the header link and
// the Home tile show only when they lead somewhere.
import { getLiveGuide } from "../api/livetvEndpoints";

class LiveTvAccess {
  channels = $state(0);
  enabled = $derived(this.channels > 0);

  async refresh(): Promise<void> {
    this.channels = await getLiveGuide(1).then(
      (g) => g.channels.length,
      () => 0,
    );
  }
}

export const liveTvAccess = new LiveTvAccess();
