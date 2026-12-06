import Foundation

public enum ThermalLevel: Int, Comparable, Sendable {
    case nominal, fair, serious, critical

    public static func < (lhs: ThermalLevel, rhs: ThermalLevel) -> Bool { lhs.rawValue < rhs.rawValue }
}

/// What the device is going through right now. The app fills this in from
/// ProcessInfo and the network monitor; nothing here touches the system, so the
/// rules below are tested on Linux.
public struct PowerConditions: Equatable, Sendable {
    public var lowPowerMode: Bool
    public var thermal: ThermalLevel
    /// Cellular or a personal hotspot.
    public var expensiveNetwork: Bool
    /// Low Data Mode.
    public var constrainedNetwork: Bool

    public init(lowPowerMode: Bool = false, thermal: ThermalLevel = .nominal,
                expensiveNetwork: Bool = false, constrainedNetwork: Bool = false) {
        self.lowPowerMode = lowPowerMode
        self.thermal = thermal
        self.expensiveNetwork = expensiveNetwork
        self.constrainedNetwork = constrainedNetwork
    }
}

/// How the player should be set up under those conditions.
public struct PlaybackTuning: Equatable, Sendable {
    /// Seconds to buffer ahead; 0 lets the system decide.
    public var forwardBufferSeconds: Double
    /// Bits per second the stream may use; 0 means no cap.
    public var peakBitRate: Double
    /// Tallest picture worth decoding, in pixels; nil means no cap.
    public var maxVideoHeight: Int?
    /// Seconds between progress reports while playing.
    public var progressInterval: TimeInterval
    /// Whether to start loading the next episode or track early.
    public var prefetchNext: Bool
}

/// The one place that decides how hard the player works. Decoding already runs
/// on the device's media engine (VideoToolbox); this keeps the rest of the
/// work, such as network, buffering, picture size and wake-ups, proportional to
/// what the situation allows. Clients on other platforms share these rules.
public enum PowerPolicy {
    public static func tuning(for now: PowerConditions, screenShortSide: Int, audioOnly: Bool) -> PlaybackTuning {
        var tuning = PlaybackTuning(
            forwardBufferSeconds: 0, peakBitRate: 0,
            maxVideoHeight: nil, progressInterval: 15, prefetchNext: true)
        if audioOnly {
            // Music is cheap to decode; the saving is in fewer wake-ups.
            if now.lowPowerMode { tuning.progressInterval = 30 }
            tuning.prefetchNext = !now.lowPowerMode && now.thermal < .serious
            return tuning
        }
        if now.lowPowerMode {
            tuning.forwardBufferSeconds = 15
            tuning.maxVideoHeight = min(screenShortSide, 1080)
            tuning.progressInterval = 30
            tuning.prefetchNext = false
            cap(&tuning, bitRate: 8_000_000)
        }
        if now.expensiveNetwork {
            tuning.forwardBufferSeconds = tighter(tuning.forwardBufferSeconds, 20)
            cap(&tuning, bitRate: 6_000_000)
        }
        if now.constrainedNetwork {
            tuning.forwardBufferSeconds = tighter(tuning.forwardBufferSeconds, 10)
            tuning.prefetchNext = false
            cap(&tuning, bitRate: 2_500_000)
        }
        if now.thermal >= .serious {
            tuning.maxVideoHeight = min(tuning.maxVideoHeight ?? 720, 720)
            tuning.prefetchNext = false
            cap(&tuning, bitRate: 4_000_000)
        }
        return tuning
    }

    private static func cap(_ tuning: inout PlaybackTuning, bitRate: Double) {
        tuning.peakBitRate = tuning.peakBitRate == 0 ? bitRate : min(tuning.peakBitRate, bitRate)
    }

    private static func tighter(_ current: Double, _ new: Double) -> Double {
        current == 0 ? new : min(current, new)
    }
}
