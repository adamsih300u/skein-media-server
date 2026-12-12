import SwiftUI

/// Who is watching with you, or why the room ended. It fades after 6 seconds.
struct PartyBanner: View {
    let party: PartyFollower?

    var body: some View {
        if let text = party?.banner {
            Text(text)
                .font(.footnote.weight(.semibold))
                .padding(.horizontal, 12)
                .padding(.vertical, 6)
                .background(.black.opacity(0.7), in: Capsule())
                .foregroundStyle(.white)
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
                .padding(.top, 56)
                .transition(.opacity)
                .accessibilityLabel(text)
        }
    }
}
