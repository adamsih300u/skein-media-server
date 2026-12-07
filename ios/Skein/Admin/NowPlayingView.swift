import SkeinCore
import SwiftUI

/// Everything being played on the server, refreshed while open (admins).
struct NowPlayingView: View {
    let account: Account
    @Environment(SessionManager.self) private var session
    @Environment(\.dismiss) private var dismiss
    @State private var streams: [ActiveStream]?
    @State private var message: String?

    var body: some View {
        NavigationStack {
            List {
                if let message { Text(message).foregroundStyle(.red) }
                if let streams {
                    if streams.isEmpty { Text("Nothing is playing right now.").foregroundStyle(.secondary) }
                    ForEach(Array(streams.enumerated()), id: \.offset) { _, stream in
                        StreamRow(stream: stream, server: account.server)
                    }
                } else if message == nil {
                    ProgressView()
                }
            }
            .navigationTitle("Now Playing")
            .toolbar { Button("Done") { dismiss() } }
            .refreshable { await load() }
            .task {
                while !Task.isCancelled {
                    await load()
                    try? await Task.sleep(for: .seconds(5))
                }
            }
        }
    }

    private func load() async {
        guard let service = session.service else { return }
        do {
            streams = try await service.nowPlaying()
            message = nil
        } catch is CancellationError {
            // The sheet closed.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }
}
