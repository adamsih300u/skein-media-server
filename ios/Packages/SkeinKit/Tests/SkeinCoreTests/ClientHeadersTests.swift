import HTTPTypes
import OpenAPIRuntime
import XCTest
@testable import SkeinCore

final class ClientHeadersTests: XCTestCase {
    func testEveryCallNamesTheClientAndItsApiLevel() async throws {
        let transport = Recording()
        let client = SkeinClientFactory.makeClient(
            server: try ServerAddress(userInput: "https://h.example.com"), token: { nil }, transport: transport)
        _ = try? await SkeinService(client: client).systemInfo()
        let sent = try XCTUnwrap(transport.last)
        XCTAssertEqual(sent.headerFields[HTTPField.Name("X-Skein-Client")!], ClientInfo.header)
        XCTAssertEqual(sent.headerFields[HTTPField.Name("X-Skein-Api-Level")!], String(skeinAPILevel))
    }

    func testClientHeaderReadsIosSlashVersion() {
        XCTAssertTrue(ClientInfo.header.hasPrefix("ios/"))
    }
}

private final class Recording: ClientTransport, @unchecked Sendable {
    private(set) var last: HTTPRequest?

    func send(
        _ request: HTTPRequest, body: HTTPBody?, baseURL: URL, operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        last = request
        return (HTTPResponse(status: .internalServerError), nil)
    }
}
