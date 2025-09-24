package utils

// mergeImports merges import maps with deduplication
func MergeImports(target map[string]map[string]bool, source map[string][]string) {
	for module, imps := range source {
		if target[module] == nil {
			target[module] = make(map[string]bool)
		}
		for _, imp := range imps {
			target[module][imp] = true
		}
	}
}
