package recordedblocks

import (
	"errors"
	"fmt"
	"time"
)

// Posted is the pull request comment that states the frozen protocol's hash, as GitHub reports it.
type Posted struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	SHA256    string    `json:"sha256"`
}

// checkProtocol makes sure that every confirmatory trial started after its protocol was posted. A pilot needs none.
func (p Plan) checkProtocol(records map[string]*recorded) error {
	if p.Phase != "confirmatory" {
		return nil
	}
	if p.Posted == nil {
		return errors.New("no comment with the protocol's hash was given")
	}
	if p.Posted.SHA256 != p.ProtocolSHA256 {
		return errors.New("the comment states the hash of another protocol")
	}
	for name, record := range records {
		if record.Phase != p.Phase {
			continue
		}
		switch {
		case record.Protocol.SHA256 != p.ProtocolSHA256:
			return fmt.Errorf("%s: ran under another protocol", name)
		case record.StartedAt.Before(p.Posted.CreatedAt):
			return fmt.Errorf("%s: started before the protocol was posted", name)
		case record.StartedAt.Before(p.Posted.UpdatedAt):
			return fmt.Errorf("%s: the comment with the protocol's hash was edited after this trial started", name)
		}
	}
	return nil
}
