import SkeinAPI
import XCTest
@testable import SkeinCore

final class LetterJumpTests: XCTestCase {
    private let letters: [LetterEntry] = [
        .init(letter: "#", offset: 0), .init(letter: "A", offset: 4), .init(letter: "B", offset: 30),
    ]

    func testOnlyMoviesAndShowsInTitleOrder() {
        XCTAssertTrue(LetterJump.applies(to: .movie, sort: .title))
        XCTAssertTrue(LetterJump.applies(to: .series, sort: .title))
        XCTAssertFalse(LetterJump.applies(to: .album, sort: .title))
        XCTAssertFalse(LetterJump.applies(to: .movie, sort: .added))
    }

    func testFingerPicksTheLetterUnderIt() {
        XCTAssertEqual(LetterJump.entry(at: 0, height: 300, in: letters)?.letter, "#")
        XCTAssertEqual(LetterJump.entry(at: 150, height: 300, in: letters)?.letter, "A")
        XCTAssertEqual(LetterJump.entry(at: 299, height: 300, in: letters)?.letter, "B")
    }

    func testDragPastTheEndsClamps() {
        XCTAssertEqual(LetterJump.entry(at: -40, height: 300, in: letters)?.letter, "#")
        XCTAssertEqual(LetterJump.entry(at: 900, height: 300, in: letters)?.letter, "B")
        XCTAssertNil(LetterJump.entry(at: 10, height: 300, in: []))
    }
}
