// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/fake/platformfake"
	"github.com/ohartwig/pinup/git"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

var (
	now     = time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC)
	testEnv = []string{
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
		"GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid",
	}
)

const containerfile = "FROM alpine:3.20\nFROM golang:1.26\n"

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), testEnv...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// fixture: a bare remote with a Containerfile on main, and a clone.
func fixture(t *testing.T) (remote string, repo *git.Repo) {
	t.Helper()
	if err := git.Available(); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	remote = filepath.Join(root, "remote.git")
	seed := filepath.Join(root, "seed")
	mustGit(t, root, "init", "--quiet", "--bare", "--initial-branch=main", remote)
	mustGit(t, root, "init", "--quiet", "--initial-branch=main", seed)
	os.WriteFile(filepath.Join(seed, "Containerfile"), []byte(containerfile), 0o644)
	mustGit(t, seed, "add", "Containerfile")
	mustGit(t, seed, "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "init")
	mustGit(t, seed, "push", "--quiet", remote, "main")
	r, err := git.Clone(context.Background(), remote, filepath.Join(root, "work"), git.CloneOptions{}, testEnv)
	if err != nil {
		t.Fatal(err)
	}
	r.Env = testEnv
	return remote, r
}

func edit(old, new string) model.Edit {
	i := strings.Index(containerfile, old)
	return model.Edit{File: "Containerfile", Start: i, End: i + len(old), Old: old, New: new, Manager: "dockerfile"}
}

func plan(branches ...model.Branch) *model.Plan {
	p := &model.Plan{SchemaVersion: model.SchemaVersion, Branches: branches}
	for i := range branches {
		for j, k := range branches[i].UpdateKeys {
			// A branch names an update by its key: the dependency and
			// the value it moves to.
			p.Updates = append(p.Updates, model.Update{DepKey: k, NewValue: "x"})
			p.Deps = append(p.Deps, model.Dependency{DepName: k, CustomManager: model.NoCustomManager})
			branches[i].UpdateKeys[j] = k + ">x"
		}
	}
	p.Branches = branches
	return p
}

func options(repo *git.Repo, pf *platformfake.Platform) Options {
	return Options{
		Repo: repo, Remote: "origin", Base: "main", Identity: git.Identity{Name: "pinup", Email: "pinup@example.invalid"},
		Platform: pf, Labels: []string{"renovate"}, Footer: "by pinup", Now: now,
	}
}

func TestCreatesThenUpdatesTheSameMergeRequest(t *testing.T) {
	remote, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()
	p := plan(model.Branch{
		Name: "renovate/alpine-3.x", Title: "chore(deps): update alpine docker tag to v3.21",
		UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true,
	})
	outs, err := Execute(ctx, p, options(repo, pf))
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 1 || outs[0].Action != "created" || outs[0].MRIID != 1 {
		t.Fatalf("first run: %+v", outs)
	}
	if p.Branches[0].Existing == nil || p.Branches[0].Existing.MRIID != 1 {
		t.Errorf("the plan must record the merge request: %+v", p.Branches[0].Existing)
	}
	if mr := pf.MRs[0]; !mr.Automerge || mr.Labels[0] != "renovate" || !strings.Contains(mr.Description, "by pinup") || !strings.Contains(mr.Description, "`3.20` → `3.21`") {
		t.Errorf("merge request %+v", mr)
	}

	// The remote branch carries the edit.
	check := filepath.Join(filepath.Dir(repo.Dir), "check")
	mustGit(t, filepath.Dir(repo.Dir), "clone", "--quiet", "--branch", "renovate/alpine-3.x", remote, check)
	if got, _ := os.ReadFile(filepath.Join(check, "Containerfile")); string(got) != "FROM alpine:3.21\nFROM golang:1.26\n" {
		t.Errorf("remote branch content %q", got)
	}

	// Second run, same plan, fresh clone: no second merge request, no
	// new commit, the request is unchanged.
	repo2, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work2"), git.CloneOptions{}, testEnv)
	repo2.Env = testEnv
	p2 := plan(p.Branches[0])
	p2.Branches[0].Existing = nil
	outs, err = Execute(ctx, p2, options(repo2, pf))
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 1 || outs[0].Action != "unchanged" || outs[0].MRIID != 1 || len(pf.MRs) != 1 {
		t.Fatalf("second run: %+v, MRs %d", outs, len(pf.MRs))
	}

	// The dashboard's rebase box: the same plan is pushed again although
	// the tree did not change, and the request reads as updated.
	repoR, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "workR"), git.CloneOptions{}, testEnv)
	repoR.Env = testEnv
	pR := plan(p.Branches[0])
	pR.Branches[0].Existing = nil
	oR := options(repoR, pf)
	oR.Rebase = map[string]bool{"renovate/alpine-3.x": true}
	outs, err = Execute(ctx, pR, oR)
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 1 || outs[0].Action != "updated" || outs[0].MRIID != 1 || len(pf.MRs) != 1 {
		t.Fatalf("rebase run: %+v, MRs %d", outs, len(pf.MRs))
	}

	// A third run with a new title updates the request in place.
	repo3, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work3"), git.CloneOptions{}, testEnv)
	repo3.Env = testEnv
	p3 := plan(p.Branches[0])
	p3.Branches[0].Title = "chore(deps): update alpine docker tag to v3.21 (retitled)"
	outs, _ = Execute(ctx, p3, options(repo3, pf))
	if outs[0].Action != "updated" || !strings.Contains(outs[0].Message, "title") || len(pf.MRs) != 1 {
		t.Errorf("third run: %+v", outs)
	}
}

// A rebased branch's automerge is armed only once the platform has seen the
// push, and for the head that was pushed. Measured on devops/gitops-repo,
// 2026-09-24: GitLab recorded a push eight seconds after it happened, pinup
// armed the old head in between, GitLab aborted it "because the source
// branch was updated", and four requests waited for hours while every run
// reported "[automerge]".
func TestAutomergeIsArmedOnThePushedHeadOnceThePlatformHasSeenIt(t *testing.T) {
	for _, tc := range []struct {
		name       string
		stale      int
		wantSleeps int
		wantWarn   bool
	}{
		// The run's own lookup of the request is the first stale read,
		// so three stale reads leave two for the wait.
		{name: "the platform catches up after three reads", stale: 3, wantSleeps: 2},
		{name: "the platform never catches up in time", stale: 100, wantSleeps: headWaits - 1, wantWarn: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote, repo := fixture(t)
			pf := &platformfake.Platform{}
			ctx := context.Background()
			branch := model.Branch{
				Name: "renovate/alpine-3.x", Title: "chore(deps): update alpine docker tag to v3.21",
				UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true,
			}
			p := plan(branch)
			if _, err := Execute(ctx, p, options(repo, pf)); err != nil {
				t.Fatal(err)
			}

			// Second run: the branch is rebuilt and pushed again, and the
			// platform keeps reporting the old head for a while.
			repo2, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work2"), git.CloneOptions{}, testEnv)
			repo2.Env = testEnv
			p2 := plan(p.Branches[0])
			p2.Branches[0].Existing = nil
			o := options(repo2, pf)
			o.Rebase = map[string]bool{branch.Name: true}
			sleeps := 0
			o.Sleep = func(time.Duration) { sleeps++ }
			pf.StaleHeads = map[string]int{branch.Name: tc.stale}
			outs, err := Execute(ctx, p2, o)
			if err != nil {
				t.Fatal(err)
			}
			if len(outs) != 1 || outs[0].Action != "updated" {
				t.Fatalf("second run: %+v", outs)
			}
			if sleeps != tc.wantSleeps {
				t.Errorf("waited %d times for the pushed head, want %d", sleeps, tc.wantSleeps)
			}
			if len(pf.Requests) != 1 || pf.Requests[0].HeadSHA == "" || pf.Requests[0].HeadSHA != outs[0].SHA {
				t.Errorf("automerge must be armed for the pushed head %q: %+v", outs[0].SHA, pf.Requests)
			}
			warned := slices.ContainsFunc(p2.Warnings, func(w model.Warning) bool { return strings.Contains(w.Msg, "has not seen the pushed head") })
			if warned != tc.wantWarn {
				t.Errorf("warning %v, want %v: %+v", warned, tc.wantWarn, p2.Warnings)
			}
		})
	}
}

// moveBase commits an unrelated file to main on the remote: the base moves
// under an open branch without touching its files.
func moveBase(t *testing.T, remote, name string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "mover")
	mustGit(t, filepath.Dir(dir), "clone", "--quiet", remote, dir)
	os.WriteFile(filepath.Join(dir, name), []byte(name+"\n"), 0o644)
	mustGit(t, dir, "add", name)
	mustGit(t, dir, "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "move "+name)
	mustGit(t, dir, "push", "--quiet", "origin", "main")
}

// A branch whose pipeline is still running is not rebuilt only because the
// base moved: each push restarts the pipeline and cancels the automerge.
// Measured on devops/gitops-repo!3246 and !3232, 2026-09-29/30: rebased by
// every run, never merged, eighteen updates held at the concurrent limit.
// rebaseWhen "conflicted" keeps an idle branch too; the other pushes stand.
func TestABusyBranchIsNotRebasedForAMovedBase(t *testing.T) {
	for _, tc := range []struct {
		name       string
		busy       bool
		conflict   bool
		rebase     bool
		newVersion string
		rebaseWhen string
		wantPushed bool
	}{
		{name: "busy, base moved: kept", busy: true},
		{name: "idle, base moved: rebased", wantPushed: true},
		{name: "busy but conflicting: rebased", busy: true, conflict: true, wantPushed: true},
		{name: "busy, the dashboard asks: rebased", busy: true, rebase: true, wantPushed: true},
		{name: "busy, the edit changed: pushed", busy: true, newVersion: "3.22", wantPushed: true},
		{name: "idle, conflicted, base moved: kept", rebaseWhen: "conflicted"},
		{name: "idle, conflicted, conflicting: rebased", rebaseWhen: "conflicted", conflict: true, wantPushed: true},
		{name: "idle, conflicted, the dashboard asks: rebased", rebaseWhen: "conflicted", rebase: true, wantPushed: true},
		{name: "idle, conflicted, the edit changed: pushed", rebaseWhen: "conflicted", newVersion: "3.22", wantPushed: true},
		{name: "idle, behind-base-branch, base moved: rebased", rebaseWhen: "behind-base-branch", wantPushed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote, repo := fixture(t)
			pf := &platformfake.Platform{}
			ctx := t.Context()
			branch := model.Branch{
				Name: "renovate/alpine-3.x", Title: "chore(deps): update alpine docker tag to v3.21",
				UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true,
			}
			p := plan(branch)
			outs, err := Execute(ctx, p, options(repo, pf))
			if err != nil || len(outs) != 1 || outs[0].Action != "created" {
				t.Fatalf("first run: %+v %v", outs, err)
			}
			first := outs[0].SHA

			moveBase(t, remote, "README")
			pf.MRs[0].PipelineBusy, pf.MRs[0].Conflict = tc.busy, tc.conflict

			repo2, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work2"), git.CloneOptions{}, testEnv)
			repo2.Env = testEnv
			p2 := plan(p.Branches[0])
			p2.Branches[0].Existing = nil
			if tc.newVersion != "" {
				p2.Branches[0].Edits = []model.Edit{edit("3.20", tc.newVersion)}
			}
			o := options(repo2, pf)
			o.RebaseWhen = tc.rebaseWhen
			if tc.rebase {
				o.Rebase = map[string]bool{branch.Name: true}
			}
			outs, err = Execute(ctx, p2, o)
			if err != nil || len(outs) != 1 {
				t.Fatalf("second run: %+v %v", outs, err)
			}
			head, _, _ := repo2.RemoteBranch(ctx, "origin", branch.Name)
			pushed := head != first
			if pushed != tc.wantPushed {
				t.Errorf("pushed %v, want %v (outcome %+v)", pushed, tc.wantPushed, outs[0])
			}
			if !tc.wantPushed && outs[0].Action != "unchanged" {
				t.Errorf("a kept branch reads as %q, want unchanged", outs[0].Action)
			}
		})
	}
}

// GitLab cancels an armed automerge on every push and cannot arm it again
// before the new head has a pipeline. A pushed request is armed with the
// same wait as a new one, not left for a run that happens not to push.
func TestAutomergeIsArmedAgainAfterAPush(t *testing.T) {
	remote, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := t.Context()
	branch := model.Branch{
		Name: "renovate/alpine-3.x", Title: "chore(deps): update alpine docker tag to v3.21",
		UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true,
	}
	p := plan(branch)
	if _, err := Execute(ctx, p, options(repo, pf)); err != nil {
		t.Fatal(err)
	}
	// The push below cancels it on GitLab; the platform arms again only on
	// the third request, once the new pipeline exists.
	pf.MRs[0].Automerge = false
	pf.ArmAfter = 3

	repo2, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work2"), git.CloneOptions{}, testEnv)
	repo2.Env = testEnv
	p2 := plan(p.Branches[0])
	p2.Branches[0].Existing = nil
	o := options(repo2, pf)
	o.Rebase = map[string]bool{branch.Name: true}
	sleeps := 0
	o.Sleep = func(time.Duration) { sleeps++ }
	outs, err := Execute(ctx, p2, o)
	if err != nil || len(outs) != 1 || outs[0].Action != "updated" {
		t.Fatalf("second run: %+v %v", outs, err)
	}
	if !pf.MRs[0].Automerge {
		t.Errorf("automerge not armed again after the push: %d requests, %d waits", len(pf.Requests), sleeps)
	}
	if sleeps != 2 {
		t.Errorf("waited %d times, want 2", sleeps)
	}
	if slices.ContainsFunc(p2.Warnings, func(w model.Warning) bool { return strings.Contains(w.Msg, "not armed again") }) {
		t.Errorf("armed in time, yet warned: %+v", p2.Warnings)
	}
}

func TestHourlyLimitHoldsWithARecord(t *testing.T) {
	_, repo := fixture(t)
	pf := &platformfake.Platform{}
	p := plan(
		model.Branch{Name: "renovate/a", Title: "a", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")}},
		model.Branch{Name: "renovate/b", Title: "b", UpdateKeys: []string{"b"}, Edits: []model.Edit{edit("1.26", "1.27")}},
	)
	o := options(repo, pf)
	o.HourlyLimit = 1
	outs, err := Execute(context.Background(), p, o)
	if err != nil {
		t.Fatal(err)
	}
	if outs[0].Action != "created" || outs[1].Action != "held" {
		t.Fatalf("outcomes %+v", outs)
	}
	held := p.Updates[1]
	if len(held.Blocks) != 1 || held.Blocks[0].Reason != model.BlockHourlyLimit || held.SuppressedBy != model.BlockHourlyLimit || held.Blocks[0].Until.IsZero() {
		t.Errorf("the held update must carry an hourlyLimit block with a thaw time: %+v", held)
	}
	if len(p.Branches[1].Edits) != 0 {
		t.Error("a held branch must carry no edits")
	}
	if len(pf.MRs) != 1 {
		t.Errorf("%d merge requests, want 1", len(pf.MRs))
	}
}

func TestAFailingBranchDoesNotStopTheOthers(t *testing.T) {
	_, repo := fixture(t)
	pf := &platformfake.Platform{CreateErr: errors.New("403 cannot create")}
	p := plan(
		model.Branch{Name: "renovate/a", Title: "a", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")}},
		model.Branch{Name: "renovate/b", Title: "b", UpdateKeys: []string{"b"}, Edits: []model.Edit{edit("1.26", "1.27")}},
	)
	outs, err := Execute(context.Background(), p, options(repo, pf))
	if err != nil {
		t.Fatal(err)
	}
	if outs[0].Action != "failed" || outs[1].Action != "failed" {
		t.Fatalf("outcomes %+v", outs)
	}
	if len(p.Warnings) != 2 || !strings.Contains(p.Warnings[0].Msg, "renovate/a") || !strings.Contains(p.Warnings[1].Msg, "403") {
		t.Errorf("each failure is a warning naming the branch: %+v", p.Warnings)
	}
	// The branch says so too: a reader of the plan must not take a
	// branch the run could not write for one nobody acted on.
	for _, b := range p.Branches {
		if b.SuppressedBy != model.BlockPublishFailed {
			t.Errorf("%s suppressedBy = %q, want %q", b.Name, b.SuppressedBy, model.BlockPublishFailed)
		}
	}
}

// A branch somebody committed to is theirs: the run neither rebuilds it
// nor touches its merge request, and says whose it is - held, not failed.
func TestABranchWithForeignCommitsIsLeftAlone(t *testing.T) {
	remote, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()
	p := plan(model.Branch{Name: "renovate/alpine-3.x", Title: "t", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")}})
	if _, err := Execute(ctx, p, options(repo, pf)); err != nil {
		t.Fatal(err)
	}
	// A person pushes a commit onto the branch.
	person := filepath.Join(filepath.Dir(repo.Dir), "person")
	mustGit(t, filepath.Dir(repo.Dir), "clone", "--quiet", "--branch", "renovate/alpine-3.x", remote, person)
	os.WriteFile(filepath.Join(person, "NOTE"), []byte("mine\n"), 0o644)
	mustGit(t, person, "add", "NOTE")
	mustGit(t, person, "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "a person's fix")
	mustGit(t, person, "push", "--quiet", "origin", "renovate/alpine-3.x")
	theirs := headOf(t, person)

	repo2, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work2"), git.CloneOptions{}, testEnv)
	repo2.Env = testEnv
	p2 := plan(p.Branches[0])
	outs, _ := Execute(ctx, p2, options(repo2, pf))
	if outs[0].Action != "held" || !strings.Contains(outs[0].Message, "fixture@example.invalid") {
		t.Fatalf("outcome %+v", outs[0])
	}
	if got, _, _ := repo2.RemoteBranch(ctx, "origin", "renovate/alpine-3.x"); got != theirs {
		t.Error("the person's branch was rewritten")
	}
}

func headOf(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// prConcurrentLimit counts what is already open: with two open and a limit
// of three, one more is created and the next is held with a record.
func TestConcurrentLimitCountsOpenRequests(t *testing.T) {
	_, repo := fixture(t)
	pf := &platformfake.Platform{MRs: []publish.MergeRequest{
		{IID: 1, State: "opened", SourceBranch: "renovate/old-1.x"},
		{IID: 2, State: "opened", SourceBranch: "renovate/old-2.x"},
		{IID: 3, State: "merged", SourceBranch: "renovate/gone-1.x"},
	}}
	p := plan(
		model.Branch{Name: "renovate/a", Title: "a", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")}},
		model.Branch{Name: "renovate/b", Title: "b", UpdateKeys: []string{"b"}, Edits: []model.Edit{edit("1.26", "1.27")}},
	)
	o := options(repo, pf)
	o.ConcurrentLimit = 3
	outs, err := Execute(context.Background(), p, o)
	if err != nil {
		t.Fatal(err)
	}
	if outs[0].Action != "created" || outs[1].Action != "held" || outs[1].Message != "concurrent limit" {
		t.Fatalf("outcomes %+v", outs)
	}
	if held := p.Updates[1]; len(held.Blocks) != 1 || held.Blocks[0].Reason != model.BlockConcurrentLimit || !strings.Contains(held.Blocks[0].Note, "3 merge requests already open") {
		t.Errorf("held update %+v", held)
	}
	// The branch carries the reason too: the shadow comparator buckets
	// on it, and a limit-held branch without one is "planned, nobody
	// opened it".
	if p.Branches[1].SuppressedBy != model.BlockConcurrentLimit || p.Branches[0].SuppressedBy != "" {
		t.Errorf("branch reasons %q / %q", p.Branches[0].SuppressedBy, p.Branches[1].SuppressedBy)
	}
}

// A branch whose schedule is open now takes the last slot before one that
// could be created at any time: its window closes, the other's does not.
// gitops-repo on 2026-12-16 held postgres (03:00-05:59) behind ten source bumps
// and the window passed.
func TestTheConcurrentLimitServesAnOpenWindowFirst(t *testing.T) {
	_, repo := fixture(t)
	pf := &platformfake.Platform{MRs: []publish.MergeRequest{
		{IID: 1, State: "opened", SourceBranch: "renovate/old-1.x"},
		{IID: 2, State: "opened", SourceBranch: "renovate/old-2.x"},
	}}
	p := plan(
		model.Branch{Name: "renovate/a", Title: "a", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")}},
		model.Branch{Name: "renovate/b", Title: "b", UpdateKeys: []string{"b"}, Edits: []model.Edit{edit("1.26", "1.27")},
			Schedule: model.Window{Expr: "* 3-5 * * *", Kind: "cron", Active: true}},
	)
	o := options(repo, pf)
	o.ConcurrentLimit = 3
	outs, err := Execute(context.Background(), p, o)
	if err != nil {
		t.Fatal(err)
	}
	if outs[0].Branch != "renovate/b" || outs[0].Action != "created" || outs[1].Branch != "renovate/a" || outs[1].Action != "held" {
		t.Fatalf("outcomes %+v", outs)
	}
	if p.Branches[0].Name != "renovate/a" || p.Branches[0].SuppressedBy != model.BlockConcurrentLimit || p.Branches[1].SuppressedBy != "" {
		t.Errorf("the plan keeps its order and records the hold on a: %+v", p.Branches)
	}
}

// A closed window and "at any time" gain nothing.
func TestOnlyAnOpenRestrictingWindowComesFirst(t *testing.T) {
	bs := []model.Branch{
		{Name: "a"},
		{Name: "b", Schedule: model.Window{Expr: "at any time", Active: true}},
		{Name: "c", Schedule: model.Window{Expr: "* 3-5 * * *", Active: false}},
		{Name: "d", Schedule: model.Window{Expr: "* 3-5 * * *", Active: true}},
	}
	if got := windowFirst(bs); !slices.Equal(got, []int{3, 0, 1, 2}) {
		t.Errorf("order %v", got)
	}
}

// A request this run opens is armed once GitLab can arm it, not four hours
// later: devops/ci-mirrors!317 (2026-09-25) was opened 15 seconds before its
// pipeline existed, the arming on creation was "not yet", and nothing
// tried again until a person merged it by hand.
func TestANewRequestIsArmedOnceThePlatformCan(t *testing.T) {
	for _, tc := range []struct {
		name       string
		armAfter   int
		wantArmed  bool
		wantSleeps int
		wantWarn   bool
	}{
		{name: "armed on the third try", armAfter: 3, wantArmed: true, wantSleeps: 3},
		{name: "never within the window", armAfter: 1000, wantSleeps: armWaits, wantWarn: true},
		{name: "armed on creation", armAfter: 0, wantArmed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, repo := fixture(t)
			pf := &platformfake.Platform{ArmAfter: tc.armAfter}
			p := plan(model.Branch{Name: "renovate/a", Title: "a", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true})
			o := options(repo, pf)
			sleeps := 0
			o.Sleep = func(time.Duration) { sleeps++ }
			outs, err := Execute(context.Background(), p, o)
			if err != nil {
				t.Fatal(err)
			}
			if outs[0].Action != "created" {
				t.Fatalf("outcome %+v", outs[0])
			}
			if pf.MRs[0].Automerge != tc.wantArmed {
				t.Errorf("armed %v, want %v", pf.MRs[0].Automerge, tc.wantArmed)
			}
			if sleeps != tc.wantSleeps {
				t.Errorf("waited %d times, want %d", sleeps, tc.wantSleeps)
			}
			warned := slices.ContainsFunc(p.Warnings, func(w model.Warning) bool { return strings.Contains(w.Msg, "automerge not armed yet") })
			if warned != tc.wantWarn {
				t.Errorf("warning %v, want %v: %+v", warned, tc.wantWarn, p.Warnings)
			}
		})
	}
}

// A request waiting for a person by design holds no slot: prConcurrentLimit
// counts only what is not labelled with prConcurrentLimitIgnoreLabels.
// Measured on gitops-repo, 2026-09-24: the k3s minor and its kubectl, both
// needs-runbook, held two of ten slots for weeks.
func TestTheConcurrentLimitIgnoresRequestsWaitingForAPerson(t *testing.T) {
	for _, tc := range []struct {
		name   string
		ignore []string
		want   string
	}{
		{name: "labels ignored", ignore: []string{"needs-runbook"}, want: "created"},
		{name: "labels counted", ignore: nil, want: "held"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, repo := fixture(t)
			pf := &platformfake.Platform{MRs: []publish.MergeRequest{
				{IID: 1, State: "opened", SourceBranch: "renovate/k3s", Labels: []string{"pinup", "needs-runbook"}},
				{IID: 2, State: "opened", SourceBranch: "renovate/kubectl", Labels: []string{"needs-runbook"}},
			}}
			p := plan(model.Branch{Name: "renovate/a", Title: "a", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")}})
			o := options(repo, pf)
			o.ConcurrentLimit = 2
			o.ConcurrentIgnoreLabels = tc.ignore
			outs, err := Execute(context.Background(), p, o)
			if err != nil {
				t.Fatal(err)
			}
			if outs[0].Action != tc.want {
				t.Errorf("outcome %+v, want %s", outs[0], tc.want)
			}
		})
	}
}

// A security fix is not held for a limit. The limits pace routine updates;
// the update that closes an advisory is the one that must not queue behind
// them.
func TestASecurityFixIsNotHeldByTheLimits(t *testing.T) {
	for _, tc := range []struct {
		name       string
		concurrent int
		hourly     int
	}{
		{name: "concurrent limit", concurrent: 1},
		{name: "hourly limit", hourly: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, repo := fixture(t)
			pf := &platformfake.Platform{MRs: []publish.MergeRequest{{IID: 1, State: "opened", SourceBranch: "renovate/old"}}}
			p := plan(
				model.Branch{Name: "renovate/routine", Title: "routine", UpdateKeys: []string{"r"}, Edits: []model.Edit{edit("1.26", "1.27")}},
				model.Branch{Name: "renovate/fix", Title: "fix", UpdateKeys: []string{"f"}, Edits: []model.Edit{edit("3.20", "3.21")}},
			)
			p.Updates[1].SecurityFix = true
			o := options(repo, pf)
			o.ConcurrentLimit, o.HourlyLimit = tc.concurrent, tc.hourly
			if tc.hourly > 0 {
				pf.MRs = nil // only the hourly count applies
			}
			outs, err := Execute(context.Background(), p, o)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, out := range outs {
				got[out.Branch] = out.Action
			}
			if got["renovate/fix"] != "created" {
				t.Errorf("the security fix was %q, want created: %+v", got["renovate/fix"], outs)
			}
			if tc.concurrent > 0 && got["renovate/routine"] != "held" {
				t.Errorf("the routine update was %q, want held by the limit: %+v", got["renovate/routine"], outs)
			}
		})
	}
}

// fakeTasks stands in for the toolchain: it writes whatever files the test
// says a task produced, so the commit and scope rules can be checked
// without composer or npm - the acceptance of P1d.6 in hermetic form.
type fakeTasks struct {
	writes  map[string]string // path relative to the checkout -> content
	missing string
	fail    error // returned by Run, after the writes
	ran     int
}

func (f *fakeTasks) Available(tasks []model.Task) error {
	for _, t := range tasks {
		if t.Command[0] == f.missing {
			return fmt.Errorf("the %s toolchain is not on PATH", f.missing)
		}
	}
	return nil
}

func (f *fakeTasks) Run(_ context.Context, root string, t model.Task) error {
	f.ran++
	for p, c := range f.writes {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(c), 0o644); err != nil {
			return err
		}
	}
	return f.fail
}

// A manifest edit with a lock refresh task lands as one commit carrying
// both files; a task that writes outside its scope has everything it did
// discarded and the branch fails naming the path; a missing toolchain
// fails the branch before anything runs.
func TestATaskCommitsItsLockWithTheEditOrNothing(t *testing.T) {
	remote, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()
	lock := model.Task{Kind: model.TaskLockRefresh, Manager: "composer", Command: []string{"composer", "update", "alpine"},
		ExecutionMode: model.ExecBranch, FileFilters: []string{"composer.lock"}, AllowedBy: -1}
	branch := func() model.Branch {
		return model.Branch{
			Name: "renovate/alpine-3.x", Title: "chore(deps): update alpine to v3.21",
			UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}, Tasks: []model.Task{lock},
		}
	}

	tasks := &fakeTasks{writes: map[string]string{"composer.lock": "{\"refreshed\": true}\n"}}
	o := options(repo, pf)
	o.Tasks = tasks
	outs, err := Execute(ctx, plan(branch()), o)
	if err != nil {
		t.Fatal(err)
	}
	if outs[0].Action != "created" || tasks.ran != 1 {
		t.Fatalf("with a lock refresh: %+v, ran %d", outs, tasks.ran)
	}
	check := filepath.Join(filepath.Dir(repo.Dir), "check")
	mustGit(t, filepath.Dir(repo.Dir), "clone", "--quiet", "--branch", "renovate/alpine-3.x", remote, check)
	if got, _ := os.ReadFile(filepath.Join(check, "composer.lock")); string(got) != "{\"refreshed\": true}\n" {
		t.Errorf("the lock the task wrote is not on the branch: %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(check, "Containerfile")); !strings.Contains(string(got), "3.21") {
		t.Errorf("the edit is not on the branch: %q", got)
	}
	cmd := exec.Command("git", "-C", check, "rev-list", "--count", "origin/main..HEAD")
	cmd.Env = append(os.Environ(), testEnv...)
	if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) != "1" {
		t.Errorf("edit and lock must be one commit, got %q %v", out, err)
	}

	// Out of scope: vendor/ is not composer.lock.
	repo2, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work2"), git.CloneOptions{}, testEnv)
	repo2.Env = testEnv
	bad := &fakeTasks{writes: map[string]string{"composer.lock": "x", "vendor.php": "<?php"}}
	o2 := options(repo2, pf)
	o2.Tasks = bad
	b2 := branch()
	b2.Name, b2.UpdateKeys = "renovate/golang-1.x", []string{"Containerfile|golang|1.26"}
	b2.Edits = []model.Edit{edit("1.26", "1.27")}
	outs, _ = Execute(ctx, plan(b2), o2)
	if outs[0].Action != "failed" || !strings.Contains(outs[0].Message, "vendor.php") {
		t.Errorf("out of scope: %+v", outs)
	}
	if st, _ := repo2.Status(ctx); st != "" {
		t.Errorf("the refused result was not discarded: %q", st)
	}
	if len(pf.MRs) != 1 {
		t.Errorf("a failed branch opened a merge request: %d", len(pf.MRs))
	}

	// No toolchain: nothing runs, the branch fails naming the tool.
	repo3, _ := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), "work3"), git.CloneOptions{}, testEnv)
	repo3.Env = testEnv
	none := &fakeTasks{missing: "composer"}
	o3 := options(repo3, pf)
	o3.Tasks = none
	outs, _ = Execute(ctx, plan(b2), o3)
	if outs[0].Action != "failed" || !strings.Contains(outs[0].Message, "composer toolchain") || none.ran != 0 {
		t.Errorf("missing toolchain: %+v, ran %d", outs, none.ran)
	}
}

func TestALockRefreshThatChangesNothingIsHeldWithItsReason(t *testing.T) {
	remote, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()
	lock := model.Task{Kind: model.TaskLockRefresh, Manager: "composer", Command: []string{"composer", "update", "--lock"},
		ExecutionMode: model.ExecBranch, FileFilters: []string{"composer.lock"}, AllowedBy: -1}
	// A maintenance branch: tasks only, no edits.
	b := model.Branch{Name: "renovate/lock-file-maintenance", Title: "chore(deps): lock file maintenance", Tasks: []model.Task{lock}}

	tasks := &fakeTasks{writes: map[string]string{}}
	o := options(repo, pf)
	o.Tasks = tasks
	p := plan(b)
	outs, err := Execute(ctx, p, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 1 || outs[0].Action != "unchanged" || tasks.ran != 1 {
		t.Fatalf("outcomes %+v, ran %d", outs, tasks.ran)
	}
	if len(pf.MRs) != 0 {
		t.Errorf("a refresh that changed nothing opened %d merge requests", len(pf.MRs))
	}
	// The plan says why nothing was opened - the comparator and the
	// dashboard read the branch's reason, and a branch without one reads
	// as planned and never delivered.
	if p.Branches[0].SuppressedBy != model.BlockNothingToRefresh {
		t.Errorf("branch suppressedBy = %q, want %q", p.Branches[0].SuppressedBy, model.BlockNothingToRefresh)
	}
	cmd := exec.Command("git", "ls-remote", "--heads", remote, "renovate/lock-file-maintenance")
	cmd.Env = append(os.Environ(), testEnv...)
	if out, _ := cmd.Output(); len(strings.TrimSpace(string(out))) != 0 {
		t.Errorf("a branch was pushed for nothing: %q", out)
	}
}

// A request whose branch the plan no longer names is closed as autoclosed
// and its branch deleted; one somebody committed to is theirs and stays;
// one the plan still names - held or not - stays whatever its state. A
// narrowed run (one package, one released dependency) prunes nothing.
func TestARequestNoLongerPlannedIsAutoclosed(t *testing.T) {
	remote, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()

	// Two branches on the remote with open requests: one the plan still
	// names, one it does not; and a third with a foreign commit.
	first := plan(
		model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}},
		model.Branch{Name: "renovate/golang-1.x", Title: "b", UpdateKeys: []string{"Containerfile|golang|1.26"}, Edits: []model.Edit{edit("1.26", "1.27")}},
	)
	if _, err := Execute(ctx, first, options(repo, pf)); err != nil {
		t.Fatal(err)
	}
	if len(pf.MRs) != 2 {
		t.Fatalf("two requests expected, %d", len(pf.MRs))
	}
	// Somebody else's branch under the prefix, with their commit.
	seed := filepath.Join(filepath.Dir(repo.Dir), "theirs")
	mustGit(t, filepath.Dir(repo.Dir), "clone", "--quiet", remote, seed)
	mustGit(t, seed, "checkout", "--quiet", "-b", "renovate/theirs")
	os.WriteFile(filepath.Join(seed, "NOTE"), []byte("x"), 0o644)
	mustGit(t, seed, "add", "NOTE")
	mustGit(t, seed, "-c", "user.name=Someone", "-c", "user.email=someone@example.invalid", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "theirs")
	mustGit(t, seed, "push", "--quiet", remote, "renovate/theirs")
	pf.MRs = append(pf.MRs, publish.MergeRequest{IID: 99, State: "opened", SourceBranch: "renovate/theirs", Title: "theirs"})

	// The next plan names alpine only: golang's value reached the base
	// another way. Held or not, named is named.
	second := plan(model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}})
	o := options(repo, pf)
	o.Prune = true
	outs, err := Execute(ctx, second, o)
	if err != nil {
		t.Fatal(err)
	}
	var closed []string
	for _, out := range outs {
		if out.Action == "autoclosed" {
			closed = append(closed, out.Branch)
		}
	}
	if !slices.Equal(closed, []string{"renovate/golang-1.x"}) {
		t.Errorf("autoclosed = %v, want golang only", closed)
	}
	for _, m := range pf.MRs {
		switch m.SourceBranch {
		case "renovate/golang-1.x":
			if m.State != "closed" || !strings.HasSuffix(m.Title, " - autoclosed") {
				t.Errorf("golang: %+v", m)
			}
		case "renovate/alpine-3.x", "renovate/theirs":
			if m.State != "opened" {
				t.Errorf("%s must stay open: %+v", m.SourceBranch, m)
			}
		}
	}
	cmd := exec.Command("git", "ls-remote", "--heads", remote)
	cmd.Env = append(os.Environ(), testEnv...)
	heads, _ := cmd.Output()
	if strings.Contains(string(heads), "renovate/golang-1.x") {
		t.Error("the autoclosed branch must be deleted")
	}
	if !strings.Contains(string(heads), "renovate/theirs") || !strings.Contains(string(heads), "renovate/alpine-3.x") {
		t.Errorf("the other branches stay: %s", heads)
	}
	warned := false
	for _, w := range second.Warnings {
		if strings.Contains(w.Msg, "renovate/theirs") && strings.Contains(w.Msg, "left to them") {
			warned = true
		}
	}
	if !warned {
		t.Errorf("a foreign branch is left with a warning: %+v", second.Warnings)
	}

	// Without Prune nothing is closed, whatever the plan names.
	pf.MRs[1].State = "opened"
	third := plan(model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}})
	outs, _ = Execute(ctx, third, options(repo, pf))
	for _, out := range outs {
		if out.Action == "autoclosed" {
			t.Errorf("a narrowed run pruned %s", out.Branch)
		}
	}
}

// A branch the plan still names, but that the configuration has settled
// against, goes like one the plan dropped: its request proposes what the
// configuration now refuses (yasrt/cli!46, pinup/pinup!16 - component pins
// retired by `enabled: false`, open for days). A branch that is only
// waiting - here for its schedule - keeps its request.
func TestARequestTheConfigurationSettledAgainstIsAutoclosed(t *testing.T) {
	_, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()
	alpine := model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}}
	golang := model.Branch{Name: "renovate/ci-components", Title: "b", UpdateKeys: []string{"Containerfile|golang|1.26"}, Edits: []model.Edit{edit("1.26", "1.27")}}
	if _, err := Execute(ctx, plan(alpine, golang), options(repo, pf)); err != nil {
		t.Fatal(err)
	}
	if len(pf.MRs) != 2 {
		t.Fatalf("two requests expected, %d", len(pf.MRs))
	}

	alpine.SuppressedBy, golang.SuppressedBy = model.BlockSchedule, model.BlockDisabled
	o := options(repo, pf)
	o.Prune = true
	outs, err := Execute(ctx, plan(alpine, golang), o)
	if err != nil {
		t.Fatal(err)
	}
	var closed []Outcome
	for _, out := range outs {
		if out.Action == "autoclosed" {
			closed = append(closed, out)
		}
	}
	if len(closed) != 1 || closed[0].Branch != "renovate/ci-components" || !strings.Contains(closed[0].Message, "disabled") {
		t.Errorf("autoclosed = %+v, want the disabled branch only, saying why", closed)
	}
	for _, m := range pf.MRs {
		if m.SourceBranch == "renovate/alpine-3.x" && m.State != "opened" {
			t.Errorf("a branch waiting for its schedule lost its request: %+v", m)
		}
	}
}

func TestARequestClosedByHandIsNotReopened(t *testing.T) {
	_, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()
	branch := model.Branch{
		Name: "renovate/alpine-3.x", Title: "chore(deps): update alpine docker tag to v3.21",
		UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true,
	}
	if _, err := Execute(ctx, plan(branch), options(repo, pf)); err != nil {
		t.Fatal(err)
	}
	if len(pf.MRs) != 1 || pf.MRs[0].State != "opened" {
		t.Fatalf("first run: %+v", pf.MRs)
	}
	// A person closes it: this bump is not wanted.
	pf.MRs[0].State = "closed"
	pf.Calls = nil

	// The same plan again: nothing is pushed, nothing is opened, and the
	// plan says which request answered the question.
	p2 := plan(branch)
	outs, err := Execute(ctx, p2, options(repo, pf))
	if err != nil {
		t.Fatal(err)
	}
	if len(pf.MRs) != 1 {
		t.Fatalf("the closed request must not come back: %+v", pf.MRs)
	}
	if len(outs) != 1 || outs[0].Action != "held" || outs[0].MRIID != 1 {
		t.Errorf("outcome %+v", outs)
	}
	if b := p2.Updates[0].Blocks; len(b) != 1 || b[0].Reason != model.BlockClosedByHand || !strings.Contains(b[0].Note, "!1") {
		t.Errorf("blocks %+v", b)
	}
	for _, c := range pf.Calls {
		if strings.HasPrefix(c, "Create ") {
			t.Errorf("must not create: %v", pf.Calls)
		}
	}

	// A changed update is a new question: the version moved on, and the
	// branch opens again.
	moved := branch
	moved.Title = "chore(deps): update alpine docker tag to v3.22"
	moved.Edits = []model.Edit{edit("3.20", "3.22")}
	p3 := plan(moved)
	outs, err = Execute(ctx, p3, options(repo, pf))
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 1 || outs[0].Action != "created" || len(pf.MRs) != 2 || pf.MRs[1].State != "opened" {
		t.Errorf("a changed update must open: %+v / %+v", outs, pf.MRs)
	}

	// A request the run closed itself is not a person's answer.
	pf.MRs[1].State = "closed"
	pf.MRs[1].Title += " - autoclosed"
	outs, err = Execute(ctx, plan(moved), options(repo, pf))
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 1 || outs[0].Action != "created" || len(pf.MRs) != 3 {
		t.Errorf("after autoclose the branch opens again: %+v / %+v", outs, pf.MRs)
	}
}

func TestBothPrefixesAreCountedAndPrunedDuringARename(t *testing.T) {
	remote, repo := fixture(t)
	pf := &platformfake.Platform{}
	ctx := context.Background()
	// Two branches opened under the old name, one under the new; then a
	// plan that names only the new one and one of the old.
	first := plan(
		model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}},
		model.Branch{Name: "renovate/golang-1.x", Title: "b", UpdateKeys: []string{"Containerfile|golang|1.26"}, Edits: []model.Edit{edit("1.26", "1.27")}},
	)
	if _, err := Execute(ctx, first, options(repo, pf)); err != nil {
		t.Fatal(err)
	}
	pf.MRs = append(pf.MRs, publish.MergeRequest{IID: 50, State: "opened", SourceBranch: "someone/else"})

	second := plan(model.Branch{Name: "renovate/alpine-3.x", Title: "a", UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")}})
	second.Branching = model.Branching{Prefix: "pinup/", PrefixOld: "renovate/"}
	o := options(repo, pf)
	o.Prune = true
	o.ConcurrentLimit = 2 // the two old ones fill it; a human's branch does not count
	outs, err := Execute(ctx, second, o)
	if err != nil {
		t.Fatal(err)
	}
	var autoclosed []string
	for _, out := range outs {
		if out.Action == "autoclosed" {
			autoclosed = append(autoclosed, out.Branch)
		}
	}
	if !slices.Equal(autoclosed, []string{"renovate/golang-1.x"}) {
		t.Errorf("pruned under the old prefix: %v", autoclosed)
	}
	// A third plan under the new prefix alone is held by the limit the
	// old requests still fill.
	third := plan(model.Branch{Name: "pinup/node-24.x", Title: "c", UpdateKeys: []string{"Containerfile|node|22"}, Edits: []model.Edit{edit("1.26", "1.27")}})
	third.Branching = second.Branching
	o.Prune = false
	o.ConcurrentLimit = 1 // the old request that is still open fills it
	outs, err = Execute(ctx, third, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 1 || outs[0].Action != "held" || !strings.Contains(third.Updates[0].Blocks[0].Note, "1 merge requests already open") {
		t.Errorf("count under both prefixes after the prune: %+v / %+v", outs, third.Updates[0].Blocks)
	}
	_ = remote
}
