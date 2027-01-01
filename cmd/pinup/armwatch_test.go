// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ohartwig/pinup/fake/platformfake"
	"github.com/ohartwig/pinup/publish"
	"github.com/ohartwig/pinup/runner"
)

// One line per request, then the counts and the calls; a request that
// could not be read fails the pass, one that is not ready does not.
func TestArmWatchReportsEachRequestAndTheCounts(t *testing.T) {
	w := &platformfake.ArmWatcher{
		MRs: []publish.MergeRequest{
			{Project: "g/a", IID: 1, State: "opened", SHA: "h", Description: "x\n\n<!-- pinup:automerge direct -->\n", SourceBranch: "pinup/a", AuthorID: 322},
			{Project: "g/a", IID: 2, State: "opened", SHA: "h", Description: "x\n"},
			{Project: "g/a", IID: 3, State: "opened", SHA: "h", Description: "x\n\n<!-- pinup:automerge direct -->\n", SourceBranch: "pinup/b", AuthorID: 77},
		},
		Pipelines:  map[string]platformfake.Pipeline{"g/a!1": {Status: "running", SHA: "h"}},
		Authors:    map[string][]string{"g/a!1": {"bot@x"}},
		Identity:   publish.Identity{UserID: 322, Username: "pinup-bot", GPGKeyIDs: []int{17}},
		Signatures: map[string][]publish.CommitSignature{"g/a!1": {{SHA: "h", Type: "PGP", Status: "verified", KeyID: 17}}},
	}
	o := runner.ArmWatchOptions{Label: "pinup", AuthorEmail: "bot@x", BranchPrefix: "pinup/"}
	var out strings.Builder
	if err := armWatch(context.Background(), w, func() int64 { return 7 }, o, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"  g/a!1 armed: ", "  g/a!2 skipped: no automerge marker", "  g/a!3 refused: not the bot's request: opened by", "3 open requests labelled pinup in scope: 1 armed, 0 merged, 0 not yet, 0 deferred, 0 disarmed, 1 refused, 1 skipped, 0 failed; 7 API calls"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
	w.MRs[0].Automerge = false
	w.ReadErr = errors.New("boom")
	if err := armWatch(context.Background(), w, func() int64 { return 0 }, o, &out); err == nil {
		t.Error("a request that could not be read did not fail the pass")
	}
}

// An empty branch prefix would let no request be told to be the bot's;
// the command refuses it before it reads anything.
func TestArmWatchRefusesAnEmptyBranchPrefix(t *testing.T) {
	var out, errw strings.Builder
	err := cmdArmWatch([]string{"--branch-prefix=", "--author-email", "bot@x"}, &out, &errw)
	if err == nil || !strings.Contains(err.Error(), "--branch-prefix must not be empty") {
		t.Errorf("err = %v", err)
	}
}
