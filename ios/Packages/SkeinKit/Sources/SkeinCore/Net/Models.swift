import SkeinAPI

// Short names for the generated schema types, so app code reads
// `Item` instead of `Components.Schemas.Item`. Never redefine a shape here:
// the server contract in api/openapi/skein.yaml is the only definition.
public typealias SystemInfo = Components.Schemas.SystemInfo
public typealias User = Components.Schemas.User
public typealias Session = Components.Schemas.Session
public typealias Library = Components.Schemas.Library
public typealias Item = Components.Schemas.Item
public typealias ItemPage = Components.Schemas.ItemPage
public typealias ItemFilters = Components.Schemas.ItemFilters
/// Named apart from Swift's own `Collection`.
public typealias TitleCollection = Components.Schemas.Collection
public typealias LetterEntry = Components.Schemas.LetterEntry
public typealias ItemDetail = Components.Schemas.ItemDetail
public typealias ItemVersion = Components.Schemas.ItemVersion
public typealias Markers = Components.Schemas.Markers
public typealias MarkerSpan = Components.Schemas.MarkerSpan
public typealias Trickplay = Components.Schemas.Trickplay
public typealias ItemKind = Components.Schemas.ItemKind
public typealias PlaybackPlan = Components.Schemas.PlaybackPlan
public typealias MediaStream = Components.Schemas.MediaStream
public typealias Appearance = Components.Schemas.Appearance
public typealias UserAppearance = Components.Schemas.UserAppearance
public typealias CaptionStyle = Components.Schemas.CaptionStyle
public typealias LibraryLayout = Components.Schemas.LibraryLayout
public typealias LibraryChooser = Components.Schemas.LibraryChooser
public typealias Theme = Components.Schemas.Theme
public typealias Palette = Components.Schemas.Palette
public typealias UserData = Components.Schemas.UserData
public typealias ItemMetadata = Components.Schemas.ItemMetadata
public typealias Person = Components.Schemas.Person
public typealias PersonDetail = Components.Schemas.PersonDetail
public typealias PersonBioSource = Components.Schemas.PersonBioSource
public typealias Extra = Components.Schemas.Extra
