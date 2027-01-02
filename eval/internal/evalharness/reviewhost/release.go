package reviewhost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const (
	studyRef       = "refs/heads/study"
	lookEvery      = 5 * time.Minute
	leastTimeToRun = time.Hour
)

// released waits for the frozen protocol, or takes the one this run already accepted.
func (s *session) released(ctx context.Context) (Protocol, []reviewtasks.Task, error) {
	if s.state.Frozen != nil {
		return s.acceptedBefore()
	}
	for {
		if err := s.worthWaiting(); err != nil {
			return Protocol{}, nil, err
		}
		found, reasons := s.look(ctx)
		if found != nil && len(reasons) == 0 {
			return found.protocol, found.tasks, s.accept(found)
		}
		s.say("Waiting for the frozen protocol. %s", strings.Join(reasons, "; "))
		if err := s.publish(ctx, status{State: "waiting", Reasons: reasons}); err != nil && ctx.Err() == nil {
			s.say("%v. It is tried again", err)
		}
		if err := s.Sleep(ctx, lookEvery); err != nil {
			return Protocol{}, nil, err
		}
	}
}

func (s *session) worthWaiting() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	block := s.state.longest(phasePilot)
	runs, _ := reviewrun.ModelRuns(s.Draft.Arms)
	trials, tokens := s.spent()
	labels, tokensForLabels := s.Draft.labelReserve()
	caps, most := s.Permission.Caps, min(s.Permission.Caps.TokensPerRun, s.Draft.Budget.pick(s.state.PilotBudget.Larger).TokensPerRun)
	if !now.Before(s.Draft.Clock.LastStart) || s.Permission.expiry().Sub(now) < max(leastTimeToRun, block) || s.hoursLeft(now) <= block ||
		trials+runs+labels > caps.Trials || tokens+int64(runs)*most+tokensForLabels > caps.TokensTotal {
		return &stopped{code: "no_frozen_protocol", text: "no frozen protocol came while the permission still left enough time, trials and tokens for a block"}
	}
	return nil
}

type candidate struct {
	data     []byte
	commit   string
	protocol Protocol
	tasks    []reviewtasks.Task
}

// look fetches the study branch and reads one file of it. The reasons say why the runs may not start yet.
func (s *session) look(ctx context.Context) (*candidate, []string) {
	clone := s.Home.studyClone()
	if err := FetchStudy(ctx, s.Home, s.Remotes, s.study()); err != nil {
		s.say("%v", err)
		return nil, []string{"the study branch cannot be fetched"}
	}
	commit, err := gitOutput(ctx, clone, "log", "-1", "--format=%H", studyRef, "--", s.study().Frozen)
	commit = strings.TrimSpace(commit)
	if err != nil || commit == "" {
		return nil, []string{"it is not on the study branch"}
	}
	data, err := gitOutput(ctx, clone, "show", studyRef+":"+s.study().Frozen)
	if err != nil {
		return nil, []string{"it is not on the study branch"}
	}
	found := &candidate{data: []byte(data), commit: commit}
	if found.protocol, err = ParseProtocol(found.data); err != nil {
		return nil, []string{"it cannot be read as a protocol"}
	}
	if found.protocol.Status != "frozen" {
		return nil, []string{"its status is not frozen"}
	}
	var reasons []string
	if _, err := gitOutput(ctx, clone, "merge-base", "--is-ancestor", s.Commit, commit); err != nil {
		reasons = append(reasons, "its commit does not descend from the runner's")
	}
	return found, append(append(reasons, s.differences(found)...), s.unannounced(ctx, found)...)
}

// differences are the ways in which the protocol is not the draft with the pilot's numbers filled in.
func (s *session) differences(found *candidate) []string {
	var reasons []string
	protocol := found.protocol
	for _, path := range protocol.changesFrom(s.Draft) {
		reasons = append(reasons, "it changes "+path)
	}
	s.mu.Lock()
	pushed := s.state.PilotPushed
	trials, _ := s.spent()
	s.mu.Unlock()
	if pushed == "" || protocol.Pilot.RecordsSHA256 != pushed {
		reasons = append(reasons, "pilot.records_sha256 is not the hash of the pushed pilot")
	}
	if protocol.ParallelRuns < 1 || protocol.ParallelRuns > s.Permission.Caps.ParallelRuns {
		reasons = append(reasons, "parallel_runs is not between 1 and the permitted number")
	}
	reasons = append(reasons, s.otherTasks(protocol)...)
	var err error
	if found.tasks, err = protocol.ChooseTasks(s.Tasks); err != nil {
		reasons = append(reasons, err.Error())
	}
	if err := protocol.mainChoice(); err != nil {
		return append(reasons, err.Error())
	}
	runs, err := reviewrun.ModelRuns(protocol.Arms)
	units, _ := protocol.units(phaseConfirmatory, s.Tasks, found.tasks)
	labels, _ := protocol.labelReserve()
	if err != nil || trials+runs*len(units)+labels > s.Permission.Caps.Trials {
		reasons = append(reasons, "it needs more trials than the permission has left")
	}
	return reasons
}

func (s *session) otherTasks(protocol Protocol) []string {
	var reasons []string
	if s.Unchanged != nil && !s.Unchanged() {
		reasons = append(reasons, "the tasks on this computer changed after the start")
	}
	for language, named := range protocol.Seeds.TasksSHA256 {
		for id, hash := range named {
			if s.TaskTrees[language][id] != hash {
				reasons = append(reasons, fmt.Sprintf("%s%s.%s is not the runner's", tasksPath, language, id))
			}
		}
	}
	if protocol.hasCells() && !maps.EqualFunc(protocol.Seeds.TasksWithoutRulesSHA256, s.TreesWithoutRules, maps.Equal) {
		reasons = append(reasons, "seeds.tasks_without_rules_sha256 is not the runner's")
	}
	if protocol.Seeds.KeysSHA256 != s.KeysSHA256 {
		reasons = append(reasons, "seeds.keys_sha256 is not the runner's")
	}
	return reasons
}

func (s *session) accept(found *candidate) error {
	if err := replaceFile(s.Home.frozenFile(), found.data); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Frozen = &frozen{SHA256: found.protocol.SHA256, Commit: found.commit}
	return s.save()
}

func (s *session) acceptedBefore() (Protocol, []reviewtasks.Task, error) {
	data, err := os.ReadFile(s.Home.frozenFile())
	if err != nil {
		return Protocol{}, nil, err
	}
	if reviewrecords.SHA256(data) != s.state.Frozen.SHA256 {
		return Protocol{}, nil, errors.New("the frozen protocol on this computer is not the one that was accepted")
	}
	protocol, err := ParseProtocol(data)
	if err != nil {
		return Protocol{}, nil, err
	}
	if other := s.otherTasks(protocol); len(other) > 0 {
		return Protocol{}, nil, errors.New(strings.Join(other, "; "))
	}
	tasks, err := protocol.ChooseTasks(s.Tasks)
	return protocol, tasks, err
}

// unannounced says why the final pull request does not show this protocol. Only a member's comment counts, because
// anyone can comment on a public repository.
func (s *session) unannounced(ctx context.Context, found *candidate) []string {
	comments, err := announcements(ctx, s.Remotes.API, s.study())
	if err != nil {
		s.say("%v", err)
		return []string{"the final pull request's comments cannot be read"}
	}
	for _, comment := range comments {
		if slices.Contains([]string{"OWNER", "MEMBER", "COLLABORATOR"}, comment.Association) &&
			strings.Contains(comment.Body, found.protocol.SHA256) && strings.Contains(comment.Body, found.commit) {
			return nil
		}
	}
	return []string{"no comment of a member on the final pull request has its hash and commit"}
}

type comment struct {
	Body        string `json:"body"`
	Association string `json:"author_association"`
}

// announcements are the comments on the open pull request from the study branch.
func announcements(ctx context.Context, api string, study Study) ([]comment, error) {
	owner, _, _ := strings.Cut(repositoryName, "/")
	var pulls []struct {
		Number int `json:"number"`
	}
	query := url.Values{"head": {owner + ":" + study.Branch}, "state": {"open"}}
	if err := getJSON(ctx, api, "pulls?"+query.Encode(), &pulls); err != nil {
		return nil, err
	}
	if len(pulls) == 0 {
		return nil, fmt.Errorf("there is no open pull request from %s, where the frozen protocol is announced. This is for the study's maintainers, not for you", study.Branch)
	}
	var all []comment
	for _, pull := range pulls {
		for page := 1; page <= 20; page++ {
			var comments []comment
			if err := getJSON(ctx, api, fmt.Sprintf("issues/%d/comments?per_page=100&page=%d", pull.Number, page), &comments); err != nil {
				return nil, err
			}
			all = append(all, comments...)
			if len(comments) < 100 {
				break
			}
		}
	}
	return all, nil
}

var apiClient = &http.Client{Timeout: 30 * time.Second}

func getJSON(ctx context.Context, api, path string, into any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/repos/"+repositoryName+"/"+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := apiClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub answered %s", response.Status)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 16<<20)).Decode(into)
}
