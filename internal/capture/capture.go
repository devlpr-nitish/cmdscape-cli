package capture

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"
)

func NewEventID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("evt-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func Parse(text string) (name, subcommand string) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", ""
	}

	name = fields[0]
	if idx := strings.LastIndexAny(name, `/\`); idx >= 0 && idx < len(name)-1 {
		name = name[idx+1:]
	}

	if len(fields) > 1 && !strings.HasPrefix(fields[1], "-") {
		subcommand = fields[1]
	}
	return name, subcommand
}
