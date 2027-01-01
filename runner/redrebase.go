// SPDX-FileCopyrightText: 2027 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/ohartwig/pinup/publish"
)

// A security request whose pipeline failed is rebuilt on the default branch
// once the branch has moved past the request's base - at most once per
// default-branch commit. With rebaseWhen "conflicted" a request that merges
// cleanly is otherwise never rebuilt, and a retried pipeline builds the old
// commit again: four security requests on devops/rpm-packages sat red for
// two days because their branches predated the fix on main (2027-01-01).
//
// Only a request that is the bot's alone is rebuilt, judged as the arm
// watch judges it: opened by the token's own account, from a branch under
// the bot's prefix, every commit signed by one of the bot's keys as the
// platform verified it. A request red for a reason the default branch does
// not fix is rebuilt once per default-branch commit and then left: the
// commit it was rebuilt onto is recorded in its description (rebasedMarker)
// and read back by the next run.

// rebasedMarker records, in a request's description, the default-branch
// commit the request was last rebuilt onto because its pipeline failed.
const rebasedMarker = "<!-- pinup:rebased-onto "

var rebasedRE = regexp.MustCompile(`(?m)^<!-- pinup:rebased-onto ([0-9a-f]{7,64}) -->$`)

// rebasedOnto reads the commit the last such rebuild went onto; empty when
// the description records none. The last marker counts: the description's
// own text comes before it.
func rebasedOnto(description string) string {
	m := rebasedRE.FindAllStringSubmatch(description, -1)
	if len(m) == 0 {
		return ""
	}
	return m[len(m)-1][1]
}

// withRebasedMarker neutralises look-alikes in the text - release notes are
// foreign text - and appends the marker when onto is set.
func withRebasedMarker(description, onto string) string {
	description = strings.ReplaceAll(description, rebasedMarker, "<!-- pinup-quoted:rebased-onto ")
	if onto == "" {
		return description
	}
	return description + "\n\n" + rebasedMarker + onto + " -->"
}

// ancestry is what the decision reads from the checkout: the default
// branch's head as the run builds on it, and whether a base lies behind it.
type ancestry interface {
	Rev(ctx context.Context, ref string) (string, error)
	IsAncestor(ctx context.Context, a, b string) (bool, error)
}

// redRebaser decides, per request, whether a branch the run would keep is
// rebuilt because its pipeline failed and the default branch moved on. It
// reads the bot's identity once per run, on the first request that needs it.
type redRebaser struct {
	// reader is nil when the platform cannot say.
	reader  publish.RebaseReader
	repo    ancestry
	project string
	// base is the ref the run builds on, "origin/main".
	base string
	// prefixes are the bot's branch prefixes, the current one first.
	prefixes []string

	bot    *publish.Identity
	botErr error
}

// redDecision is what the rebaser decided for one request.
type redDecision struct {
	Rebase bool
	// Onto is the default-branch commit to record: the one rebuilt onto,
	// or the one an earlier rebuild recorded.
	Onto   string
	Reason string
}

// decide judges one open request of a security branch the run would keep.
// Every check that rules the request out returns before the next one is
// read; the checks cost one platform call for the state, and - only for a
// failed request behind the default branch - the bot's identity once per
// run and one call per commit for the signatures.
func (r *redRebaser) decide(ctx context.Context, mr publish.MergeRequest) redDecision {
	prior := rebasedOnto(mr.Description)
	no := func(format string, args ...any) redDecision {
		return redDecision{Onto: prior, Reason: fmt.Sprintf(format, args...)}
	}
	if r.reader == nil {
		return no("the platform cannot report the pipeline and the base")
	}
	st, err := r.reader.RebaseState(ctx, r.project, mr.IID)
	switch {
	case err != nil:
		return no("state not read: %v", err)
	case st.PipelineStatus == "":
		return no("no pipeline")
	case st.PipelineStatus != "failed":
		return no("pipeline %s, not failed", st.PipelineStatus)
	case mr.SHA != "" && st.PipelineSHA != mr.SHA:
		return no("the failed pipeline ran for %s, not the head %s", short(st.PipelineSHA), short(mr.SHA))
	case st.BaseSHA == "":
		return no("the platform gave no diff base")
	}
	main, err := r.repo.Rev(ctx, r.base)
	switch {
	case err != nil:
		return no("%s not resolved: %v", r.base, err)
	case st.BaseSHA == main:
		return no("failed on the current %s %s; a rebuild changes nothing", r.base, short(main))
	case prior == main:
		return no("already rebuilt onto %s %s and failed again; waits for the next commit there", r.base, short(main))
	}
	behind, err := r.repo.IsAncestor(ctx, st.BaseSHA, main)
	switch {
	case err != nil:
		return no("base %s not compared with %s: %v", short(st.BaseSHA), r.base, err)
	case !behind:
		return no("base %s is not behind %s %s", short(st.BaseSHA), r.base, short(main))
	}
	if r.bot == nil && r.botErr == nil {
		bot, err := r.reader.Self(ctx)
		if err != nil {
			r.botErr = err
		} else {
			r.bot = &bot
		}
	}
	if r.botErr != nil {
		return no("the bot's own identity not read: %v", r.botErr)
	}
	if why := notTheBots(ArmWatchOptions{BranchPrefix: prefixOf(mr.SourceBranch, r.prefixes)}, *r.bot, mr); why != "" {
		return no("not the bot's request: %s", why)
	}
	sigs, err := r.reader.CommitSignatures(ctx, r.project, mr.IID)
	if err != nil {
		return no("signatures not read: %v", err)
	}
	if why := notBotSigned(sigs, *r.bot); why != "" {
		return no("not the bot's commits alone: %s", why)
	}
	return redDecision{Rebase: true, Onto: main, Reason: fmt.Sprintf("pipeline failed on base %s; rebuilt onto %s %s", short(st.BaseSHA), r.base, short(main))}
}

// prefixOf is the prefix among prefixes the branch is under, or the
// current one - the first - when it is under none, so the refusal names
// it; empty only when there is no prefix at all, which refuses too.
func prefixOf(branch string, prefixes []string) string {
	for _, p := range prefixes {
		if p != "" && strings.HasPrefix(branch, p) {
			return p
		}
	}
	if len(prefixes) > 0 {
		return prefixes[0]
	}
	return ""
}
