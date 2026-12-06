import XCTest
@testable import SkeinCore

final class SupportTests: XCTestCase {
    func testCSSColors() {
        XCTAssertEqual(RGBA(css: "#fff"), RGBA(red: 1, green: 1, blue: 1))
        XCTAssertEqual(RGBA(css: "#000000")?.alpha, 1)
        XCTAssertEqual(RGBA(css: "#ff000080")?.alpha ?? 0, 128.0 / 255, accuracy: 0.001)
        XCTAssertEqual(RGBA(css: "rgb(255, 0, 0)"), RGBA(red: 1, green: 0, blue: 0))
        XCTAssertEqual(RGBA(css: "rgba(0,0,255,0.5)"), RGBA(red: 0, green: 0, blue: 1, alpha: 0.5))
        XCTAssertNil(RGBA(css: "hotpink"))
        XCTAssertNil(RGBA(css: "#12"))
    }

    func testImageURLCarriesTagAndWidth() throws {
        let server = try ServerAddress(userInput: "https://h.example.com")
        let url = ImageURL.make(server: server, itemID: "abc", tag: "t1", maxWidth: 300)
        XCTAssertEqual(url?.absoluteString, "https://h.example.com/api/v1/items/abc/images/primary?maxWidth=300&tag=t1")
    }

    func testAccountStoreKeepsManyAndSwitches() throws {
        let defaults = UserDefaults(suiteName: "skein-test-\(UUID().uuidString)")!
        let store = AccountStore(defaults: defaults)
        let server = try ServerAddress(userInput: "https://h.example.com")
        let a = Account(server: server, serverName: "S", userID: "1", userName: "ann", isAdmin: false)
        let b = Account(server: server, serverName: "S", userID: "2", userName: "bo", isAdmin: true)
        store.activate(a)
        store.activate(b)
        XCTAssertEqual(store.accounts.count, 2)
        XCTAssertEqual(store.active, b)
        store.setActive(a)
        XCTAssertEqual(store.active, a)
        store.remove(a)
        XCTAssertNil(store.active)
        XCTAssertEqual(store.accounts, [b])
    }

    func testTokenStoreRoundTrip() throws {
        let tokens = InMemoryTokenStore()
        try tokens.setToken("secret", for: "x")
        XCTAssertEqual(tokens.token(for: "x"), "secret")
        tokens.removeToken(for: "x")
        XCTAssertNil(tokens.token(for: "x"))
    }

    func testCapabilitiesCapTenBitH264() {
        let caps = DeviceCapabilities(hevc: true, av1: false).request()
        XCTAssertTrue(caps.profiles.first { $0.container == "mp4" }?.video.contains("hevc") == true)
        XCTAssertFalse(caps.profiles.first { $0.container == "mp4" }?.video.contains("av1") == true)
        XCTAssertEqual(caps.limits?.first { $0.codec == "h264" }?.maxBitDepth, 8)
        XCTAssertNil(caps.profiles.first { $0.container == "matroska" })
    }
}
