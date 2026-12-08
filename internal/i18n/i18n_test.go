package i18n

import "testing"

func TestSupportedLocalesAndNormalization(t *testing.T) {
	if len(Supported) != 12 {
		t.Fatalf("expected 12 supported locales, got %d", len(Supported))
	}
	cases := map[string]string{
		"":        "en-US",
		"en":      "en-US",
		"en_GB":   "en-US",
		"zh":      "zh-CN",
		"zh-Hans": "zh-CN",
		"zh-TW":   "zh-TW",
		"zh_HK":   "zh-TW",
		"ja":      "ja-JP",
		"ko":      "ko-KR",
		"de":      "de-DE",
		"fr":      "fr-FR",
		"es":      "es-ES",
		"pt":      "pt-BR",
		"ru":      "ru-RU",
		"it":      "it-IT",
		"ar":      "ar-SA",
		"xx-YY":   "en-US",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}

	for _, code := range Supported {
		ns := Get(code)
		if ns.AppName == "" || ns.TrayOpenBoard == "" || ns.OrbPasteClipboard == "" || ns.DialogPickDirTitle == "" || ns.ClipboardEmpty == "" {
			t.Errorf("locale %s has empty native string fields: %+v", code, ns)
		}
	}
}
