import AVFoundation
import Combine
import Observation
import SkeinAPI
import SkeinCore
import UIKit

/// One playback session: asks the server how to play the item, drives
/// AVPlayer (which decodes in hardware through VideoToolbox), keeps the power
/// settings current, reports progress sparingly and feeds subtitles.
@MainActor
@Observable
final class PlayerModel {
    enum Phase: Equatable { case loading, ready, failed(String) }

    let tile: Tile
    let player = AVPlayer()
    private(set) var phase: Phase = .loading
    private(set) var isPlaying = false
    private(set) var position: Double = 0
    private(set) var duration: Double = 0
    private(set) var audioTracks: [TrackOption] = []
    private(set) var subtitleTracks: [TrackOption] = []
    private(set) var audioIndex: Int?
    private(set) var subtitleIndex: Int?
    /// Set once you pick a track; the server's starting track then no longer applies.
    private var captionsChosen = false
    private(set) var cueText: String?
    /// Your subtitle look from Appearance; the standard look until the server answers.
    private(set) var captionLook = CaptionLook.standard
    /// Says that subtitles are still loading, or that they failed.
    private(set) var subtitleNotice: String?
    /// How the server is delivering this item, for the statistics panel.
    private(set) var plan: PlaybackPlan?
    var showsStats = false
    /// Where the intro and the credits are, once the server has answered.
    private(set) var markers: Markers?
    /// The episode that plays next; nil after the last one or before the server answers.
    private(set) var following: Tile?
    /// Preview frames for the scrub bar; nil until the title has them.
    private(set) var scrubFrames: ScrubFrames?
    /// Your filter choice for this playback; nil follows the account setting.
    private var filterChoice: Bool?
    /// The watch-together room this playback follows; nil when you watch alone.
    private(set) var party: PartyFollower?

    /// Whether the language filter is on, for titles it covers; nil hides the switch.
    /// Once you turn it off here, the switch stays so you can turn it back on.
    var languageFilter: Bool? {
        guard let mark = plan?.languageFilter else { return nil }
        return mark == .filtered || filterChoice != nil ? mark == .filtered : nil
    }

    /// Where "Skip intro" jumps to, in seconds; nil outside the intro.
    var skipIntroTarget: Double? { IntroSkip.target(intro: markers?.intro, position: position) }

    /// The next episode to offer once the position is inside the credits.
    var nextEpisodeOffer: Tile? {
        NextEpisodeCue.shows(credits: markers?.credits, position: position) ? following : nil
    }

    var isAudioOnly: Bool { tile.kind == .track || tile.kind == .part }

    @ObservationIgnored let session: SessionManager
    /// The Now Playing heartbeat.
    @ObservationIgnored var presence: Task<Void, Never>?
    @ObservationIgnored private let power: PowerMonitor
    @ObservationIgnored private var reporter = ProgressReporter()
    @ObservationIgnored private var tuning: PlaybackTuning
    @ObservationIgnored private var timeline = CueTimeline.empty
    @ObservationIgnored private var seekGate = SeekGate()
    @ObservationIgnored private var timeObserver: Any?
    @ObservationIgnored private var cancellables = Set<AnyCancellable>()

    init(tile: Tile, session: SessionManager) {
        self.tile = tile
        self.session = session
        let monitor = PowerMonitor()
        power = monitor
        let audio = tile.kind == .track || tile.kind == .part
        tuning = PowerPolicy.tuning(for: monitor.conditions, screenShortSide: Self.shortSide, audioOnly: audio)
        reporter.interval = tuning.progressInterval
    }

    // MARK: life cycle

    func start() async {
        let audioSession = AVAudioSession.sharedInstance()
        try? audioSession.setCategory(.playback, mode: isAudioOnly ? .default : .moviePlayback)
        try? audioSession.setActive(true)
        power.onChange = { [weak self] _ in self?.retune() }
        setUpRemoteCommands()
        Task { await loadCaptionLook() }
        if let room = tile.partyID, let service = session.service {
            party = PartyFollower(id: room, host: tile.isHost, service: service, model: self)
        }
        await load(audioIndex: nil, resumeAt: tile.fromStart ? 0 : nil)
    }

    /// Switching the filter asks the server for a new plan and keeps the position.
    func selectLanguageFilter(_ on: Bool) {
        filterChoice = on
        let at = position
        Task { await load(audioIndex: audioIndex, resumeAt: at) }
    }

    private func loadCaptionLook() async {
        guard let service = session.service, let look = try? await service.userAppearance() else { return }
        captionLook = CaptionLook(look.captions)
    }

    func close() {
        party?.stop()
        party = nil
        report(force: true)
        endPresence()
        player.pause()
        player.replaceCurrentItem(with: nil)
        if let timeObserver { player.removeTimeObserver(timeObserver) }
        timeObserver = nil
        cancellables.removeAll()
        power.onChange = nil
        tearDownRemoteCommands()
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
    }

    // MARK: controls

    func play() {
        player.play()
        party?.say(.play, seconds: player.currentTime().seconds)
    }

    func pause() {
        player.pause()
        report(force: true)
        party?.say(.pause, seconds: player.currentTime().seconds)
    }

    func togglePlay() { isPlaying ? pause() : play() }

    func skip(by seconds: Double) { seek(to: position + seconds) }

    func seek(to seconds: Double) {
        let target = moveTo(seconds)
        party?.say(.seek, seconds: target)
    }

    /// The room moved: seek without telling it back.
    func follow(seekTo seconds: Double) { moveTo(seconds) }

    @discardableResult
    private func moveTo(_ seconds: Double) -> Double {
        let target = min(max(seconds, 0), duration > 0 ? duration : seconds)
        position = target
        cueText = timeline.text(at: target)
        // A little slack lets the decoder land on the nearest keyframe, which
        // costs far less than a frame-exact seek.
        let slack = CMTime(seconds: 1, preferredTimescale: 600)
        let ticket = seekGate.begin()
        Task {
            await player.seek(to: CMTime(seconds: target, preferredTimescale: 600), toleranceBefore: slack, toleranceAfter: slack)
            seekGate.finish(ticket)
            report(force: true)
            publishNowPlaying()
        }
        return target
    }

    /// Switching audio asks the server for a new plan and keeps the position.
    func selectAudio(_ index: Int) {
        guard index != audioIndex else { return }
        let at = position
        Task { await load(audioIndex: index, resumeAt: at) }
    }

    /// Your choice in the menu. The server remembers it for the next title.
    func selectSubtitle(_ index: Int?) {
        captionsChosen = true
        Task { await session.setCaptionsOn(index != nil) }
        showSubtitle(index)
    }

    private func showSubtitle(_ index: Int?) {
        subtitleIndex = index
        timeline = .empty
        cueText = nil
        subtitleNotice = nil
        installTimeObserver()
        guard let index, let loader = session.subtitleLoader(itemID: tile.id) else { return }
        Task { await loadSubtitle(index, with: loader) }
    }

    private func loadSubtitle(_ index: Int, with loader: SubtitleLoader) async {
        subtitleNotice = "Loading subtitles…"
        do {
            let loaded = try await loader.load(streamIndex: index)
            guard subtitleIndex == index else { return }
            timeline = loaded
            cueText = loaded.text(at: position)
            subtitleNotice = nil
        } catch {
            guard subtitleIndex == index else { return }
            subtitleNotice = "The subtitles could not be loaded."
            try? await Task.sleep(for: .seconds(5))
            if subtitleIndex == index { subtitleNotice = nil }
        }
    }

    // MARK: loading

    private func load(audioIndex: Int?, resumeAt: Double?) async {
        phase = .loading
        do {
            let source = try await session.playbackSource(
                itemID: tile.id, audioIndex: audioIndex, languageFilter: filterChoice,
                maxHeight: tuning.maxVideoHeight)
            await open(source, resumeAt: resumeAt)
        } catch is CancellationError {
            // The player closed while loading.
        } catch let error as SkeinError {
            phase = .failed(error.message)
        } catch {
            phase = .failed(error.localizedDescription)
        }
    }

    private func open(_ source: PlaybackSource, resumeAt: Double?) async {
        let asset = AVURLAsset(url: source.url, options: ["AVURLAssetHTTPHeaderFieldsKey": source.headers])
        let item = AVPlayerItem(asset: asset)
        apply(tuning, to: item)
        observe(item)
        seekGate.reset()
        player.replaceCurrentItem(with: item)
        audioTracks = TrackOption.audio(from: source.plan)
        subtitleTracks = TrackOption.subtitles(from: source.plan)
        audioIndex = source.plan.audioIndex
        duration = Double(source.plan.durationMs ?? 0) / 1000
        plan = source.plan
        if !captionsChosen, let first = source.plan.subtitleIndex { showSubtitle(first) }
        let start = resumeAt ?? source.resumeSeconds
        if start > 1 {
            await player.seek(to: CMTime(seconds: start, preferredTimescale: 600))
            position = start
        }
        reporter.reset()
        player.play()
        phase = .ready
        party?.opened(at: player.currentTime().seconds)
        loadMarkers()
        installTimeObserver()
        publishNowPlaying()
        startPresence()
    }

    /// Markers are optional: without them there is no Skip intro button.
    private func loadMarkers() {
        guard markers == nil, !isAudioOnly, let service = session.service else { return }
        let id = tile.id
        Task { markers = try? await service.markers(id: id) }
        if tile.kind == .episode {
            Task {
                guard let next = try? await service.followingEpisode(id: id) else { return }
                following = Tile(item: next)
            }
        }
        Task { scrubFrames = await ScrubFrames.open(id: id, service: service) }
    }

    private func observe(_ item: AVPlayerItem) {
        cancellables.removeAll()
        item.publisher(for: \.status).receive(on: DispatchQueue.main).sink { [weak self] status in
            if status == .failed {
                self?.phase = .failed(item.error?.localizedDescription ?? "This could not be played.")
            }
        }.store(in: &cancellables)
        item.publisher(for: \.duration).receive(on: DispatchQueue.main).sink { [weak self] time in
            if let self, self.duration == 0, time.isNumeric { self.duration = time.seconds }
        }.store(in: &cancellables)
        player.publisher(for: \.timeControlStatus).receive(on: DispatchQueue.main).sink { [weak self] status in
            self?.isPlaying = status != .paused
            self?.publishNowPlaying()
            Task { await self?.sendPresence() }
        }.store(in: &cancellables)
        NotificationCenter.default.publisher(for: .AVPlayerItemDidPlayToEndTime, object: item)
            .receive(on: DispatchQueue.main).sink { [weak self] _ in
                self?.report(force: true)
            }.store(in: &cancellables)
    }

    // MARK: ticking

    /// One observer: once a second normally, twice a second while subtitles
    /// are on. Nothing runs while paused, because AVPlayer stops the callback.
    private func installTimeObserver() {
        if let timeObserver { player.removeTimeObserver(timeObserver) }
        let interval = CMTime(seconds: subtitleIndex == nil ? 1 : 0.5, preferredTimescale: 600)
        timeObserver = player.addPeriodicTimeObserver(forInterval: interval, queue: .main) { [weak self] time in
            MainActor.assumeIsolated { self?.tick(time.seconds) }
        }
    }

    private func tick(_ seconds: Double) {
        guard seconds.isFinite, !seekGate.isSeeking() else { return }
        position = seconds
        let text = timeline.text(at: seconds)
        if text != cueText { cueText = text }
        report(force: false)
    }

    private func report(force: Bool) {
        let ms = Int64(position * 1000)
        guard let service = session.service,
              reporter.shouldReport(positionMs: ms, now: Date.timeIntervalSinceReferenceDate, force: force) else { return }
        let id = tile.id
        Task { try? await service.reportProgress(id: id, positionMs: ms) }
    }

    // MARK: power

    private func retune() {
        let updated = PowerPolicy.tuning(for: power.conditions, screenShortSide: Self.shortSide, audioOnly: isAudioOnly)
        guard updated != tuning else { return }
        tuning = updated
        reporter.interval = updated.progressInterval
        if let item = player.currentItem { apply(updated, to: item) }
    }

    private func apply(_ tuning: PlaybackTuning, to item: AVPlayerItem) {
        item.preferredForwardBufferDuration = tuning.forwardBufferSeconds
        item.preferredPeakBitRate = tuning.peakBitRate
        if let height = tuning.maxVideoHeight {
            item.preferredMaximumResolution = CGSize(width: CGFloat(height) * 16 / 9, height: CGFloat(height))
        } else {
            item.preferredMaximumResolution = .zero
        }
    }

    private static var shortSide: Int {
        let bounds = UIScreen.main.nativeBounds
        return Int(min(bounds.width, bounds.height))
    }
}
