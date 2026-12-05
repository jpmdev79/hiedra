// Package i18n translates the messages the backend shows in the UI.
//
// Messages are written in English in the code and used as keys into a
// catalog per language (es.go); a message missing from the catalog is
// shown in English. The frontend sets the language with Set.
package i18n

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
)

// catalogs maps a language to its translations, keyed by the English text.
var catalogs = map[string]map[string]string{
	"es": es,
}

var lang atomic.Value // string

// Until the frontend says otherwise (e.g. errors found at startup), follow
// the system locale.
func init() { lang.Store(fromEnv()) }

func fromEnv() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return Supported(v)
		}
	}
	return "en"
}

// Supported returns the catalog language for a locale such as "es_ES.UTF-8"
// or "es-AR", or "en" when there is none.
func Supported(locale string) string {
	l := strings.ToLower(locale)
	if i := strings.IndexAny(l, "_-."); i >= 0 {
		l = l[:i]
	}
	if _, ok := catalogs[l]; ok {
		return l
	}
	return "en"
}

// Set changes the language of the messages created from now on.
func Set(locale string) { lang.Store(Supported(locale)) }

// Lang is the current language.
func Lang() string { return lang.Load().(string) }

// T translates msg.
func T(msg string) string {
	if s, ok := catalogs[Lang()][msg]; ok {
		return s
	}
	return msg
}

// Sprintf formats the translation of format.
func Sprintf(format string, a ...any) string { return fmt.Sprintf(T(format), a...) }

// Errorf is fmt.Errorf with the format translated (%w works as usual).
func Errorf(format string, a ...any) error { return fmt.Errorf(T(format), a...) }

// Error is errors.New with msg translated.
func Error(msg string) error { return errors.New(T(msg)) }
