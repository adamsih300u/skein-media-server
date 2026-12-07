import Foundation
import XCTest
@testable import SkeinCore

/// Same cases as endsAt.test.ts.
final class EndTimeTests: XCTestCase {
    // 2026-12-07 22:15 UTC
    private let now = Date(timeIntervalSince1970: 1_796_681_700)

    private func at(_ seconds: Double) -> String? {
        EndTime.label(remainingSeconds: seconds, now: now,
                      locale: Locale(identifier: "en_GB"), timeZone: TimeZone(identifier: "UTC")!)
    }

    func testAddsWhatIsLeftToTheClock() {
        XCTAssertEqual(at(6720), "00:07")
        XCTAssertEqual(at(90), "22:16")
    }

    func testSaysNothingWhenNothingIsLeftOrTheLengthIsUnknown() {
        for seconds in [0, -5, Double.nan, Double.infinity] { XCTAssertNil(at(seconds)) }
    }
}
