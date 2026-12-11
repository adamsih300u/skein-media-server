import Foundation
import SkeinAPI

/// How a subtitle cue looks (ADR 0037). It turns the server's four values into
/// plain numbers. The web app's copy of the rule is captions.ts; their tests use
/// the same cases.
public struct CaptionLook: Equatable, Sendable {
    public enum Backing: Equatable, Sendable { case none, outline, box }

    /// Share of the default cue size.
    public let scale: Double
    /// Distance from the bottom of the picture, as a share of its height.
    public let bottomShare: Double
    public let backing: Backing
    public let isYellow: Bool
    /// Opacity of the dark panel when `backing` is `.box`.
    public static let boxOpacity = 0.78

    public init(scale: Double, bottomShare: Double, backing: Backing, isYellow: Bool) {
        self.scale = scale
        self.bottomShare = bottomShare
        self.backing = backing
        self.isYellow = isYellow
    }

    public init(_ style: CaptionStyle) {
        self.init(
            scale: Self.scale(style.size),
            bottomShare: Double(min(max(style.position, 0), 40)) / 100,
            backing: Self.backing(style.background),
            isYellow: style.color == .yellow)
    }

    /// What a new account gets: the same defaults as the web app.
    public static let standard = CaptionLook(scale: 1, bottomShare: 0.14, backing: .outline, isYellow: false)

    private static func scale(_ size: CaptionStyle.sizePayload) -> Double {
        switch size {
        case .small: return 0.8
        case .medium: return 1
        case .large: return 1.3
        case .xlarge: return 1.7
        }
    }

    private static func backing(_ background: CaptionStyle.backgroundPayload) -> Backing {
        switch background {
        case .none: return .none
        case .shadow: return .outline
        case .box: return .box
        }
    }
}
