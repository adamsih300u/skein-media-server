package convert

import (
	"fmt"
	"time"
)

// speedEvery is the least time between two speed reports.
const speedEvery = 10 * time.Second

// speedReporter returns a callback for FFmpeg's speed that reports at most
// once every speedEvery.
func (r Request) speedReporter() func(float64) {
	var last time.Time
	return func(x float64) {
		if time.Since(last) < speedEvery {
			return
		}
		last = time.Now()
		r.say(Status{Speed: x})
	}
}

// qualityName is the label for the encoder's quality number.
func (e Encoder) qualityName() string {
	if e.Flag == "-crf" {
		return "CRF"
	}
	return "QP"
}

// kind says whether the encoder runs in hardware or software.
func (e Encoder) kind() string {
	if e.Hardware {
		return "hardware"
	}
	return "software"
}

// chosenNote is the log line for the encoder choice. A software choice made
// where hardware was possible carries its reason.
func chosenNote(e Encoder, why string) string {
	if why != "" {
		return fmt.Sprintf("Encoder %s (%s): %s.", e.Name, e.kind(), why)
	}
	return fmt.Sprintf("Encoder %s (%s).", e.Name, e.kind())
}
