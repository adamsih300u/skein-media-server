import Observation
import SkeinAPI
import SkeinCore
import SwiftUI

/// The server's palette as SwiftUI colours. The web client reads the same
/// palette, so a theme chosen on the server looks the same here.
struct AppColors: Equatable {
    var bg: Color
    var panel: Color
    var text: Color
    var muted: Color
    var accent: Color
    var accentText: Color

    static let fallback = AppColors(
        bg: Color(red: 0.063, green: 0.067, blue: 0.078),
        panel: Color(red: 0.11, green: 0.12, blue: 0.14),
        text: .white,
        muted: Color(white: 0.62),
        accent: Color(red: 0.416, green: 0.659, blue: 1),
        accentText: Color(red: 0.063, green: 0.067, blue: 0.078)
    )

    init(bg: Color, panel: Color, text: Color, muted: Color, accent: Color, accentText: Color) {
        self.bg = bg
        self.panel = panel
        self.text = text
        self.muted = muted
        self.accent = accent
        self.accentText = accentText
    }

    init(palette: Palette) {
        let base = AppColors.fallback
        func pick(_ css: String, _ fallback: Color) -> Color {
            RGBA(css: css).map(Color.init(rgba:)) ?? fallback
        }
        self.init(
            bg: pick(palette.bg, base.bg), panel: pick(palette.panel, base.panel),
            text: pick(palette.text, base.text), muted: pick(palette.muted, base.muted),
            accent: pick(palette.accent, base.accent), accentText: pick(palette.accentText, base.accentText))
    }
}

extension Color {
    init(rgba: RGBA) {
        self.init(.sRGB, red: rgba.red, green: rgba.green, blue: rgba.blue, opacity: rgba.alpha)
    }
}

@MainActor
@Observable
final class ThemeStore {
    private(set) var colors = AppColors.fallback
    /// Every theme the server offers, for the settings picker.
    private(set) var themes: [Theme] = []
    /// The person's look: theme, chooser style and Home layout (ADR 0034).
    private(set) var look: UserAppearance?

    var chooser: LibraryChooser { look?.libraryChooser ?? .tiles }

    /// Applies the person's theme, or the server's when they chose none.
    /// Failing quietly is right: the fallback palette is already on screen.
    func load(using service: SkeinService?) async {
        guard let service, let appearance = try? await service.appearance() else { return }
        themes = appearance.themes
        look = try? await service.userAppearance()
        wear(look?.effectiveTheme ?? appearance.settings.theme)
    }

    /// Saves the look and wears the answer.
    func save(_ draft: UserAppearance, using service: SkeinService?) async throws {
        guard let service else { return }
        look = try await service.setUserAppearance(draft)
        if let id = look?.effectiveTheme { wear(id) }
    }

    private func wear(_ id: String) {
        let chosen = themes.first { $0.id == id } ?? themes.first
        if let chosen { colors = AppColors(palette: chosen.palette) }
    }
}
