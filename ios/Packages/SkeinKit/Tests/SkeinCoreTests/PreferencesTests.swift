import Foundation
import SkeinAPI
import XCTest
@testable import SkeinCore

/// The settings screen reads these fields by name; a spec change that renames
/// one fails here, not in the app build.
final class PreferencesTests: XCTestCase {
    func testChoicesAndValuesDecode() throws {
        let json = """
        {"acceptRecommendations":true,"wrapped":true,"audioLanguage":"en",
         "audioLanguageChoices":[{"code":"en","name":"English"}],
         "continueDays":14,
         "continueDaysChoices":[{"days":14,"name":"2 weeks"},{"days":0,"name":"Any time"}]}
        """
        var prefs = try JSONDecoder().decode(Preferences.self, from: Data(json.utf8))
        XCTAssertEqual(prefs.continueDays, 14)
        XCTAssertEqual(prefs.audioLanguage, "en")
        XCTAssertEqual((prefs.continueDaysChoices ?? []).map(\.days), [14, 0])
        XCTAssertEqual((prefs.audioLanguageChoices ?? []).map(\.code), ["en"])
        prefs.continueDays = 90
        prefs.audioLanguage = ""
        XCTAssertEqual(prefs.continueDays, 90)
    }
}
