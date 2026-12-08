import SkeinCore
import SwiftUI

/// The round account button: switch user, add one, sign out.
struct AccountMenu: View {
    let account: Account
    @Environment(SessionManager.self) private var session
    @State private var showsNowPlaying = false
    @State private var showsLinkDevice = false

    var body: some View {
        Menu {
            Text("\(account.userName) on \(account.serverName)")
            if account.isAdmin {
                Button("Now Playing", systemImage: "waveform") { showsNowPlaying = true }
            }
            Button("Sign in a TV", systemImage: "tv") { showsLinkDevice = true }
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
        .sheet(isPresented: $showsLinkDevice) { LinkDeviceView(account: account) }
    }
}
