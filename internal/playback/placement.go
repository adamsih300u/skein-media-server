package playback

// ThisServer names the api process when it runs a session itself.
const ThisServer = "this server"

// Placement is where a session runs: the node, and the video encoder that
// node uses. The zero value means no session, as in direct play.
type Placement struct {
	Node    string
	Encoder string
}
