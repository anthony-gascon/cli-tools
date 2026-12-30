package i18n

import (
	"fmt"
	"os"
	"strings"
)

type Dictionary map[string]string

type Translator struct {
	registries map[string]Dictionary
	active     Dictionary
	fallback   Dictionary
}

func New(registries map[string]Dictionary) *Translator {
	fallback := registries["en"]
	active := fallback

	raw := os.Getenv("LC_ALL")
	if raw == "" {
		raw = os.Getenv("LC_MESSAGES")
	}
	if raw == "" {
		raw = os.Getenv("LANG")
	}

	if len(raw) >= 2 {
		code := strings.ToLower(raw[:2])
		if dict, exists := registries[code]; exists {
			active = dict
		}
	}

	return &Translator{
		registries: registries,
		active:     active,
		fallback:   fallback,
	}
}

func (t *Translator) T(key string, args ...any) string {
	tmpl, ok := t.active[key]
	if !ok {
		tmpl, ok = t.fallback[key]
		if !ok {
			return key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(tmpl, args...)
	}
	return tmpl
}
