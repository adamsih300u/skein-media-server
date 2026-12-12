/// A person to open: a cast name or a credit. The page loads the rest.
public struct PersonRef: Hashable, Sendable {
    public let id: String
    public let name: String

    public init(id: String, name: String) {
        self.id = id
        self.name = name
    }
}
