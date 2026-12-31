package recordedblocks

import (
	"errors"
	"fmt"
	"time"
)

const (
	confirmatory = "confirmatory"
	pilot        = "pilot"
)

// Posted is the pull request comment that states the frozen protocol's hash, as GitHub reports it.
type Posted struct {
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	SHA256    string    `json:"sha256"`
}

func (p Posted) check(protocolSHA256 string) error {
	switch {
	case p.URL == "" || p.CreatedAt.IsZero() || p.UpdatedAt.IsZero():
		return errors.New("the comment needs its url, created_at and updated_at")
	case p.UpdatedAt.Before(p.CreatedAt):
		return errors.New("the comment was changed before it was written")
	case p.SHA256 != protocolSHA256:
		return errors.New("the comment states the hash of another protocol")
	}
	return nil
}

// check looks at the plan alone, before any record is read. A pilot needs no posted protocol.
func (p Plan) check() error {
	switch {
	case p.Phase != confirmatory && p.Phase != pilot:
		return fmt.Errorf("the phase is confirmatory or pilot, not %q", p.Phase)
	case len(p.Arms) == 0:
		return errors.New("the protocol has no arms")
	case p.Phase == pilot:
		return nil
	case p.Posted == nil:
		return errors.New("no comment with the protocol's hash was given")
	}
	return p.Posted.check(p.ProtocolSHA256)
}

// checkRecord makes sure that a confirmatory trial ran a task and the versions of its protocol, after that was posted.
// A pilot comes before the protocol is final.
func (p Plan) checkRecord(record *recorded) error {
	if p.Phase == pilot {
		return nil
	}
	switch {
	case record.Protocol.SHA256 != p.ProtocolSHA256:
		return errors.New("ran under another protocol")
	case record.StartedAt.Before(p.Posted.CreatedAt):
		return errors.New("started before the protocol was posted")
	case record.StartedAt.Before(p.Posted.UpdatedAt):
		return errors.New("the comment with the protocol's hash was edited after this trial started")
	case p.Tasks[record.Task.Language][record.Task.ID] != record.Task.SHA256:
		return fmt.Errorf("%s is not a task of the protocol, or it changed", record.Task.ID)
	}
	return p.Pins.check(record.Task.Language, record.Versions)
}
