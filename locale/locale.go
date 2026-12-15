// Package locale 处理界面语言选择。翻译缺失的回退由 i18n 处理。
package locale

import "golang.org/x/text/language"

const (
	SimplifiedChinese  = "zh-Hans"
	TraditionalChinese = "zh-Hant"
	English            = "en"
	Japanese           = "ja"
	Korean             = "ko"
)

func Supported() [5]string {
	return [...]string{SimplifiedChinese, TraditionalChinese, English, Japanese, Korean}
}

func IsSupported(code string) bool {
	for _, supported := range Supported() {
		if code == supported {
			return true
		}
	}
	return false
}

// RequestLanguage 按 Accept-Language 权重选取支持的语言。空结果允许入口按需查询员工偏好。
func RequestLanguage(header string) string {
	tags, _, _ := language.ParseAcceptLanguage(header)
	for _, tag := range tags {
		base, _, _ := tag.Raw()
		code := base.String()
		if code == "zh" {
			// 显式脚本优先，否则由地区推断简繁。
			script, _ := tag.Script()
			code = "zh-" + script.String()
		}
		if IsSupported(code) {
			return code
		}
	}
	return ""
}

// Resolve 接收 RequestLanguage 的结果及数据库中的标准语言码。
func Resolve(request, employee, shop string) string {
	for _, code := range [...]string{request, employee, shop} {
		if IsSupported(code) {
			return code
		}
	}
	return English
}
