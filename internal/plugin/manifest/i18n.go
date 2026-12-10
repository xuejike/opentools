package manifest

// ResolveI18n 返回指定语言的覆盖结果。
// 如果没有对应语言的条目，回退到默认文本。
// lang 格式如 "zh-CN"、"en"。
func ResolveI18n(m *Manifest, lang string) ResolvedManifest {
	rm := ResolvedManifest{
		Manifest: *m,
		Lang:     lang,
	}

	// 尝试精确匹配
	entry, ok := m.I18n[lang]
	if !ok {
		// 尝试语言前缀匹配（如 "zh-CN" -> "zh"）
		if idx := indexOf(lang, '-'); idx > 0 {
			prefix := lang[:idx]
			entry, ok = m.I18n[prefix]
		}
	}

	if !ok {
		// 没有覆盖，使用默认值
		return rm
	}

	// 覆盖 name
	if entry.Name != "" {
		rm.Name = entry.Name
	}

	// 覆盖 features 的 explain
	rm.Features = make([]Feature, len(m.Features))
	copy(rm.Features, m.Features)

	for i, f := range rm.Features {
		if fe, ok := entry.Features[f.Code]; ok && fe.Explain != "" {
			rm.Features[i].Explain = fe.Explain
		}
	}

	return rm
}

// ResolvedManifest 是应用了 i18n 覆盖后的清单。
type ResolvedManifest struct {
	Manifest
	Lang string
}

// indexOf 返回字符串中第一个匹配字节的位置。
func indexOf(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}
