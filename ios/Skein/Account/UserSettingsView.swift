import SkeinCore
import SwiftUI

/// The signed-in user's own settings. Section names match the web page.
struct UserSettingsView: View {
    let account: Account
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            Form {
                AppearanceSection()
                LinkDeviceSection(account: account)
            }
            .navigationTitle("User settings")
            .toolbar { Button("Done") { dismiss() } }
        }
    }
}
