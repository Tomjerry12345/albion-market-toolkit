// Package i18n picks between the English and Indonesian console/log messages.
// (The web page has its own language switch; see internal/web/index.html.)
package i18n

import (
	"os"
	"strings"
	"sync/atomic"
)

var isID atomic.Bool

func init() { Set("auto") }

// Set chooses the language: "en", "id", or "auto" (from LC_ALL/LC_MESSAGES/LANG/LANGUAGE,
// English when none says Indonesian).
func Set(lang string) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "id", "in", "indonesian", "indonesia":
		isID.Store(true)
	case "en", "english":
		isID.Store(false)
	default:
		isID.Store(detect())
	}
}

func detect() bool {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		if v := strings.ToLower(os.Getenv(k)); v != "" {
			return strings.HasPrefix(v, "id")
		}
	}
	return false
}

// Indonesian reports whether messages are currently Indonesian.
func Indonesian() bool { return isID.Load() }

// T returns the Indonesian text when Indonesian is selected, otherwise the English one.
func T(id, en string) string {
	if isID.Load() {
		return id
	}
	return en
}

// FromArgs finds "-lang x", "--lang x", "-lang=x" in args without using package flag,
// so flag descriptions can be printed in the right language.
func FromArgs(args []string) string {
	for i, a := range args {
		a = strings.TrimLeft(a, "-")
		if a == "lang" && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(a, "lang=") {
			return strings.TrimPrefix(a, "lang=")
		}
	}
	return "auto"
}
