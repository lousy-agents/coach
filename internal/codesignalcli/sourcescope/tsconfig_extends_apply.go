package sourcescope

// applyTSConfigBase fills whichever of config's Include/Exclude/Files the child left unset with base's own, rebased to
// base's directory, with ${configDir} naming configDir.
func applyTSConfigBase(config tsConfig, snapshotRoot, baseDir, configDir string, base tsConfig) tsConfig {
	if config.Include == nil {
		config.Include = rebaseTSConfigPatterns(snapshotRoot, baseDir, configDir, base.Include)
	}
	if config.Exclude == nil {
		config.Exclude = rebaseTSConfigPatterns(snapshotRoot, baseDir, configDir, base.Exclude)
	}
	if config.Files == nil && base.Files != nil {
		rebased := rebaseTSConfigPatterns(snapshotRoot, baseDir, configDir, *base.Files)
		config.Files = &rebased
	}
	return config
}
