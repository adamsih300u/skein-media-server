import HTTPTypes
import OpenAPIRuntime
import XCTest
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif
@testable import SkeinCore

final class NetTests: XCTestCase {
    func testServerDatesWithAndWithoutFractions() throws {
        let base = try XCTUnwrap(ServerDateTranscoder.date(from: "2026-12-07T01:13:04Z")).timeIntervalSince1970
        for (text, extra) in [
            ("2026-12-07T01:13:04.5Z", 0.5),
            ("2026-12-07T01:13:04.123456Z", 0.123456),
            ("2026-12-07T01:13:04.123456789Z", 0.123456789),
            ("2026-12-06T20:13:04.25-05:00", 0.25),
        ] {
            let date = try ServerDateTranscoder().decode(text)
            XCTAssertEqual(date.timeIntervalSince1970, base + extra, accuracy: 0.0001, text)
        }
        XCTAssertThrowsError(try ServerDateTranscoder().decode("yesterday"))
    }

    /// Goes through the real generated client, as the app does.
    func testItemsWithFractionalDatesDecode() async throws {
        let json = """
        {"total":1,"items":[{"id":"1f566319-4356-43e8-af8d-2d187a8c07ad",
        "libraryId":"1f566319-4356-43e8-af8d-2d187a8c07ad","kind":"movie","name":"Dune",
        "dateAdded":"2026-12-05T17:27:57.819707+00:00"}]}
        """
        let client = SkeinClientFactory.makeClient(
            server: try ServerAddress(userInput: "https://h.example.com"),
            token: { nil }, transport: Canned(json: json))
        let page = try await SkeinService(client: client).latest()
        XCTAssertEqual(page.items.first?.name, "Dune")
    }

    func testCancellationIsNotAFailure() {
        XCTAssertTrue(SkeinError.isCancellation(CancellationError()))
        XCTAssertTrue(SkeinError.isCancellation(URLError(.cancelled)))
        XCTAssertFalse(SkeinError.isCancellation(URLError(.timedOut)))
    }
}

private struct Canned: ClientTransport {
    let json: String

    func send(
        _ request: HTTPRequest, body: HTTPBody?, baseURL: URL, operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        (HTTPResponse(status: .ok, headerFields: [.contentType: "application/json"]), HTTPBody(json))
    }
}
