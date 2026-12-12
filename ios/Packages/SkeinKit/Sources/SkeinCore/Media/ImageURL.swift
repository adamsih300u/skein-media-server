import Foundation

/// Image URLs for the native image endpoint. Each carries the image's tag, so
/// the server marks the response immutable and URLCache keeps it for good; a
/// replaced image gets a new tag and so a new URL. The endpoint is public (item
/// ids are unguessable), so image views need no token.
public enum ImageURL {
    public static func make(
        server: ServerAddress, itemID: String, kind: String = "primary", tag: String, maxWidth: Int
    ) -> URL? {
        var parts = URLComponents(url: server.apiBase.appendingPathComponent("items/\(itemID)/images/\(kind)"),
                                  resolvingAgainstBaseURL: false)
        parts?.queryItems = [
            URLQueryItem(name: "maxWidth", value: String(maxWidth)),
            URLQueryItem(name: "tag", value: tag),
        ]
        return parts?.url
    }

    /// A Continue watching card's picture, 16:9, drawn by the server. Every
    /// client shows it as is.
    public static func card(server: ServerAddress, tag: String, maxWidth: Int) -> URL? {
        var parts = URLComponents(url: server.apiBase.appendingPathComponent("card-images/\(tag)"),
                                  resolvingAgainstBaseURL: false)
        parts?.queryItems = [URLQueryItem(name: "maxWidth", value: String(maxWidth))]
        return parts?.url
    }

    /// A person's photo, 500 px wide (ADR 0068). The tag is `PersonDetail.imageTag`.
    public static func person(server: ServerAddress, id: String, tag: String) -> URL? {
        var parts = URLComponents(url: server.apiBase.appendingPathComponent("people/\(id)/image"),
                                  resolvingAgainstBaseURL: false)
        parts?.queryItems = [URLQueryItem(name: "tag", value: tag)]
        return parts?.url
    }

    /// A library's tile picture, 16:9, drawn by the server (ADR 0033). Every
    /// client shows it as is and draws the library name itself.
    public static func library(server: ServerAddress, tag: String, maxWidth: Int) -> URL? {
        var parts = URLComponents(url: server.apiBase.appendingPathComponent("library-images/\(tag)"),
                                  resolvingAgainstBaseURL: false)
        parts?.queryItems = [URLQueryItem(name: "maxWidth", value: String(maxWidth))]
        return parts?.url
    }
}
