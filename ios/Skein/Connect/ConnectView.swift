import SkeinCore
import SwiftUI

struct ConnectView: View {
    @Environment(SessionManager.self) private var session
    @State private var address = ""
    @State private var busy = false
    @State private var message: String?

    var body: some View {
        VStack(spacing: 20) {
            Image(systemName: "play.circle.fill")
                .resizable().scaledToFit().frame(width: 72, height: 72)
                .foregroundStyle(.tint)
            Text("Skein").font(.largeTitle.bold())
            TextField("Server address", text: $address)
                .textContentType(.URL)
                .keyboardType(.URL)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .textFieldStyle(.roundedBorder)
                .onSubmit(connect)
            if let message { Text(message).foregroundStyle(.red).font(.callout) }
            Button(action: connect) {
                Group { busy ? AnyView(ProgressView()) : AnyView(Text("Connect")) }
                    .frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .disabled(busy || address.trimmingCharacters(in: .whitespaces).isEmpty)
        }
        .padding(32)
        .frame(maxWidth: 420)
    }

    private func connect() {
        busy = true
        message = nil
        Task {
            defer { busy = false }
            do { try await session.connect(address: address) } catch let error as SkeinError {
                message = error.message
            } catch {
                message = error.localizedDescription
            }
        }
    }
}
