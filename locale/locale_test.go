package locale

import "testing"

func TestRequestLanguage(t *testing.T) {
	for header, want := range map[string]string{
		"zh": SimplifiedChinese, "zh-SG": SimplifiedChinese, "zh-CN": SimplifiedChinese,
		"zh-HK": TraditionalChinese, "zh-MO": TraditionalChinese, "zh-TW": TraditionalChinese,
		"zh-Hant-SG": TraditionalChinese, "zh-Hans-TW": SimplifiedChinese,
		"en-SG": English, "ja-JP": Japanese, "ko-KR": Korean,
		"fr,ja;q=0.4,ko-KR;q=0.9": Korean, "ja;q=0,*": "", "de-DE": "", "": "",
	} {
		if got := RequestLanguage(header); got != want {
			t.Errorf("RequestLanguage(%q) = %q, want %q", header, got, want)
		}
	}
}

func TestResolve(t *testing.T) {
	for _, tc := range []struct{ request, employee, shop, want string }{
		{"ko", "ja", "zh-Hans", "ko"},
		{"", "ja", "zh-Hans", "ja"},
		{"", "", "zh-Hant", "zh-Hant"},
		{"", "de", "ko", "ko"},
		{"", "", "", "en"},
	} {
		if got := Resolve(tc.request, tc.employee, tc.shop); got != tc.want {
			t.Errorf("Resolve(%+v) = %q", tc, got)
		}
	}
}
