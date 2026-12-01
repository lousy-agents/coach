package sourcescope

// rebasedPatterns is base's own Include, Exclude and Files rebased to baseDir, with ${configDir} naming configDir.
func rebasedPatterns(base tsConfig, snapshotRoot, baseDir, configDir string) tsConfig {
	rebased := tsConfig{
		Include: rebaseTSConfigPatterns(snapshotRoot, baseDir, configDir, base.Include),
		Exclude: rebaseTSConfigPatterns(snapshotRoot, baseDir, configDir, base.Exclude),
	}
	if base.Files != nil {
		files := rebaseTSConfigPatterns(snapshotRoot, baseDir, configDir, *base.Files)
		rebased.Files = &files
	}
	return rebased
}

// fillUnset gives config whichever of Include, Exclude and Files it leaves unset, from inherited.
func fillUnset(config, inherited tsConfig) tsConfig {
	if config.Include == nil {
		config.Include = inherited.Include
	}
	if config.Exclude == nil {
		config.Exclude = inherited.Exclude
	}
	if config.Files == nil {
		config.Files = inherited.Files
	}
	return config
}
