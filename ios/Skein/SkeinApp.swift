import SkeinCore
import SwiftUI

@main
struct SkeinApp: App {
    @State private var session = SessionManager(
        tokens: KeychainTokenStore(), deviceName: UIDevice.current.name)
    @State private var colors = ThemeStore()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(session)
                .environment(colors)
        }
    }
}
