// Package i18n 为业务项目自有的系统文案提供统一的缺译回退。
package i18n

import "github.com/AsanoRin/go-regional/locale"

// Text 只处理已登记的系统文案。未指定展示语言时保留原文。
// translations 是单个资源键的语言表，模板可以在选定后交给业务现有的渲染器。
func Text(language string, translations map[string]string, original string) string {
	if language == "" {
		return original
	}
	if text := translations[language]; text != "" {
		return text
	}
	if text := translations[locale.English]; text != "" {
		return text
	}
	return original
}
