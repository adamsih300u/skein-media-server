import SkeinAPI

extension Tile {
    /// A "Recommended to you" tile. An invite carries its room, and the title page offers Join room.
    public init(recommendation: Recommendation) {
        let caption = recommendation.partyId == nil
            ? "From \(recommendation.from)" : "\(recommendation.from) invited you"
        self.init(item: recommendation.item, caption: caption)
        partyID = recommendation.partyId
    }
}
