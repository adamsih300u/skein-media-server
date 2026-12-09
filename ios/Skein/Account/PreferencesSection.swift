import SkeinCore
import SwiftUI

/// The Home look-back (ADR 0048) and the preferred audio language (ADR 0047).
/// The server keeps both per person and offers the choices, so every app
/// shows the same list. Each pick saves at once.
struct PreferencesSection: View {
    @Environment(SessionManager.self) private var session
    @State private var prefs: Preferences?
    @State private var message: String?

    var body: some View {
        Group {
            Section("Home") {
                if let prefs {
                    Picker("Continue watching shows from the last", selection: daysBinding) {
                        ForEach(prefs.continueDaysChoices ?? [], id: \.days) { Text($0.name).tag($0.days) }
                    }
                } else {
                    ProgressView()
                }
            }
            Section("Playback") {
                if let prefs {
                    Picker("Audio language", selection: languageBinding) {
                        Text("File default").tag("")
                        ForEach(prefs.audioLanguageChoices ?? [], id: \.code) { Text($0.name).tag($0.code) }
                    }
                }
                if let message { Text(message).foregroundStyle(.red) }
            }
        }
        .task { await load() }
    }

    private var daysBinding: Binding<Int> {
        Binding(get: { prefs?.continueDays ?? 90 }, set: { value in
            prefs?.continueDays = value
            save()
        })
    }

    private var languageBinding: Binding<String> {
        Binding(get: { prefs?.audioLanguage ?? "" }, set: { value in
            prefs?.audioLanguage = value
            save()
        })
    }

    private func load() async {
        guard let service = session.service else { return }
        do {
            prefs = try await service.preferences()
        } catch is CancellationError {
            // The sheet closed; the next open loads again.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }

    private func save() {
        guard let service = session.service, let prefs else { return }
        message = nil
        Task { @MainActor in
            do {
                self.prefs = try await service.savePreferences(prefs)
            } catch let error as SkeinError {
                message = error.message
            } catch {
                message = error.localizedDescription
            }
        }
    }
}
