// SPDX-FileCopyrightText: 2027 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ohartwig/pinup/fake/platformfake"
	"github.com/ohartwig/pinup/model"
)

// A planned branch somebody else committed to is left to them as a
// warning: held with foreignCommits, counted in the plan's stats, its
// request untouched, and the branches after it still run. A real failure
// beside it stays a failure. Measured 2027-01-01: an agent's fix on
// pinup/anchore-syft-1.x was reported as "push: ... leaving it to them",
// a failed branch like any other.
func TestABranchWithForeignCommitsIsAWarningNotAFailure(t *testing.T) {
	for _, tc := range []struct {
		name       string
		createErr  error
		wantFailed []string
	}{
		{name: "foreign commits alone: nothing failed"},
		{name: "foreign commits beside a real failure: that one still fails", createErr: errors.New("gitlab: 500 Internal Server Error"), wantFailed: []string{"renovate/golang-1.x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote, repo := fixture(t)
			pf := &platformfake.Platform{}
			ctx := context.Background()
			alpine := model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}}
			if _, err := Execute(ctx, plan(alpine), options(repo, pf)); err != nil {
				t.Fatal(err)
			}
			if len(pf.MRs) != 1 {
				t.Fatalf("one request expected, %d", len(pf.MRs))
			}
			// Somebody pushes a fix onto the bot's branch.
			theirs := filepath.Join(filepath.Dir(repo.Dir), "theirs")
			mustGit(t, filepath.Dir(repo.Dir), "clone", "--quiet", "--branch", "renovate/alpine-3.x", remote, theirs)
			os.WriteFile(filepath.Join(theirs, "NOTE"), []byte("fix\n"), 0o644)
			mustGit(t, theirs, "add", "NOTE")
			mustGit(t, theirs, "-c", "user.name=Agent", "-c", "user.email=agent@example.invalid", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "fix: theirs")
			mustGit(t, theirs, "push", "--quiet", remote, "renovate/alpine-3.x")
			head := func() string {
				cmd := exec.Command("git", "ls-remote", remote, "refs/heads/renovate/alpine-3.x")
				cmd.Env = append(os.Environ(), testEnv...)
				out, _ := cmd.Output()
				return string(out)
			}
			before := head()

			pf.CreateErr = tc.createErr
			second := plan(
				model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.22")}},
				model.Branch{Name: "renovate/golang-1.x", Title: "b", UpdateKeys: []string{"Containerfile|golang|1.26"}, Edits: []model.Edit{edit("1.26", "1.27")}},
			)
			outs, err := Execute(ctx, second, options(repo, pf))
			if err != nil {
				t.Fatal(err)
			}
			var failed []string
			var left *Outcome
			for i, o := range outs {
				if o.Action == "failed" {
					failed = append(failed, o.Branch)
				}
				if o.Branch == "renovate/alpine-3.x" {
					left = &outs[i]
				}
			}
			if !slices.Equal(failed, tc.wantFailed) {
				t.Errorf("failed = %v, want %v: %+v", failed, tc.wantFailed, outs)
			}
			if left == nil || left.Action != "held" || left.MRIID != 1 || !slices.Equal(left.Foreign, []string{"agent@example.invalid"}) || !strings.Contains(left.Message, "agent@example.invalid") {
				t.Fatalf("the foreign branch: %+v", left)
			}
			if tc.createErr == nil && (len(pf.MRs) != 2 || pf.MRs[1].SourceBranch != "renovate/golang-1.x") {
				t.Errorf("the branch after the foreign one must still open: %+v", pf.MRs)
			}
			if got := head(); got != before {
				t.Errorf("the foreign branch was pushed: %q -> %q", before, got)
			}
			if second.Stats.BranchesForeignCommits != 1 {
				t.Errorf("stats.branchesForeignCommits = %d, want 1", second.Stats.BranchesForeignCommits)
			}
			if second.Branches[0].SuppressedBy != model.BlockForeignCommits {
				t.Errorf("branch reason = %q, want %q", second.Branches[0].SuppressedBy, model.BlockForeignCommits)
			}
			u := second.Updates[0]
			if len(u.Blocks) != 1 || u.Blocks[0].Reason != model.BlockForeignCommits || !strings.Contains(u.Blocks[0].Note, "agent@example.invalid") {
				t.Errorf("update blocks: %+v", u.Blocks)
			}
			warned := slices.ContainsFunc(second.Warnings, func(w model.Warning) bool {
				return w.Stage == "publish" && strings.Contains(w.Msg, "renovate/alpine-3.x") && strings.Contains(w.Msg, "leaving it to them")
			})
			if !warned {
				t.Errorf("no publish warning names the foreign branch: %+v", second.Warnings)
			}
			if pf.MRs[0].State != "opened" {
				t.Errorf("the foreign branch's request must stay open: %+v", pf.MRs[0])
			}
		})
	}
}

func TestForeignCommitsNamesEveryAuthor(t *testing.T) {
	err := error(&foreignCommits{authors: []string{"a@example.invalid", "b@example.invalid"}})
	if got := err.Error(); got != "branch carries commits by a@example.invalid, b@example.invalid; leaving it to them" {
		t.Errorf("Error() = %q", got)
	}
}
