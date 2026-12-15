package i18n

import "testing"

func TestText(t *testing.T) {
	labels := map[string]string{"zh-Hans": "日期", "ja": "日付", "ko": "", "en": "Date"}
	for lang, want := range map[string]string{"ja": "日付", "ko": "Date", "zh-Hant": "Date", "": "日期"} {
		if got := Text(lang, labels, "日期"); got != want {
			t.Errorf("Text(%q) = %q, want %q", lang, got, want)
		}
	}
	if got := Text("ja", nil, "日期"); got != "日期" {
		t.Errorf("missing resource = %q", got)
	}
}
