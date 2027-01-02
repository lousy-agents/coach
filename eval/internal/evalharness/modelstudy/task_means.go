package modelstudy

import (
	"slices"
)

func tasksOf(groups ...[]Session) []string {
	var tasks []string
	for _, group := range groups {
		for _, session := range group {
			tasks = append(tasks, session.Task)
		}
	}
	slices.Sort(tasks)
	return slices.Compact(tasks)
}

// taskMeans is the mean of each task's repeats. A task with fewer measured repeats than fewest has none.
func taskMeans(sessions []Session, value func(Session) *float64, fewest int) map[string]float64 {
	values := map[string][]float64{}
	for _, session := range sessions {
		if measured := value(session); measured != nil {
			values[session.Task] = append(values[session.Task], *measured)
		}
	}
	means := map[string]float64{}
	for _, task := range tasksOf(sessions) {
		if len(values[task]) < fewest {
			continue
		}
		means[task] = mean(values[task])
	}
	return means
}

func mean(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}
