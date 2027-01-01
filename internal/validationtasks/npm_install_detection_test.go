package validationtasks

import (
	"regexp"
	"slices"
	"strings"
)

var (
	npmInstall   = regexp.MustCompile(`(?m)(?:^|[&;|"}(]|--|sfw)[ \t]*npm (?:ci|i|install)\b`)
	miseRunTask  = regexp.MustCompile(`mise run ([\w-]+)(\$\{\{)?`)
	taskDepends  = regexp.MustCompile(`(?m)^depends = \[([^\]]*)\]`)
	taskHeader   = regexp.MustCompile(`(?m)^\[tasks\.([\w-]+)\]`)
	quotedString = regexp.MustCompile(`"([^"]+)"`)
)

// installsFromNpm reports whether the step runs an npm install, itself or through its mise tasks and their dependencies.
func installsFromNpm(toml, run string) bool {
	return npmInstall.MatchString(run) || slices.ContainsFunc(miseTasksRun(toml, run), func(task string) bool {
		return taskInstallsFromNpm(toml, task)
	})
}

// firstNpmInstalls maps each job that installs from npm to the index of its first step that does.
func firstNpmInstalls(toml string, jobs map[string]parsedWorkflowJob) map[string]int {
	installs := map[string]int{}
	for name, job := range jobs {
		index := slices.IndexFunc(job.Steps, func(step parsedWorkflowStep) bool { return installsFromNpm(toml, step.Run) })
		if index >= 0 {
			installs[name] = index
		}
	}
	return installs
}

// miseTasksRun lists the tasks the step runs. A task name that ends in a matrix value stands for every task it could name.
func miseTasksRun(toml, run string) []string {
	var tasks []string
	for _, match := range miseRunTask.FindAllStringSubmatch(run, -1) {
		name, templated := match[1], match[2] != ""
		tasks = append(tasks, slices.DeleteFunc(taskNames(toml), func(task string) bool {
			return task != name && !(templated && strings.HasPrefix(task, name))
		})...)
	}
	return tasks
}

func taskNames(toml string) []string {
	return firstGroups(taskHeader, toml)
}

func taskInstallsFromNpm(toml, task string) bool {
	return npmInstall.MatchString(taskRun(toml, task)) || slices.ContainsFunc(taskDependencies(taskBody(toml, task)), func(dependency string) bool {
		return taskInstallsFromNpm(toml, dependency)
	})
}

func tasksThatInstallWithoutSwitch(toml string) []string {
	return slices.DeleteFunc(taskNames(toml), func(task string) bool {
		return !slices.ContainsFunc(npmInstall.FindAllString(taskRun(toml, task), -1), func(install string) bool {
			return install != "}npm ci"
		})
	})
}

func stepsThatInstallDirectly(job parsedWorkflowJob) []parsedWorkflowStep {
	return slices.DeleteFunc(slices.Clone(job.Steps), func(step parsedWorkflowStep) bool { return !npmInstall.MatchString(step.Run) })
}

func taskRun(toml, task string) string {
	_, run, _ := strings.Cut(taskBody(toml, task), "\nrun = ")
	return run
}

func taskDependencies(body string) []string {
	return firstGroups(quotedString, strings.Join(firstGroups(taskDepends, body), ","))
}

func firstGroups(pattern *regexp.Regexp, text string) []string {
	var groups []string
	for _, match := range pattern.FindAllStringSubmatch(text, -1) {
		groups = append(groups, match[1])
	}
	return groups
}
