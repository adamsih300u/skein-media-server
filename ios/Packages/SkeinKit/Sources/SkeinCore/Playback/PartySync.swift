import Foundation

/// How a player follows a watch-together room (ADR 0065). Pure rules, so the
/// iPhone and the other clients agree on when to move.
///
/// Your own pause, play and seek go to the room at once. A room state older
/// than your last command is ignored until the room has moved on or 6 seconds
/// pass, so the room cannot undo what you just did.
public struct PartySync: Sendable {
    public enum Move: Equatable, Sendable {
        case play
        case pause
        case seek(Double)
    }

    /// Seconds of drift the player tolerates before it seeks.
    public static let driftLimit = 1.0
    /// Seconds an own command shields the player from older room states.
    public static let echoWindow = 6.0

    private var pending = false
    private var saidAt = 0.0
    private var lastRev: Int64 = -1

    public init() {}

    /// Notes that you just sent a command to the room.
    public mutating func noteCommand(at now: TimeInterval) {
        pending = true
        saidAt = now
    }

    /// True when the state is new enough to follow.
    public mutating func accept(rev: Int64, now: TimeInterval) -> Bool {
        if pending {
            if rev == lastRev && now - saidAt < Self.echoWindow { return false }
            pending = false
        }
        lastRev = rev
        return true
    }

    /// What the player does to match the room. `age` is the seconds since the
    /// state arrived; a playing room has moved on by that much.
    public static func moves(
        positionMs: Int64, playing: Bool, age: TimeInterval,
        playerPlaying: Bool, playerSeconds: Double
    ) -> [Move] {
        var moves: [Move] = []
        if playing && !playerPlaying {
            moves.append(.play)
        } else if !playing && playerPlaying {
            moves.append(.pause)
        }
        let room = Double(positionMs) / 1000 + (playing ? max(age, 0) : 0)
        if abs(playerSeconds - room) > driftLimit { moves.append(.seek(room)) }
        return moves
    }
}
