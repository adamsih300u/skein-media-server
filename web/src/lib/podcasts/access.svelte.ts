// Whether podcasts are switched on for the signed-in account, so the header
// shows the link only to those who can use it.
import { podcastsEnabled } from "../api/podcastEndpoints";

class PodcastAccess {
  enabled = $state(false);

  async refresh(): Promise<void> {
    this.enabled = await podcastsEnabled().catch(() => false);
  }
}

export const podcastAccess = new PodcastAccess();
