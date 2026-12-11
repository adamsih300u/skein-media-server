import SkeinCore
import SwiftUI

/// This app's version, the server's version and the API level (ADR 0062).
/// The web page names the same section About.
struct AboutSection: View {
    @Environment(SessionManager.self) private var session
    @State private var server: SystemInfo?
    @State private var failed = false

    var body: some View {
        Section("About") {
            LabeledContent("iOS app", value: ClientInfo.version)
            if let server {
                LabeledContent("Server", value: "\(server.product) \(server.version)")
                LabeledContent("API level", value: "\(skeinAPILevel) (server \(server.apiLevel), oldest client \(server.minClientApiLevel))")
            } else if failed {
                Text("The server did not answer.").foregroundStyle(.secondary)
            } else {
                ProgressView()
            }
        }
        .task { await load() }
    }

    private func load() async {
        guard let service = session.service else { return }
        do {
            server = try await service.systemInfo()
        } catch is CancellationError {
            // The sheet closed; the next open loads again.
        } catch {
            failed = true
        }
    }
}
