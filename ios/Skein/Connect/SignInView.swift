import SkeinCore
import SwiftUI

struct SignInView: View {
    let serverName: String
    @Environment(SessionManager.self) private var session
    @State private var username = ""
    @State private var password = ""
    @State private var busy = false
    @State private var message: String?

    var body: some View {
        VStack(spacing: 16) {
            Text(serverName).font(.title.bold())
            TextField("User name", text: $username)
                .textContentType(.username)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .textFieldStyle(.roundedBorder)
            SecureField("Password", text: $password)
                .textContentType(.password)
                .textFieldStyle(.roundedBorder)
                .onSubmit(signIn)
            if let message { Text(message).foregroundStyle(.red).font(.callout) }
            Button(action: signIn) {
                Group { busy ? AnyView(ProgressView()) : AnyView(Text("Sign in")) }
                    .frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .disabled(busy || username.isEmpty || password.isEmpty)
            Button("Use another server") { session.useAnotherServer() }
                .font(.footnote)
        }
        .padding(32)
        .frame(maxWidth: 420)
    }

    private func signIn() {
        busy = true
        message = nil
        Task {
            defer { busy = false }
            do { try await session.signIn(username: username, password: password) } catch let error as SkeinError {
                message = error.message
            } catch {
                message = error.localizedDescription
            }
        }
    }
}
