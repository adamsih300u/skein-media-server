import AVFoundation
import Foundation
import Observation
import SkeinCore

/// Keeps one player in step with a watch-together room (ADR 0065). It asks
/// the room for its state every 3 seconds, as the Roku does, and sends your
/// own pause, play and seek at once. `PartySync` holds the rules.
@MainActor
@Observable
final class PartyFollower {
    /// A line over the picture: who is watching, or why the room ended.
    private(set) var banner: String?

    @ObservationIgnored private let id: String
    @ObservationIgnored private let host: Bool
    @ObservationIgnored private let service: SkeinService
    @ObservationIgnored private weak var model: PlayerModel?
    @ObservationIgnored private var sync = PartySync()
    @ObservationIgnored private var latest: PartyState?
    @ObservationIgnored private var arrivedAt = 0.0
    @ObservationIgnored private var names = ""
    @ObservationIgnored private var beat: Task<Void, Never>?
    @ObservationIgnored private var bannerTimer: Task<Void, Never>?
    @ObservationIgnored private var opened = false

    init(id: String, host: Bool, service: SkeinService, model: PlayerModel) {
        self.id = id
        self.host = host
        self.service = service
        self.model = model
    }

    /// Called once the video runs. The host starts the room; everyone starts polling.
    func opened(at seconds: Double) {
        applyLatest()
        guard !opened else { return }
        opened = true
        if host { say(.play, seconds: seconds) }
        beat = Task { [weak self] in
            while !Task.isCancelled {
                await self?.poll()
                try? await Task.sleep(for: .seconds(3))
            }
        }
    }

    func stop() {
        beat?.cancel()
        bannerTimer?.cancel()
        let room = id
        let service = service
        Task { try? await service.leaveParty(id: room) }
    }

    /// Tells the room what you just did.
    func say(_ action: PartyAction, seconds: Double) {
        sync.noteCommand(at: Date.timeIntervalSinceReferenceDate)
        let room = id
        let service = service
        let ms = Int64(max(seconds.isFinite ? seconds : 0, 0) * 1000)
        Task { try? await service.sendPartyCommand(id: room, action: action, positionMs: ms) }
    }

    private func poll() async {
        do {
            switch try await service.pollParty(id: id) {
            case .closed: end("The room has closed.")
            case .full: end("The room is full.")
            case .state(let state): receive(state)
            }
        } catch {
            // A missed beat. The next one tries again.
        }
    }

    private func end(_ message: String) {
        beat?.cancel()
        show(message)
    }

    private func receive(_ state: PartyState) {
        let now = Date.timeIntervalSinceReferenceDate
        guard sync.accept(rev: state.rev, now: now) else { return }
        latest = state
        arrivedAt = now
        showMembers(state.members)
        applyLatest()
    }

    /// Moves the video to where the room is. Nothing moves before playback starts.
    private func applyLatest() {
        guard let state = latest, let model, model.phase == .ready else { return }
        let player = model.player
        let moves = PartySync.moves(
            positionMs: state.positionMs, playing: state.playing,
            age: Date.timeIntervalSinceReferenceDate - arrivedAt,
            playerPlaying: player.timeControlStatus != .paused,
            playerSeconds: player.currentTime().seconds)
        for move in moves {
            switch move {
            case .play: player.play()
            case .pause: player.pause()
            case .seek(let seconds): model.follow(seekTo: seconds)
            }
        }
    }

    private func showMembers(_ members: [String]) {
        let joined = members.joined(separator: ", ")
        guard joined != names else { return }
        names = joined
        if members.count > 1 { show("Watching together: \(joined)") }
    }

    private func show(_ message: String) {
        banner = message
        bannerTimer?.cancel()
        bannerTimer = Task { [weak self] in
            try? await Task.sleep(for: .seconds(6))
            if !Task.isCancelled { self?.banner = nil }
        }
    }
}
