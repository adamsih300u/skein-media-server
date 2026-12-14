package markers

import (
	"context"
	"errors"
	"math/rand"
	"strings"
	"testing"
	"time"
)

// episode builds a fingerprint of noise with the same tune at tuneAt.
func episode(seed int64, tuneAt int, tune []uint32, n int) []uint32 {
	r := rand.New(rand.NewSource(seed))
	f := make([]uint32, n)
	for i := range f {
		f[i] = r.Uint32()
	}
	copy(f[tuneAt:], tune)
	return f
}

// at converts an item number to milliseconds.
func at(n int) int64 { return int64(float64(n) * itemMs) }

func theme(n int) []uint32 {
	r := rand.New(rand.NewSource(99))
	t := make([]uint32, n)
	for i := range t {
		t[i] = r.Uint32()
	}
	return t
}

func TestIntroFoundAcrossEpisodes(t *testing.T) {
	tune := theme(300) // about 37 seconds
	target := episode(1, 400, tune, 2000)
	others := [][]uint32{episode(2, 100, tune, 2000), episode(3, 900, tune, 2000), episode(4, 0, tune, 2000)}
	got, ok := Intro(target, others)
	if !ok {
		t.Fatal("no intro found")
	}
	wantStart := at(400)
	if abs(got.StartMs-wantStart) > 1000 || abs(got.EndMs-at(700)) > 1000 {
		t.Fatalf("intro %v, want start near %d", got, wantStart)
	}
}

func TestIntroNeedsThreeEpisodes(t *testing.T) {
	tune := theme(300)
	if _, ok := Intro(episode(1, 400, tune, 2000), [][]uint32{episode(2, 100, tune, 2000)}); ok {
		t.Fatal("two episodes must give no intro")
	}
}

func TestIntroIgnoresShortAndUnrelated(t *testing.T) {
	short := theme(40) // about 5 seconds
	others := [][]uint32{episode(2, 100, short, 2000), episode(3, 900, short, 2000), episode(4, 5, short, 2000)}
	if _, ok := Intro(episode(1, 400, short, 2000), others); ok {
		t.Fatal("a 5 second match is not an intro")
	}
	if _, ok := Intro(episode(1, 0, nil, 2000), [][]uint32{episode(2, 0, nil, 2000), episode(3, 0, nil, 2000)}); ok {
		t.Fatal("unrelated episodes matched")
	}
}

func TestSilenceIsNotAnIntro(t *testing.T) {
	quiet := make([]uint32, 2000) // every item the same
	if _, ok := Intro(quiet, [][]uint32{quiet, quiet, quiet}); ok {
		t.Fatal("silence matched as an intro")
	}
}

func TestDecode(t *testing.T) {
	got := Decode([]byte{1, 0, 0, 0, 0, 1, 0, 0, 9})
	if len(got) != 2 || got[0] != 1 || got[1] != 256 {
		t.Fatalf("decoded %v", got)
	}
}

const log = `[blackdetect @ 0x1] black_start:100.5 black_end:101.5 black_duration:1
[silencedetect @ 0x2] silence_start: 100.2
[silencedetect @ 0x2] silence_end: 102.0 | silence_duration: 1.8
[blackdetect @ 0x1] black_start:250 black_end:250.2 black_duration:0.2
`

func TestCreditsStartPrefersBlackBesideSilence(t *testing.T) {
	d := ParseDetected(strings.NewReader(log), 2_400_000)
	if len(d.Black) != 2 || len(d.Silence) != 2 {
		t.Fatalf("parsed %+v", d)
	}
	at, ok := CreditsStart(d, 2_700_000)
	if !ok || at != 2_500_500 {
		t.Fatalf("credits at %d %v", at, ok)
	}
}

func TestCreditsNeedBlack(t *testing.T) {
	if _, ok := CreditsStart(Detected{Silence: []int64{1000}}, 600_000); ok {
		t.Fatal("silence alone gave credits")
	}
	// Black right before the end is the fade out.
	if _, ok := CreditsStart(Detected{Black: []Span{{590_000, 592_000}}}, 600_000); ok {
		t.Fatal("the fade out gave credits")
	}
}

func TestCreditsWindow(t *testing.T) {
	if got := CreditsWindow(40 * 60_000); got != 35*60_000 {
		t.Fatalf("episode window starts %d", got)
	}
	if got := CreditsWindow(120 * 60_000); got != 108*60_000 {
		t.Fatalf("film window starts %d", got)
	}
	if got := CreditsWindow(60_000); got != 0 {
		t.Fatalf("short file window starts %d", got)
	}
}

type slow struct{ hold chan struct{} }

func (slow) Ready(context.Context) bool { return true }
func (s slow) Analyse(context.Context, Request) (Reply, error) {
	<-s.hold
	return Reply{}, nil
}

func TestSerialRunsOneFileAtATime(t *testing.T) {
	hold := make(chan struct{})
	e := Serial(slow{hold}, nil)
	done := make(chan struct{})
	go func() { e.Analyse(context.Background(), Request{}); close(done) }()
	for i := 0; e.Ready(context.Background()); i++ {
		if i > 200 {
			t.Fatal("the engine never became busy")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := e.Analyse(context.Background(), Request{}); !errors.Is(err, ErrMoved) {
		t.Fatalf("a second file got %v", err)
	}
	close(hold)
	<-done
	if !e.Ready(context.Background()) {
		t.Fatal("not ready after the file finished")
	}
}

func TestSerialHonoursALimitOfTwo(t *testing.T) {
	hold := make(chan struct{})
	e := Serial(slow{hold}, func() int { return 2 })
	for range 2 {
		go e.Analyse(context.Background(), Request{})
	}
	for i := 0; e.Ready(context.Background()); i++ {
		if i > 200 {
			t.Fatal("the engine never filled both places")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := e.Analyse(context.Background(), Request{}); !errors.Is(err, ErrMoved) {
		t.Fatalf("a third file got %v", err)
	}
	close(hold)
}
