package codesignalcli

func userCacheRoot(_ string, platform func() (string, error)) (string, error) { return platform() }
