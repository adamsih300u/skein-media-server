import SkeinCore

/// Tells the server this phone is playing, for the admin's Now Playing list.
/// A clock of its own, because the player's time callback stops on pause.
extension PlayerModel {
    func startPresence() {
        presence?.cancel()
        presence = Task { [weak self] in
            while !Task.isCancelled {
                await self?.sendPresence()
                try? await Task.sleep(for: .seconds(10))
            }
        }
    }

    func sendPresence() async {
        guard phase == .ready else { return }
        try? await session.service?.reportNowPlaying(
            id: tile.id, positionMs: Int64(position * 1000), durationMs: Int64(duration * 1000), paused: !isPlaying)
    }

    func endPresence() {
        presence?.cancel()
        presence = nil
        let id = tile.id
        let service = session.service
        Task { try? await service?.stopNowPlaying(id: id) }
    }
}
