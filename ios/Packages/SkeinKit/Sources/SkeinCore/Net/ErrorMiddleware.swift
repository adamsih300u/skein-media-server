import Foundation
import HTTPTypes
import OpenAPIRuntime

/// Turns every non-2xx answer into a `SkeinError` in one place, so endpoint
/// helpers only ever handle the success case and views never decode error
/// bodies. The server's error body is `{ "message": "..." }`.
struct ErrorMiddleware: ClientMiddleware {
    func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        let (response, responseBody) = try await next(request, body, baseURL)
        let code = response.status.code
        // Media endpoints answer 206/304 and stream bodies; leave those alone.
        guard code >= 400 else { return (response, responseBody) }

        var data = Data()
        if let responseBody {
            data = try await Data(collecting: responseBody, upTo: 64 * 1024)
        }
        let object: [String: Any]? = (try? JSONSerialization.jsonObject(with: data)) as? [String: Any]
        let message: String = (object?["message"] as? String) ?? ""
        throw Self.error(status: code, operationID: operationID, message: message, object: object,
                         retryAfter: response.headerFields[.retryAfter])
    }

    static func error(
        status: Int, operationID: String, message: String, object: [String: Any]?, retryAfter: String?
    ) -> SkeinError {
        switch status {
        case 401:
            return operationID == "login" || operationID == "completeSetup"
                ? .invalidCredentials(message) : .unauthorized
        case 403:
            if operationID == "planPlayback" {
                let next = (object?["nextAt"] as? String).flatMap { ISO8601DateFormatter().date(from: $0) }
                return .budgetExhausted(nextAt: next)
            }
            return .forbidden(message)
        case 404: return .notFound
        case 429: return .rateLimited(retryAfter: retryAfter.flatMap { Int($0) })
        default: return .server(message.isEmpty ? "The server returned an error (\(status))." : message)
        }
    }
}
