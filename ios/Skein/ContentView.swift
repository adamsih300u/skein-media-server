import SwiftUI

/// Placeholder screen that proves the signing and TestFlight pipeline.
struct ContentView: View {
    var body: some View {
        VStack(spacing: 12) {
            Text("Skein")
                .font(.largeTitle.bold())
            Text("First build")
                .foregroundStyle(.secondary)
        }
        .padding()
    }
}
