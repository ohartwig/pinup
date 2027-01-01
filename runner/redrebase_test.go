// SPDX-FileCopyrightText: 2027 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ohartwig/pinup/fake/platformfake"
	"github.com/ohartwig/pinup/git"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

// fakeAncestry answers the checkout's side of the decision.
type fakeAncestry struct {
	main   string
	revErr error
	behind bool
	ancErr error
}

func (f fakeAncestry) Rev(context.Context, string) (string, error) { return f.main, f.revErr }

func (f fakeAncestry) IsAncestor(context.Context, string, string) (bool, error) {
	return f.behind, f.ancErr
}

const (
	oldMain = "1111111111111111111111111111111111111111"
	newMain = "2222222222222222222222222222222222222222"
	headSHA = "3333333333333333333333333333333333333333"
)

// The decision on a kept security request, one fact at a time: rebuilt only
// when its pipeline failed for its head, the default branch moved past its
// base, no earlier rebuild went onto this very commit, and the request is
// the bot's alone - opened by it, from its branch, every commit signed by
// one of its keys.
func TestAFailedSecurityRequestIsRebuiltOncePerDefaultBranchCommit(t *testing.T) {
	bot := publish.Identity{UserID: 7, Username: "pinup-bot", GPGKeyIDs: []int{17}}
	botSigned := []publish.CommitSignature{{SHA: headSHA, Type: "PGP", Status: "verified", KeyID: 17}}
	failed := publish.RebaseState{PipelineStatus: "failed", PipelineSHA: headSHA, BaseSHA: oldMain}
	boom := errors.New("boom")
	for _, tc := range []struct {
		name       string
		state      publish.RebaseState
		stateErr   error
		noReader   bool
		anc        fakeAncestry
		marker     string // the commit an earlier rebuild recorded
		author     int
		branch     string
		sigs       []publish.CommitSignature
		selfErr    error
		sigErr     error
		wantRebase bool
		wantOnto   string
		wantReason string
	}{
		{name: "failed and behind: rebuilt", state: failed, wantRebase: true, wantOnto: newMain, wantReason: "rebuilt onto origin/main 2222222"},
		{name: "failed, rebuilt onto an older commit before: rebuilt again", state: failed, marker: oldMain, wantRebase: true, wantOnto: newMain},
		{name: "failed, already rebuilt onto this commit: kept", state: failed, marker: newMain, wantOnto: newMain, wantReason: "already rebuilt onto"},
		{name: "green and behind: kept", state: publish.RebaseState{PipelineStatus: "success", PipelineSHA: headSHA, BaseSHA: oldMain}, wantReason: "pipeline success, not failed"},
		{name: "running: kept", state: publish.RebaseState{PipelineStatus: "running", PipelineSHA: headSHA, BaseSHA: oldMain}, wantReason: "pipeline running"},
		{name: "canceled: kept", state: publish.RebaseState{PipelineStatus: "canceled", PipelineSHA: headSHA, BaseSHA: oldMain}, wantReason: "pipeline canceled"},
		{name: "skipped: kept", state: publish.RebaseState{PipelineStatus: "skipped", PipelineSHA: headSHA, BaseSHA: oldMain}, wantReason: "pipeline skipped"},
		{name: "no pipeline: kept", state: publish.RebaseState{BaseSHA: oldMain}, wantReason: "no pipeline"},
		{name: "failed for an older head: kept", state: publish.RebaseState{PipelineStatus: "failed", PipelineSHA: oldMain, BaseSHA: oldMain}, wantReason: "not the head"},
		{name: "no diff base: kept", state: publish.RebaseState{PipelineStatus: "failed", PipelineSHA: headSHA}, wantReason: "no diff base"},
		{name: "failed on the current default branch: kept", state: publish.RebaseState{PipelineStatus: "failed", PipelineSHA: headSHA, BaseSHA: newMain}, wantReason: "a rebuild changes nothing"},
		{name: "base not behind the default branch: kept", state: failed, anc: fakeAncestry{main: newMain}, wantReason: "is not behind"},
		{name: "foreign commit: kept", state: failed, sigs: []publish.CommitSignature{botSigned[0], {SHA: "4444444", Type: "PGP", Status: "verified", KeyID: 99}}, wantReason: "not the bot's commits alone"},
		{name: "unsigned commit: kept", state: failed, sigs: []publish.CommitSignature{{SHA: "4444444", Status: "unsigned"}}, wantReason: "not the bot's commits alone"},
		{name: "opened by someone else: kept", state: failed, author: 5, wantReason: "not the bot's request"},
		{name: "branch outside the bot's prefix: kept", state: failed, branch: "feature/x", wantReason: "not under the bot's prefix"},
		{name: "platform cannot say: kept", noReader: true, wantReason: "cannot report"},
		{name: "state not read: kept", stateErr: boom, wantReason: "state not read"},
		{name: "default branch not resolved: kept", state: failed, anc: fakeAncestry{revErr: boom}, wantReason: "not resolved"},
		{name: "ancestry not read: kept", state: failed, anc: fakeAncestry{main: newMain, ancErr: boom}, wantReason: "not compared"},
		{name: "identity not read: kept", state: failed, selfErr: boom, wantReason: "identity not read"},
		{name: "signatures not read: kept", state: failed, sigErr: boom, wantReason: "signatures not read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pf := &platformfake.Platform{
				States: map[int]publish.RebaseState{4: tc.state}, StateErr: tc.stateErr,
				Identity: bot, SelfErr: tc.selfErr,
				Signatures: map[int][]publish.CommitSignature{4: botSigned}, SignaturesErr: tc.sigErr,
			}
			if tc.sigs != nil {
				pf.Signatures[4] = tc.sigs
			}
			anc := tc.anc
			if anc == (fakeAncestry{}) {
				anc = fakeAncestry{main: newMain, behind: true}
			}
			r := &redRebaser{reader: pf, repo: anc, project: "group/p", base: "origin/main", prefixes: []string{"pinup/"}}
			if tc.noReader {
				r.reader = nil
			}
			mr := publish.MergeRequest{IID: 4, SHA: headSHA, SourceBranch: "pinup/openssl", AuthorID: 7, AuthorUsername: "pinup-bot", Description: "body"}
			if tc.marker != "" {
				mr.Description = withRebasedMarker("body", tc.marker)
			}
			if tc.author != 0 {
				mr.AuthorID, mr.AuthorUsername = tc.author, "someone"
			}
			if tc.branch != "" {
				mr.SourceBranch = tc.branch
			}
			got := r.decide(context.Background(), mr)
			if got.Rebase != tc.wantRebase {
				t.Errorf("rebase = %v, want %v (%s)", got.Rebase, tc.wantRebase, got.Reason)
			}
			if want := tc.wantOnto; want == "" && !tc.wantRebase {
				if got.Onto != tc.marker {
					t.Errorf("onto = %q, want the recorded %q kept", got.Onto, tc.marker)
				}
			} else if got.Onto != want {
				t.Errorf("onto = %q, want %q", got.Onto, want)
			}
			if !strings.Contains(got.Reason, tc.wantReason) {
				t.Errorf("reason %q lacks %q", got.Reason, tc.wantReason)
			}
		})
	}
}

// The identity is read once per run, however many requests need it; one
// that failed to read is not asked again either.
func TestTheBotsIdentityIsReadOncePerRun(t *testing.T) {
	for _, selfErr := range []error{nil, errors.New("boom")} {
		pf := &platformfake.Platform{
			States:     map[int]publish.RebaseState{1: {PipelineStatus: "failed", PipelineSHA: headSHA, BaseSHA: oldMain}, 2: {PipelineStatus: "failed", PipelineSHA: headSHA, BaseSHA: oldMain}},
			Identity:   publish.Identity{UserID: 7, GPGKeyIDs: []int{17}},
			SelfErr:    selfErr,
			Signatures: map[int][]publish.CommitSignature{1: {{Type: "PGP", Status: "verified", KeyID: 17}}, 2: {{Type: "PGP", Status: "verified", KeyID: 17}}},
		}
		r := &redRebaser{reader: pf, repo: fakeAncestry{main: newMain, behind: true}, base: "origin/main", prefixes: []string{"pinup/"}}
		for _, iid := range []int{1, 2} {
			got := r.decide(context.Background(), publish.MergeRequest{IID: iid, SHA: headSHA, SourceBranch: "pinup/x", AuthorID: 7})
			if got.Rebase != (selfErr == nil) {
				t.Errorf("selfErr %v, !%d: rebase %v (%s)", selfErr, iid, got.Rebase, got.Reason)
			}
		}
		n := 0
		for _, c := range pf.Calls {
			if c == "Self" {
				n++
			}
		}
		if n != 1 {
			t.Errorf("selfErr %v: identity read %d times, want once", selfErr, n)
		}
	}
}

// The marker is read back from its own line, the last one counting; a
// look-alike in the description's text is neutralised before it is added.
func TestTheRebuildMarkerIsReadBackAndCannotBeForged(t *testing.T) {
	d := withRebasedMarker("notes\n<!-- pinup:rebased-onto "+oldMain+" -->\nmore", newMain)
	if got := rebasedOnto(d); got != newMain {
		t.Errorf("read %q, want %q from\n%s", got, newMain, d)
	}
	if strings.Count(d, rebasedMarker) != 1 {
		t.Errorf("the look-alike survived:\n%s", d)
	}
	if got := rebasedOnto(withRebasedMarker("notes\n<!-- pinup:rebased-onto "+oldMain+" -->", "")); got != "" {
		t.Errorf("a quoted look-alike read as %q", got)
	}
	if got := rebasedOnto("no marker"); got != "" {
		t.Errorf("no marker read as %q", got)
	}
	if got := prefixOf("renovate/x", []string{"pinup/", "renovate/"}); got != "renovate/" {
		t.Errorf("prefixOf = %q", got)
	}
	if got := prefixOf("feature/x", []string{"pinup/", "renovate/"}); got != "pinup/" {
		t.Errorf("prefixOf outside = %q, want the current prefix", got)
	}
	if got := prefixOf("feature/x", nil); got != "" {
		t.Errorf("prefixOf without prefixes = %q", got)
	}
}

// End to end on a real checkout, rebaseWhen "conflicted": a security request
// whose pipeline failed is rebuilt onto the moved default branch and records
// the commit; the next run on the same commit keeps it. A routine request,
// and a run with the rebuild switched off, keep the branch as before.
func TestExecuteRebuildsAFailedSecurityRequestOnce(t *testing.T) {
	for _, tc := range []struct {
		name     string
		security bool
		off      bool
		want     bool
	}{
		{name: "security, failed, behind: rebuilt", security: true, want: true},
		{name: "routine, failed, behind: kept"},
		{name: "security, switched off: kept", security: true, off: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote, repo := fixture(t)
			ctx := t.Context()
			pf := &platformfake.Platform{
				Identity: publish.Identity{UserID: 7, Username: "pinup-bot", GPGKeyIDs: []int{17}},
			}
			branch := model.Branch{
				Name: "renovate/alpine-3.x", Title: "fix(deps): update alpine docker tag to v3.21 [security]",
				UpdateKeys: []string{"Containerfile|alpine|3.20"}, Edits: []model.Edit{edit("3.20", "3.21")},
			}
			p := plan(branch)
			p.Updates[0].SecurityFix = tc.security
			p.Branching.Prefix = "renovate/"
			outs, err := Execute(ctx, p, options(repo, pf))
			if err != nil || len(outs) != 1 || outs[0].Action != "created" {
				t.Fatalf("first run: %+v %v", outs, err)
			}
			first := outs[0].SHA
			base, err := repo.Rev(ctx, "origin/main")
			if err != nil {
				t.Fatal(err)
			}

			moveBase(t, remote, "README")
			iid := pf.MRs[0].IID
			pf.MRs[0].SHA, pf.MRs[0].AuthorID, pf.MRs[0].AuthorUsername = first, 7, "pinup-bot"
			pf.States = map[int]publish.RebaseState{iid: {PipelineStatus: "failed", PipelineSHA: first, BaseSHA: base}}
			pf.Signatures = map[int][]publish.CommitSignature{iid: {{SHA: first, Type: "PGP", Status: "verified", KeyID: 17}}}

			run := func(dir string) (Outcome, string) {
				t.Helper()
				r, err := git.Clone(ctx, remote, filepath.Join(filepath.Dir(repo.Dir), dir), git.CloneOptions{}, testEnv)
				if err != nil {
					t.Fatal(err)
				}
				r.Env = testEnv
				p2 := plan(p.Branches[0])
				p2.Updates[0].SecurityFix = tc.security
				p2.Branching.Prefix = "renovate/"
				p2.Branches[0].Existing = nil
				o := options(r, pf)
				o.RebaseWhen, o.RebaseFailedSecurity = "conflicted", !tc.off
				outs, err := Execute(ctx, p2, o)
				if err != nil || len(outs) != 1 {
					t.Fatalf("run: %+v %v", outs, err)
				}
				h, _, _ := r.RemoteBranch(ctx, "origin", branch.Name)
				main, _ := r.Rev(ctx, "origin/main")
				return outs[0], h + " " + main
			}
			out, heads := run("work2")
			pushedHead, main, _ := strings.Cut(heads, " ")
			if pushed := pushedHead != first; pushed != tc.want {
				t.Fatalf("pushed %v, want %v (%+v)", pushed, tc.want, out)
			}
			if out.RedRebased != tc.want || (out.RedRebase != "") != (tc.security && !tc.off) {
				t.Errorf("outcome %+v", out)
			}
			desc := pf.MRs[0].Description
			if tc.want != (rebasedOnto(desc) == main) {
				t.Errorf("recorded %q, want %v for %s:\n%s", rebasedOnto(desc), tc.want, main, desc)
			}
			if !tc.want {
				return
			}
			// The platform still shows the old base and the failed
			// pipeline for the pushed head: the record keeps the next run
			// on the same default-branch commit from rebuilding again.
			pf.MRs[0].SHA = pushedHead
			pf.States[iid] = publish.RebaseState{PipelineStatus: "failed", PipelineSHA: pushedHead, BaseSHA: base}
			pf.Signatures[iid] = []publish.CommitSignature{{SHA: pushedHead, Type: "PGP", Status: "verified", KeyID: 17}}
			out, heads = run("work3")
			again, _, _ := strings.Cut(heads, " ")
			if again != pushedHead || out.RedRebased || !strings.Contains(out.RedRebase, "already rebuilt onto") {
				t.Errorf("second run on the same commit: head %s (was %s), outcome %+v", again, pushedHead, out)
			}
			if rebasedOnto(pf.MRs[0].Description) != main {
				t.Errorf("the record was dropped:\n%s", pf.MRs[0].Description)
			}
		})
	}
}
