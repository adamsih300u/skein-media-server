import SkeinAPI
import SkeinCore
import SwiftUI

/// The A to Z rail on the right edge of a library list. Tap a letter or drag
/// along the rail; the list jumps to the first title with that letter.
struct LetterRailView: View {
    let letters: [LetterEntry]
    let onJump: (LetterEntry) -> Void
    @State private var current: String?

    var body: some View {
        GeometryReader { geo in
            VStack(spacing: 0) {
                ForEach(letters, id: \.letter) { entry in
                    Text(entry.letter)
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(entry.letter == current ? Color.primary : Color.accentColor)
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                }
            }
            .contentShape(Rectangle())
            .gesture(
                DragGesture(minimumDistance: 0)
                    .onChanged { pick(at: $0.location.y, height: geo.size.height) }
                    .onEnded { _ in current = nil }
            )
        }
        .frame(width: 22)
        .frame(maxHeight: CGFloat(letters.count) * 18)
        .padding(.vertical, 8)
        .sensoryFeedback(.selection, trigger: current)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Jump to letter")
        .accessibilityAdjustableAction { direction in step(direction) }
    }

    private func pick(at y: CGFloat, height: CGFloat) {
        guard let entry = LetterJump.entry(at: Double(y), height: Double(height), in: letters),
              entry.letter != current else { return }
        current = entry.letter
        onJump(entry)
    }

    /// VoiceOver swipes up and down move one letter.
    private func step(_ direction: AccessibilityAdjustmentDirection) {
        let at = letters.firstIndex { $0.letter == current } ?? -1
        let next = direction == .increment ? at + 1 : at - 1
        guard letters.indices.contains(next) else { return }
        current = letters[next].letter
        onJump(letters[next])
    }
}
