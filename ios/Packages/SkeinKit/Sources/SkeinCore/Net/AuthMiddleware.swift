import Foundation
import HTTPTypes
import OpenAPIRuntime

/// Adds `Authorization: Bearer <token>` to every call and reports a 401 so the
/// session can end cleanly. Sign-in and server-info calls carry no token
/// because none exists yet; the server ignores a missing header on those.
struct AuthMiddleware: ClientMiddleware {
    /// Looked up on every request so a switched or renewed token is picked up.
    let token: @Sendable () -> String?
    let onUnauthorized: @Sendable () -> Void

    func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var request = request
        // ADR 0062: the server refuses an API level it no longer supports.
        request.headerFields[HTTPField.Name("X-Skein-Client")!] = ClientInfo.header
        request.headerFields[HTTPField.Name("X-Skein-Api-Level")!] = String(skeinAPILevel)
        let sentToken = token()
        if let sentToken { request.headerFields[.authorization] = "Bearer \(sentToken)" }
        let (response, responseBody) = try await next(request, body, baseURL)
        // A 401 to the sign-in call is a wrong password, not an ended session.
        if response.status.code == 401, sentToken != nil, operationID != "login" {
            onUnauthorized()
        }
        return (response, responseBody)
    }
}
