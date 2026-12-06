import SkeinCore
import SwiftUI

/// Switches on sign-in state and nothing else.
struct RootView: View {
    @Environment(SessionManager.self) private var session
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        Group {
            switch session.state {
            case .restoring:
                ProgressView()
            case .needsServer:
                ConnectView()
            case .needsSignIn(_, let serverName):
                SignInView(serverName: serverName)
            case .signedIn(let account):
                MainView(account: account)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(theme.colors.bg.ignoresSafeArea())
        .foregroundStyle(theme.colors.text)
        .tint(theme.colors.accent)
        .preferredColorScheme(.dark)
        .task { await session.restore() }
        .task(id: session.state) {
            if case .signedIn = session.state { await theme.load(using: session.service) }
        }
    }
}
