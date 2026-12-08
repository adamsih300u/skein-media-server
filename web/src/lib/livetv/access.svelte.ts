// Whether the signed-in account has Live TV with channels to watch, so the
// header shows the link only when it leads somewhere.
import { getLiveGuide } from "../api/livetvEndpoints";

class LiveTvAccess {
  enabled = $state(false);

  async refresh(): Promise<void> {
    this.enabled = await getLiveGuide(1).then(
      (g) => g.channels.length > 0,
      () => false,
    );
  }
}

export const liveTvAccess = new LiveTvAccess();
