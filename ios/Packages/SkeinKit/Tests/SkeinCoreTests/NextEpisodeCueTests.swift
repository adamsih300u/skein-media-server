import XCTest
@testable import SkeinCore

final class NextEpisodeCueTests: XCTestCase {
    private let credits = MarkerSpan(startMs: 2_400_000, endMs: 2_520_000)

    func testShowsFromTheCreditsStartOnward() {
        XCTAssertFalse(NextEpisodeCue.shows(credits: credits, position: 2_399.9))
        XCTAssertTrue(NextEpisodeCue.shows(credits: credits, position: 2_400))
        XCTAssertTrue(NextEpisodeCue.shows(credits: credits, position: 2_600))
    }

    func testShowsNothingWithoutCredits() {
        XCTAssertFalse(NextEpisodeCue.shows(credits: nil, position: 3_000))
    }
}
