import AVFoundation
import SkeinCore

extension PlayerModel {
    /// A snapshot of the player for the statistics panel. Read only while the
    /// panel is open, so it costs nothing otherwise.
    func livePlayback() -> LivePlayback {
        var live = LivePlayback()
        live.position = position
        live.duration = duration
        guard let item = player.currentItem else { return live }
        let now = item.currentTime()
        if now.isNumeric { live.position = now.seconds }
        live.displayWidth = Int(item.presentationSize.width)
        live.displayHeight = Int(item.presentationSize.height)
        if let range = item.loadedTimeRanges.map(\.timeRangeValue).first(where: { $0.containsTime(now) }) {
            live.bufferSeconds = max(range.end.seconds - now.seconds, 0)
        }
        if let event = item.accessLog()?.events.last {
            if event.numberOfDroppedVideoFrames >= 0 { live.droppedFrames = event.numberOfDroppedVideoFrames }
            if event.observedBitrate > 0 { live.networkBitsPerSecond = event.observedBitrate }
        }
        return live
    }
}
