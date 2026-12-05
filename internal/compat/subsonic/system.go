package subsonic

func (a *api) systemRoutes(t map[string]handler) {
	t["ping"] = okEmpty
	t["getlicense"] = func(c *call) { c.wrap(func(r *Response) { r.License = &License{Valid: true} }) }
	t["getopensubsonicextensions"] = a.extensions
	t["getuser"] = a.user
	t["getscanstatus"] = func(c *call) { c.wrap(func(r *Response) { r.ScanStatus = &ScanStatus{} }) }
	t["startscan"] = func(c *call) { c.wrap(func(r *Response) { r.ScanStatus = &ScanStatus{} }) }
	t["getnowplaying"] = func(c *call) { c.wrap(func(r *Response) { r.NowPlaying = &Empty{} }) }
	t["getartistinfo2"] = func(c *call) { c.wrap(func(r *Response) { r.ArtistInfo2 = &Empty{} }) }
	t["getalbuminfo"] = func(c *call) { c.wrap(func(r *Response) { r.AlbumInfo = &Empty{} }) }
	t["gettopsongs"] = func(c *call) { c.wrap(func(r *Response) { r.TopSongs = &Empty{} }) }
	t["getsimilarsongs2"] = func(c *call) { c.wrap(func(r *Response) { r.SimilarSongs2 = &Empty{} }) }
}

func (a *api) extensions(c *call) {
	c.wrap(func(r *Response) {
		r.Extensions = []Extension{{Name: "apiKeyAuthentication", Versions: []int{1}}, {Name: "songLists", Versions: []int{1}}}
	})
}

// user answers for the caller only; asking about another user is refused, so
// the call can't be used to probe which accounts exist.
func (a *api) user(c *call) {
	if name := c.str("username"); name != "" && name != c.p.UserName {
		c.fail(codeNotAllowed, "You may only ask about your own account")
		return
	}
	u := &User{
		Username: c.p.UserName, ScrobblingEnabled: true, AdminRole: c.p.IsAdmin, SettingsRole: c.p.IsAdmin,
		DownloadRole: true, PlaylistRole: true, CoverArtRole: true, StreamRole: true,
	}
	c.wrap(func(r *Response) { r.User = u })
}
