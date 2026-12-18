package shader

func NativeTranslationActive(hasLegacyShaderReplaceDir bool) bool {
	return !hasLegacyShaderReplaceDir
}
