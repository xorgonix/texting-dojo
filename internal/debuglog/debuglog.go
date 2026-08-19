package debuglog

import (
	"log"
	"sync/atomic"
)

var enabled atomic.Bool

func SetEnabled(value bool) {
	enabled.Store(value)
}

func Enabled() bool {
	return enabled.Load()
}

func Printf(format string, args ...any) {
	if Enabled() {
		log.Printf("DEBUG: "+format, args...)
	}
}
