package hwenc

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Device is a device node an encoder family needs.
type Device struct {
	Path    string
	Present bool
}

// CodecReport lists the encoders for one codec.
type CodecReport struct {
	Codec    string
	Encoders []Result
}

// Report is what the admin Transcode tab shows.
type Report struct {
	Version  string
	Pins     map[string]string // exact source commits of a pinned build; empty otherwise
	Codecs   []CodecReport
	Decoders []Decoder
	Devices  []Device
}

// deviceNodes are the nodes each hardware family needs; a path with a glob
// is present when anything matches.
var deviceNodes = map[Family][]string{
	Rockchip: {"/dev/mpp_service", "/dev/rga", "/dev/dma_heap"},
	VAAPI:    {"/dev/dri/renderD*"},
	QSV:      {"/dev/dri/renderD*"},
	NVENC:    {"/dev/nvidiactl"},
}

// Reporter builds a Report from one ffmpeg and caches it briefly, since the
// probes run real encodes.
type Reporter struct {
	Run      Runner
	PinsFile string        // optional; "key=value" lines
	Vainfo   Vainfo        // optional; lists VA-API decode entries
	TTL      time.Duration // how long a report is reused

	mu   sync.Mutex
	at   time.Time
	last Report
}

// Get returns the cached report, or builds a fresh one.
func (r *Reporter) Get(ctx context.Context) (Report, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.at.IsZero() && time.Since(r.at) < r.TTL {
		return r.last, nil
	}
	rep, err := r.build(ctx)
	if err != nil {
		return Report{}, err
	}
	r.last, r.at = rep, time.Now()
	return rep, nil
}

// Cached returns the last report without probing. ok is false before the first
// report is built, and while one is being built.
func (r *Reporter) Cached() (Report, bool) {
	if !r.mu.TryLock() {
		return Report{}, false
	}
	defer r.mu.Unlock()
	return r.last, !r.at.IsZero()
}

func (r *Reporter) build(ctx context.Context) (Report, error) {
	out, err := r.Run(ctx, "-hide_banner", "-encoders")
	if err != nil {
		return Report{}, err
	}
	ver, _ := r.Run(ctx, "-version")
	rep := Report{Version: version(ver), Pins: readPins(r.PinsFile)}
	fams := map[Family]bool{}
	byCodec := map[string][]Result{}
	for _, e := range Parse(out) {
		byCodec[e.Codec] = append(byCodec[e.Codec], Check(ctx, r.Run, e))
		fams[e.Family] = true
	}
	for _, c := range Tracked {
		rep.Codecs = append(rep.Codecs, CodecReport{Codec: c, Encoders: byCodec[c]})
	}
	rep.Decoders = r.decoders(ctx)
	rep.Devices = devices(fams)
	return rep, nil
}

// DecodesVAAPI reports whether the last report lists VA-API hardware decode for
// codec. It never probes: before the first report it says no.
func (r *Reporter) DecodesVAAPI(codec string) bool {
	rep, ok := r.Cached()
	return ok && rep.DecodesVAAPI(codec)
}

// decoders reads ffmpeg's decoder list and, when a render node is present,
// the VA-API driver's decode entries.
func (r *Reporter) decoders(ctx context.Context) []Decoder {
	list, _ := r.Run(ctx, "-hide_banner", "-decoders")
	var va map[string][]string
	if r.Vainfo != nil && hasDevice(VAAPIDevice) {
		vctx, cancel := context.WithTimeout(ctx, probeTimeout)
		defer cancel()
		if out, err := r.Vainfo(vctx, VAAPIDevice); err == nil {
			va = ParseVainfo(out)
		}
	}
	return Decoders(va, ParseDecoders(list))
}

// Pick names the first hardware encoder for codec whose test encode worked,
// or "" when there is none.
func (r Report) Pick(codec string) string {
	for _, c := range r.Codecs {
		if c.Codec != codec {
			continue
		}
		for _, e := range c.Encoders {
			if e.Hardware() && e.Status == Ready {
				return e.Name
			}
		}
	}
	return ""
}

// version pulls "9.1" out of "ffmpeg version 9.1 Copyright ...".
func version(out string) string {
	f := strings.Fields(strings.SplitN(out, "\n", 2)[0])
	if len(f) >= 3 && f[0] == "ffmpeg" && f[1] == "version" {
		return f[2]
	}
	return ""
}

func readPins(path string) map[string]string {
	pins := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return pins
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "="); ok {
			pins[k] = v
		}
	}
	return pins
}

// devices lists the nodes the compiled-in hardware families need.
func devices(fams map[Family]bool) []Device {
	seen := map[string]bool{}
	var devs []Device
	for _, fam := range []Family{Rockchip, VAAPI, QSV, NVENC} {
		if !fams[fam] {
			continue
		}
		for _, p := range deviceNodes[fam] {
			if seen[p] {
				continue
			}
			seen[p] = true
			m, _ := filepath.Glob(p)
			devs = append(devs, Device{Path: p, Present: len(m) > 0})
		}
	}
	return devs
}

// Ready names every hardware encoder whose test encode worked.
func (r Report) Ready() []string {
	var names []string
	for _, c := range r.Codecs {
		for _, e := range c.Encoders {
			if e.Hardware() && e.Status == Ready {
				names = append(names, e.Name)
			}
		}
	}
	return names
}
