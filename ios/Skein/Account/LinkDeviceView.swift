import SkeinCore
import SwiftUI

/// Type the code a TV is showing, check which device it is, and sign it in.
struct LinkDeviceView: View {
    let account: Account
    @Environment(SessionManager.self) private var session
    @Environment(\.dismiss) private var dismiss
    @State private var code = ""
    @State private var request: CodeRequest?
    @State private var done = false
    @State private var busy = false
    @State private var message: String?

    private var digits: String { code.filter(\.isNumber) }

    var body: some View {
        NavigationStack {
            Form {
                if let request {
                    Section("Sign in as \(account.userName)?") {
                        LabeledContent("Device", value: request.deviceName.isEmpty ? "Unnamed device" : request.deviceName)
                        LabeledContent("App", value: request.client.isEmpty ? "Unknown app" : request.client)
                        LabeledContent("Address", value: request.address)
                        Button("Sign it in") { approve() }.disabled(busy)
                        Button("Cancel", role: .cancel) { self.request = nil }
                    }
                } else {
                    Section("Code shown on the TV") {
                        TextField("123456", text: $code).keyboardType(.numberPad).textContentType(.oneTimeCode)
                        Button("Continue") { find() }.disabled(busy || digits.count != 6)
                    }
                }
                if done { Text("Done. The device will sign in within a few seconds.") }
                if let message { Text(message).foregroundStyle(.red) }
            }
            .navigationTitle("Sign in a TV")
            .toolbar { Button("Done") { dismiss() } }
        }
    }

    private func find() {
        done = false
        run { service in request = try await service.codeRequest(digits) }
    }

    private func approve() {
        run { service in
            try await service.approveCode(digits)
            request = nil
            code = ""
            done = true
        }
    }

    private func run(_ work: @escaping @MainActor (SkeinService) async throws -> Void) {
        guard let service = session.service else { return }
        busy = true
        message = nil
        Task { @MainActor in
            defer { busy = false }
            do {
                try await work(service)
            } catch is CancellationError {
                // The sheet closed.
            } catch {
                request = nil
                message = (error as? SkeinError)?.message ?? error.localizedDescription
            }
        }
    }
}
