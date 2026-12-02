package tstoolchain

import (
	"path/filepath"
)

func ClassifyCandidate(digests DigestSource, origin string, locate func() (string, bool)) candidate {
	candidate := candidate{Origin: origin, Class: ClassAbsent}
	location, ok := locate()
	if !ok {
		return candidate
	}
	installed, exists, unreadable := readTypescriptVersionAt(location)
	if unreadable {
		candidate.Class = ClassUnreadable
		return candidate
	}
	if !exists {
		return candidate
	}

	candidate.Version = installed
	candidate.Path = location
	if !IsSupportedTypescriptVersion(installed) {
		candidate.Class = ClassUnsupported
		return candidate
	}
	real, err := filepath.EvalSymlinks(location)
	if err != nil {
		candidate.Class = ClassUnreadable
		return candidate
	}
	nativeDir, _, nativeOK := resolveNativePackage(location, installed)
	if !nativeOK {
		candidate.Class = ClassNativeInvalid
		return candidate
	}
	realNative, err := filepath.EvalSymlinks(nativeDir)
	if err != nil {
		candidate.Class = ClassNativeInvalid
		return candidate
	}
	if !verifiedAgainst(digests, real, realNative, installed) {
		candidate.Class = ClassNotPublished
		return candidate
	}
	candidate.Class = ClassEligible
	candidate.Path = real
	candidate.NativePath = realNative
	return candidate
}

func noCandidateEvaluation(origin, class string) originEvaluation {
	return originEvaluation{candidate: candidate{Origin: origin, Class: class}}
}

// projectCompilerLocator is where the project's compiler is, before its links are followed.
func projectCompilerLocator(manifestDir string) func() (string, bool) {
	return func() (string, bool) {
		if manifestDir == "" {
			return "", false
		}
		return filepath.Join(manifestDir, "node_modules", "typescript"), true
	}
}
