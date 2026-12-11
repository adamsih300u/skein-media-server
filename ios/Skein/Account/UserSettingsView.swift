import SkeinCore
import SwiftUI

/// The signed-in user's own settings. Section names match the web page. Sign in a TV belongs to the web Login tab, Appearance to its Appearance tab; Home and Playback match the web tabs of those names; About matches the web tab of that name; the web Account tab has no iPhone screen yet.
struct UserSettingsView: View {
    let account: Account
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            Form {
                LinkDeviceSection(account: account)
                AppearanceSection()
                PreferencesSection()
                AboutSection()
            }
            .navigationTitle("User settings")
            .toolbar { Button("Done") { dismiss() } }
        }
    }
}
