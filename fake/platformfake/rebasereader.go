// SPDX-FileCopyrightText: 2027 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package platformfake

import (
	"context"

	"github.com/ohartwig/pinup/publish"
)

var _ publish.RebaseReader = (*Platform)(nil)

// RebaseState answers from States by request iid; a missing iid is a
// request with no pipeline and no base. StateErr fails it.
func (p *Platform) RebaseState(_ context.Context, _ string, iid int) (publish.RebaseState, error) {
	p.record("RebaseState")
	if p.StateErr != nil {
		return publish.RebaseState{}, p.StateErr
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.States[iid], nil
}

// Self answers Identity; SelfErr fails it.
func (p *Platform) Self(_ context.Context) (publish.Identity, error) {
	p.record("Self")
	if p.SelfErr != nil {
		return publish.Identity{}, p.SelfErr
	}
	return p.Identity, nil
}

// CommitSignatures answers from Signatures by request iid; SignaturesErr
// fails it.
func (p *Platform) CommitSignatures(_ context.Context, _ string, iid int) ([]publish.CommitSignature, error) {
	p.record("CommitSignatures")
	if p.SignaturesErr != nil {
		return nil, p.SignaturesErr
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.Signatures[iid], nil
}
