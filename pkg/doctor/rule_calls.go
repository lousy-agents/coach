package doctor

// callRule runs one call into a caller's rule and reports whether it returned. A panic there is a bug in the caller's
// rule; it decides by whether the call returned, not by recover's value, which is nil for panic(nil) under
// GODEBUG=panicnil=1, and the value never reaches the run's error.
func callRule(call func()) (returned bool) {
	defer func() {
		if !returned {
			recover()
		}
	}()
	call()
	return true
}
