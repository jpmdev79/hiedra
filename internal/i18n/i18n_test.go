package i18n

import (
	"errors"
	"testing"
)

func TestSupported(t *testing.T) {
	for in, want := range map[string]string{
		"es_ES.UTF-8": "es", "es-AR": "es", "ES": "es",
		"en_US.UTF-8": "en", "fr": "en", "": "en", "C": "en",
	} {
		if got := Supported(in); got != want {
			t.Errorf("Supported(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTranslate(t *testing.T) {
	es["file %s not found: %w"] = "fichero %s no encontrado: %w"
	defer delete(es, "file %s not found: %w")
	defer Set(Lang())

	base := errors.New("boom")
	Set("en")
	if got := Errorf("file %s not found: %w", "a", base).Error(); got != "file a not found: boom" {
		t.Errorf("en: %q", got)
	}
	Set("es_ES.UTF-8")
	err := Errorf("file %s not found: %w", "a", base)
	if err.Error() != "fichero a no encontrado: boom" || !errors.Is(err, base) {
		t.Errorf("es: %q", err)
	}
	if got := T("untranslated"); got != "untranslated" {
		t.Errorf("fallback: %q", got)
	}
}
