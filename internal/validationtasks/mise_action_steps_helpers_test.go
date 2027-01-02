package validationtasks

import (
	"slices"
	"strings"
)

const goVersionVerifierPath = ".github/scripts/verify-go-version.sh"

func miseTomlMinVersion(toml string) string {
	m := miseTomlMinVersionPattern.FindStringSubmatch(toml)
	if m == nil {
		return ""
	}
	return m[1]
}

func stepWithString(step parsedWorkflowStep, key string) (string, bool) {
	raw, ok := step.With[key]
	if !ok {
		return "", false
	}
	val, ok := raw.(string)
	if !ok || strings.TrimSpace(val) == "" {
		return "", false
	}
	return val, true
}

func isMiseActionUses(uses string) bool {
	return strings.Contains(uses, "jdx/mise-action@")
}

func miseStepProvisionsGo(step parsedWorkflowStep) bool {
	if installDisabled(step.With["install"]) {
		return false
	}
	if _, hasInlineToml := stepWithString(step, "mise_toml"); hasInlineToml {
		return false
	}
	if _, hasToolVersions := stepWithString(step, "tool_versions"); hasToolVersions {
		return false
	}
	args, ok := stepWithString(step, "install_args")
	if !ok {
		return true
	}
	return slices.Contains(strings.Fields(args), "go")
}

func installDisabled(raw any) bool {
	switch v := raw.(type) {
	case bool:
		return !v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "false")
	default:
		return false
	}
}

func stepInvokesGoVersionVerifier(step parsedWorkflowStep) bool {
	for _, line := range strings.Split(step.Run, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == goVersionVerifierPath || trimmed == "./"+goVersionVerifierPath {
			return true
		}
	}
	return false
}

func jobProvisionsAndVerifiesGoBeforeGoReleaser(job parsedWorkflowJob) bool {
	miseGoIdx := -1
	verifyGoIdx := -1
	goreleaserIdx := -1
	for i, step := range job.Steps {
		if miseGoIdx == -1 && isMiseActionUses(step.Uses) && miseStepProvisionsGo(step) {
			miseGoIdx = i
		}
		if miseGoIdx >= 0 && verifyGoIdx == -1 && stepInvokesGoVersionVerifier(step) {
			verifyGoIdx = i
		}
		if goreleaserIdx == -1 && strings.Contains(step.Uses, "goreleaser/goreleaser-action@") {
			goreleaserIdx = i
		}
	}
	return miseGoIdx >= 0 && verifyGoIdx > miseGoIdx && goreleaserIdx > verifyGoIdx
}

func effectiveEnvValue(workflowEnv, jobEnv map[string]string, key string) string {
	if val, ok := jobEnv[key]; ok {
		return strings.TrimSpace(val)
	}
	return strings.TrimSpace(workflowEnv[key])
}

func jobLocksGoToolchainLocal(workflowEnv, jobEnv map[string]string) bool {
	return effectiveEnvValue(workflowEnv, jobEnv, "GOTOOLCHAIN") == "local"
}

// isRealMiseLeg names the jobs that each prove one mise year coach accepts: they pin their own release, so they are
// outside the rule that every other step pins the same one.
func isRealMiseLeg(jobName string) bool {
	return jobName == "real-mise-2026" || jobName == "real-mise-2027"
}
