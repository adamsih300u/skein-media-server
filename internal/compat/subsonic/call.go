package subsonic

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
)

// maxFormBytes bounds a POSTed form (playlist edits carry many song ids).
const maxFormBytes = 1 << 20

// call is one authenticated request. Everything it reads from the catalog
// goes through r.Context(), which carries the caller's database scope.
type call struct {
	*api
	w   http.ResponseWriter
	r   *http.Request
	p   auth.Principal
	out format
	v   url.Values
}

type handler func(c *call)

func (c *call) str(name string) string { return c.v.Get(name) }

func (c *call) int(name string, def int) int {
	if n, err := strconv.Atoi(c.v.Get(name)); err == nil {
		return n
	}
	return def
}

func (c *call) bool(name string, def bool) bool {
	switch strings.ToLower(c.v.Get(name)) {
	case "true", "1":
		return true
	case "false", "0":
		return false
	}
	return def
}

// id reads a required id parameter. It answers the error itself when the
// parameter is missing or is not an id Skein could have issued.
func (c *call) id(name string) (uuid.UUID, bool) {
	raw := c.v.Get(name)
	if raw == "" {
		c.out.fail(c.w, codeMissing, "Required parameter is missing: "+name)
		return uuid.Nil, false
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		c.out.fail(c.w, codeNotFound, "Not found")
		return uuid.Nil, false
	}
	return id, true
}

// ids reads every valid id of a repeatable parameter.
func (c *call) ids(name string) []uuid.UUID {
	var out []uuid.UUID
	for _, s := range c.v[name] {
		if id, err := uuid.Parse(s); err == nil {
			out = append(out, id)
		}
	}
	return out
}

func (c *call) ok(resp Response)          { c.out.write(c.w, resp) }
func (c *call) fail(code int, msg string) { c.out.fail(c.w, code, msg) }
func (c *call) notFound()                 { c.out.fail(c.w, codeNotFound, "Not found") }
func (c *call) wrap(f func(*Response))    { resp := envelope("ok"); f(&resp); c.ok(resp) }

// check turns a catalog error into the Subsonic answer and reports whether
// there was one. Not-found covers hidden items, so ids don't leak.
func (c *call) check(err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, catalog.ErrNotFound):
		c.notFound()
	case errors.Is(err, catalog.ErrInvalid):
		c.fail(codeMissing, err.Error())
	case errors.Is(err, catalog.ErrReadOnly):
		c.fail(codeNotAllowed, "You may not change this")
	default:
		slog.Error("subsonic", "path", c.r.URL.Path, "err", err)
		c.fail(codeGeneric, "Internal error")
	}
	return true
}

func (c *call) admin() bool {
	if !c.p.IsAdmin {
		c.fail(codeNotAllowed, "Admin only")
		return false
	}
	return true
}
