import XCTest
@testable import SkeinCore

final class IntroSkipTests: XCTestCase {
    private let intro = MarkerSpan(startMs: 30_000, endMs: 75_000)

    func testOffersTheSkipOnlyInsideTheIntro() {
        XCTAssertNil(IntroSkip.target(intro: intro, position: 10))
        XCTAssertEqual(IntroSkip.target(intro: intro, position: 30), 75)
        XCTAssertEqual(IntroSkip.target(intro: intro, position: 74.9), 75)
        XCTAssertNil(IntroSkip.target(intro: intro, position: 75))
    }

    func testOffersNothingWithoutAnIntro() {
        XCTAssertNil(IntroSkip.target(intro: nil, position: 40))
    }
}
