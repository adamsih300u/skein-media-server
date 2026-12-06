import XCTest
@testable import SkeinCore

final class ServerAddressTests: XCTestCase {
    func testBareLocalHostGetsHTTP() throws {
        let a = try ServerAddress(userInput: "192.168.80.14:8096")
        XCTAssertEqual(a.root.absoluteString, "http://192.168.80.14:8096")
        XCTAssertTrue(a.isCleartext)
    }

    func testBarePublicHostGetsHTTPS() throws {
        let a = try ServerAddress(userInput: "Skein.Example.com")
        XCTAssertEqual(a.root.absoluteString, "https://skein.example.com")
        XCTAssertFalse(a.isCleartext)
    }

    func testCleartextToPublicHostIsRefused() {
        XCTAssertThrowsError(try ServerAddress(userInput: "http://skein.example.com")) {
            XCTAssertEqual($0 as? ServerAddressError, .cleartextNotAllowed)
        }
        XCTAssertThrowsError(try ServerAddress(userInput: "http://8.8.8.8:8096"))
    }

    func testWebAndApiSuffixesAreStripped() throws {
        XCTAssertEqual(try ServerAddress(userInput: "https://h.example.com/web/").root.absoluteString, "https://h.example.com")
        XCTAssertEqual(try ServerAddress(userInput: "https://h.example.com/skein/api/v1").root.absoluteString, "https://h.example.com/skein")
    }

    func testCredentialsAndQueryAreDropped() throws {
        let a = try ServerAddress(userInput: "https://me:secret@h.example.com/?x=1#frag")
        XCTAssertEqual(a.root.absoluteString, "https://h.example.com")
    }

    func testRejectsEmptyAndGarbage() {
        XCTAssertThrowsError(try ServerAddress(userInput: "   "))
        XCTAssertThrowsError(try ServerAddress(userInput: "ftp://host"))
    }

    func testLocalHostRules() {
        for host in ["localhost", "nas.local", "10.1.2.3", "172.20.0.1", "192.168.0.9", "devbox"] {
            XCTAssertTrue(ServerAddress.isLocalHost(host), host)
        }
        for host in ["172.32.0.1", "8.8.8.8", "example.com"] {
            XCTAssertFalse(ServerAddress.isLocalHost(host), host)
        }
    }

    func testApiBaseAndResolve() throws {
        let a = try ServerAddress(userInput: "https://h.example.com/skein")
        XCTAssertEqual(a.apiBase.absoluteString, "https://h.example.com/skein/api/v1")
        XCTAssertEqual(a.resolve("/api/v1/items/1/stream")?.absoluteString, "https://h.example.com/skein/api/v1/items/1/stream")
        XCTAssertNil(a.resolve("https://evil.example/x"))
    }
}
