import SkeinCore
import SwiftUI

/// Lets any screen start playback without knowing how the player is presented.
struct PlayAction {
    let run: (Tile) -> Void
    func callAsFunction(_ tile: Tile) { run(tile) }
}

private struct PlayActionKey: EnvironmentKey {
    static let defaultValue = PlayAction { _ in }
}

extension EnvironmentValues {
    var playAction: PlayAction {
        get { self[PlayActionKey.self] }
        set { self[PlayActionKey.self] = newValue }
    }
}
