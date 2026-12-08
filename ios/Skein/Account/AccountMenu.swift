import SkeinCore
import SwiftUI

/// The round account button: user settings, switch user, sign out.
struct AccountMenu: View {
    let account: Account
    @Environment(SessionManager.self) private var session
    @State private var showsNowPlaying = false
    @State private var showsUserSettings = false

    var body: some View {
        Menu {
            Text("\(account.userName) on \(account.serverName)")
            if account.isAdmin {
                Button("Now Playing", systemImage: "waveform") { showsNowPlaying = true }
            }
            Button("User settings", systemImage: "gearshape") { showsUserSettings = true }
            ForEach(session.accounts.filter { $0.id != account.id }) { other in
                Button("Switch to \(other.userName)") { session.switchTo(other) }
            }
            Button("Add user", systemImage: "person.badge.plus") { session.addUser() }
            Button("Use another server", systemImage: "server.rack") { session.useAnotherServer() }
            Button("Sign out", systemImage: "rectangle.portrait.and.arrow.right", role: .destructive) {
                Task { await session.signOut() }
            }
        } label: {
            Image(systemName: "person.crop.circle").font(.title2)
        }
        .accessibilityLabel("Account")
        .sheet(isPresented: $showsNowPlaying) { NowPlayingView(account: account) }
        .sheet(isPresented: $showsUserSettings) { UserSettingsView(account: account) }
    }
}
