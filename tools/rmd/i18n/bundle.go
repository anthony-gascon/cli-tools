package rmdi18n

import "cli-tools/shared/i18n"

func NewTranslator() *i18n.Translator {
	return i18n.New(map[string]i18n.Dictionary{
		"en": dictEN,
		"es": dictES,
	})
}
