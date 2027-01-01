// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ohartwig/pinup/glob"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

// The automerge marker is the last line of a description whose request
// wants automerge: a hidden HTML comment, written by the run and read by
// ArmWatch. "direct" records automergeDirect - a request GitLab calls
// mergeable at once is merged rather than left armed. A request whose
// merge waits for a window carries it: "tz=<zone>" and, last,
// "schedule=<expr>" with several expressions joined by " | ", so the watch
// judges the window without the configuration:
//
//	<!-- pinup:automerge direct tz=Europe/Berlin schedule=* 3-5 * * * -->
//
// A request whose merge waits a fixed time after it opened
// (model.Branch.MergeDelay) carries "delay=<Go duration>" after "direct"
// and before any window; the watch counts it from the request's creation:
//
//	<!-- pinup:automerge direct delay=2h0m0s -->
//
// Only the last non-empty line counts, and the description's own text is
// neutralised before the marker is added: release notes and a
// configuration's body are foreign text, and a line in them that read like
// the marker must not arm a request that was never meant to merge on its
// own (a major held for review). A line that starts like the marker and
// carries anything else is no marker: a request is never merged on a
// reading the watch is unsure of. A pinup before the window was recorded
// reads a windowed marker as no marker and leaves the request alone, and
// one before the delay a delayed marker the same way.
const (
	markerPrefix    = "<!-- pinup:automerge"
	markerSuffix    = "-->"
	automergeMarker = markerPrefix + " " + markerSuffix
	directMarker    = markerPrefix + " direct " + markerSuffix
	windowSep       = " | "
)

// withAutomergeMarker appends the marker when the request wants automerge
// and removes any look-alike from the text before it. Without automerge
// the description carries no marker at all.
func withAutomergeMarker(description string, automerge, direct bool, window model.Window, delay time.Duration) string {
	description = strings.ReplaceAll(description, markerPrefix, "<!-- pinup-quoted:automerge")
	if !automerge {
		return description
	}
	var marker strings.Builder
	marker.WriteString(markerPrefix)
	if direct {
		marker.WriteString(" direct")
	}
	if delay > 0 {
		fmt.Fprintf(&marker, " delay=%s", delay)
	}
	if len(window.Raw) > 0 {
		fmt.Fprintf(&marker, " tz=%s schedule=%s", cmp.Or(window.Timezone, "UTC"), strings.Join(window.Raw, windowSep))
	}
	marker.WriteString(" " + markerSuffix)
	return strings.TrimRight(description, "\n") + "\n\n" + marker.String() + "\n"
}

// automergeWanted reads the marker: whether the description's last
// non-empty line is one, whether it asks for a direct merge, and the
// window the merge waits for (no Raw: none).
func automergeWanted(description string) (wanted, direct bool, window model.Window) {
	m, ok := readMarker(description)
	return ok, m.direct, m.window
}

// marker is what an automerge marker says.
type marker struct {
	direct bool
	window model.Window
	// delay is the wait after the request opened; zero is none.
	delay time.Duration
}

// readMarker reads the marker off the description's last non-empty line;
// false when there is none or it says anything it cannot read.
func readMarker(description string) (m marker, ok bool) {
	trimmed := strings.TrimSpace(description)
	_, last, found := strings.CutLast(trimmed, "\n")
	if !found {
		last = trimmed
	}
	body, ok := strings.CutPrefix(strings.TrimSpace(last), markerPrefix)
	if !ok {
		return marker{}, false
	}
	body, ok = strings.CutSuffix(body, markerSuffix)
	if !ok || (body != "" && body[0] != ' ') {
		return marker{}, false
	}
	body = strings.TrimSpace(body)
	if rest, ok := cutWord(body, "direct"); ok {
		m.direct, body = true, rest
	}
	if rest, ok := strings.CutPrefix(body, "delay="); ok {
		value, after, _ := strings.Cut(rest, " ")
		d, err := time.ParseDuration(value)
		if err != nil || d <= 0 {
			return marker{}, false
		}
		m.delay, body = d, strings.TrimSpace(after)
	}
	if rest, ok := strings.CutPrefix(body, "tz="); ok {
		tz, after, _ := strings.Cut(rest, " ")
		m.window.Timezone, body = tz, strings.TrimSpace(after)
		exprs, ok := strings.CutPrefix(body, "schedule=")
		if !ok || tz == "" {
			return marker{}, false
		}
		for e := range strings.SplitSeq(exprs, windowSep) {
			if e = strings.TrimSpace(e); e != "" {
				m.window.Raw = append(m.window.Raw, e)
			}
		}
		if len(m.window.Raw) == 0 {
			return marker{}, false
		}
		body = ""
	}
	if body != "" {
		return marker{}, false
	}
	return m, true
}

// cutWord cuts word off the front of s when it is a whole word.
func cutWord(s, word string) (string, bool) {
	rest, ok := strings.CutPrefix(s, word)
	if !ok || (rest != "" && rest[0] != ' ') {
		return s, false
	}
	return strings.TrimSpace(rest), true
}

// ArmWatchOptions is what one pass of the arm watch needs.
type ArmWatchOptions struct {
	// Label is the label every request of the bot carries ("pinup").
	Label string
	// Only restricts the watch to projects the runner acts on; nil is
	// every project the listing returns.
	Only *glob.Set
	// AuthorEmail is the bot's commit identity. A request with a commit by
	// anyone else was taken over by a person and is theirs. It is what the
	// pusher wrote, not proof: the request's author, its branch and the
	// commits' signatures are (BranchPrefix, AllowUnsignedCommits).
	AuthorEmail string
	// BranchPrefix is the bot's branchPrefix ("pinup/"). A request from any
	// other source branch is not the bot's and is refused; empty refuses
	// every request, since no branch can be told to be the bot's.
	BranchPrefix string
	// AllowUnsignedCommits turns off the check that every commit of a
	// request carries a signature the platform verified as one of the
	// bot's own keys. Off by default: the bot signs every commit (GPG).
	AllowUnsignedCommits bool
	// Now reads the clock for a request whose merge waits for a window;
	// nil leaves every such request alone, since no window can be judged.
	Now func() time.Time
}

// ArmResult is what the watch did with one request.
type ArmResult struct {
	Project string
	IID     int
	// Action: "armed", "merged", "refused", "not-yet", "deferred",
	// "disarmed", "skipped", "failed". "deferred" is a request outside its
	// merge window; "disarmed" one whose arm the watch took back because
	// the window had closed.
	Action string
	Reason string
}

func (r ArmResult) String() string {
	s := fmt.Sprintf("%s!%d %s", r.Project, r.IID, r.Action)
	if r.Reason != "" {
		s += ": " + r.Reason
	}
	return s
}

// ArmWatch arms automerge on the bot's open requests that want it and are
// not armed. A run pushes and waits a minute for GitLab to create the
// pipeline it cannot arm without; when the pipeline comes later - six
// minutes and more, measured on development/moselwal/moselwal-websites!1119
// on 2026-10-22 - the request stays green and unarmed until a run that
// happens not to push. The push-triggered run does not come for a merge of
// the bot's own, and the four-hourly scan often pushes again (a moved lock
// file) and loses the same race. This pass needs no clone and no plan: the
// description says what the run decided (the marker), the platform says
// whether the moment has come.
//
// The label, the marker and a commit's author email are all text a
// Developer of the project can write. What makes a request the bot's is
// what the platform records and a person cannot forge: the account that
// opened it (the token's own, read once per pass), a source branch under
// the bot's prefix, and every commit signed by one of the bot's own keys
// as the platform verified it. A request that fails any of them is
// refused and never armed or merged; an arm already on it is taken back.
//
// It is idempotent - a request already armed, or not ready, is left as it
// is - and every request it reads costs at most six calls plus one per
// commit, in order of what rules the most out first; the pass adds the
// three that read the bot's identity.
func ArmWatch(ctx context.Context, w publish.ArmWatcher, o ArmWatchOptions) ([]ArmResult, error) {
	open, err := w.OpenLabelled(ctx, o.Label)
	if err != nil {
		return nil, err
	}
	bot, err := w.Self(ctx)
	if err != nil {
		return nil, fmt.Errorf("the bot's own identity: %w", err)
	}
	var out []ArmResult
	for _, mr := range open {
		if mr.Project == "" || (o.Only != nil && !o.Only.Match(mr.Project)) {
			continue
		}
		out = append(out, armOne(ctx, w, o, bot, mr))
	}
	return out, nil
}

// notTheBots says why the listing alone shows a request is not the bot's:
// opened by another account, or from a branch outside the bot's prefix.
// Empty when both hold. An identity or prefix the watch does not know
// refuses, never accepts.
func notTheBots(o ArmWatchOptions, bot publish.Identity, mr publish.MergeRequest) string {
	switch {
	case bot.UserID == 0:
		return "the bot's own user is unknown, so no request can be told to be the bot's"
	case mr.AuthorID != bot.UserID:
		return fmt.Sprintf("opened by %s (user %d), not by the bot %s (user %d)", cmp.Or(mr.AuthorUsername, "an unknown user"), mr.AuthorID, bot.Username, bot.UserID)
	case o.BranchPrefix == "":
		return "the bot's branch prefix is unknown, so no branch can be told to be the bot's"
	case !strings.HasPrefix(mr.SourceBranch, o.BranchPrefix):
		return fmt.Sprintf("source branch %q is not under the bot's prefix %q", mr.SourceBranch, o.BranchPrefix)
	}
	return ""
}

// notBotSigned says which commit is not signed by one of the bot's keys as
// the platform verified it; empty when every commit is.
func notBotSigned(sigs []publish.CommitSignature, bot publish.Identity) string {
	if len(sigs) == 0 {
		return "no commit signatures read"
	}
	for _, s := range sigs {
		var keys []int
		switch s.Type {
		case "PGP":
			keys = bot.GPGKeyIDs
		case "SSH":
			keys = bot.SSHKeyIDs
		}
		switch {
		case s.Status != "verified":
			return fmt.Sprintf("commit %s is %s, not verified-signed by the bot", short(s.SHA), cmp.Or(s.Status, "of unknown signature"))
		case s.KeyID == 0 || !slices.Contains(keys, s.KeyID):
			return fmt.Sprintf("commit %s is signed (%s) with key %d, which is not one of the bot's", short(s.SHA), cmp.Or(s.Type, "unknown type"), s.KeyID)
		}
	}
	return ""
}

func armOne(ctx context.Context, w publish.ArmWatcher, o ArmWatchOptions, bot publish.Identity, mr publish.MergeRequest) ArmResult {
	res := ArmResult{Project: mr.Project, IID: mr.IID, Action: "skipped"}
	skip := func(why string) ArmResult { res.Reason = why; return res }
	refuse := func(why string) ArmResult {
		res.Action, res.Reason = "refused", "not the bot's request: "+why
		if mr.Automerge {
			return disarm(ctx, w, mr, res, "not the bot's request")
		}
		return res
	}
	m, wanted := readMarker(mr.Description)
	direct, window := m.direct, m.window
	windowed := len(window.Raw) > 0
	if !wanted {
		return skip("no automerge marker")
	}
	// Judged before anything else, from the listing alone: a request that
	// is not the bot's is neither armed nor merged, nor left armed.
	if why := notTheBots(o, bot, mr); why != "" {
		return refuse(why)
	}
	if m.delay > 0 {
		// Judged first, like the window: before the delay has passed the
		// request is neither merged nor left armed - an arm would merge it
		// on the first green pipeline. A request whose creation time the
		// platform did not give is left alone.
		if o.Now == nil {
			return skip("waits for a merge delay and the watch has no clock")
		}
		if mr.CreatedAt.IsZero() {
			return skip("waits for a merge delay and the platform gave no creation time")
		}
		if notBefore := delayFrom(mr.CreatedAt, m.delay); o.Now().Before(notBefore) {
			res.Action, res.Reason = "deferred", delayDeferral(m.delay, notBefore)
			if mr.Automerge {
				return disarm(ctx, w, mr, res, "the merge delay has not passed")
			}
			return res
		}
	}
	if windowed {
		// Judged first and on every pass: outside the window nothing
		// else about the request matters, and an arm left on it from
		// inside the window must not merge it now.
		if o.Now == nil {
			return skip("waits for a merge window and the watch has no clock")
		}
		open, next, err := windowOpen(window, o.Now())
		switch {
		case err != nil:
			res.Action, res.Reason = "failed", "merge window: "+err.Error()
			return res
		case !open:
			res.Action, res.Reason = "deferred", deferral(window, next)
			if mr.Automerge {
				return disarm(ctx, w, mr, res, "the merge window closed")
			}
			return res
		case mr.Automerge:
			// Armed inside the window - by an older pinup, or a run
			// without the watch - the arm could outlast it. Taken back;
			// the watch merges the request itself once it is green.
			if after := disarm(ctx, w, mr, res, "an arm can outlast the merge window"); after.Action != "disarmed" {
				return after
			}
		}
	}
	switch {
	case mr.Automerge && !windowed:
		return skip("already armed")
	case mr.Draft:
		return skip("draft")
	case mr.Conflict:
		return skip("conflicted; the next run rebases it")
	case mr.SHA == "":
		return skip("no head recorded")
	}
	status, pipelineSHA, err := w.HeadPipeline(ctx, mr.Project, mr.IID)
	switch {
	case err != nil:
		res.Action, res.Reason = "failed", "head pipeline: "+err.Error()
		return res
	case status == "":
		return skip("no pipeline yet")
	case pipelineSHA != mr.SHA:
		return skip(fmt.Sprintf("the pipeline is for %s, not the head %s yet", short(pipelineSHA), short(mr.SHA)))
	case status == "failed" || status == "canceled" || status == "canceling":
		return skip("pipeline " + status)
	case windowed && status != "success":
		return skip("pipeline " + status + "; a request with a merge window is merged once its pipeline has succeeded, never armed")
	}
	authors, err := w.CommitAuthors(ctx, mr.Project, mr.IID)
	if err != nil {
		res.Action, res.Reason = "failed", "commits: "+err.Error()
		return res
	}
	if len(authors) == 0 {
		return skip("no commits")
	}
	for _, a := range authors {
		if !strings.EqualFold(a, o.AuthorEmail) {
			return skip("carries a commit by " + a + "; left to them")
		}
	}
	// The author email is what the pusher wrote; the signature is what
	// only the bot's key makes. A request already armed was left above:
	// its arm is bound to the head it was armed for, and a push on top of
	// it makes GitLab abort the arm, so the next pass judges the new head
	// here.
	if !o.AllowUnsignedCommits {
		sigs, err := w.CommitSignatures(ctx, mr.Project, mr.IID)
		if err != nil {
			res.Action, res.Reason = "failed", "signatures: "+err.Error()
			return res
		}
		if why := notBotSigned(sigs, bot); why != "" {
			return refuse(why)
		}
	}
	people, err := w.AutomergeCanceledBy(ctx, mr.Project, mr.IID)
	if err != nil {
		res.Action, res.Reason = "failed", "notes: "+err.Error()
		return res
	}
	if len(people) > 0 {
		return skip("automerge canceled by " + strings.Join(people, ", "))
	}
	if windowed {
		after, err := w.MergeNow(ctx, mr.Project, mr.IID, mr.SHA)
		switch {
		case err != nil:
			res.Action, res.Reason = "failed", "merge: "+err.Error()
		case after.State == "merged":
			res.Action, res.Reason = "merged", fmt.Sprintf("pipeline %s, inside the merge window %q (%s)", status, strings.Join(window.Raw, "; "), window.Timezone)
		case after.AutomergeRefused != "":
			res.Action, res.Reason = "refused", after.AutomergeRefused
		default:
			res.Action, res.Reason = "not-yet", "GitLab did not call it mergeable yet (pipeline "+status+")"
		}
		return res
	}
	after, err := w.ArmAutomerge(ctx, mr.Project, mr.IID, mr.SHA, direct)
	switch {
	case err != nil:
		res.Action, res.Reason = "failed", "arm: "+err.Error()
	case after.State == "merged":
		res.Action, res.Reason = "merged", "pipeline "+status
	case after.Automerge:
		mode := "merge when the pipeline succeeds"
		if direct {
			mode += ", direct"
		}
		res.Action, res.Reason = "armed", mode+", pipeline "+status
	case after.AutomergeRefused != "":
		res.Action, res.Reason = "refused", after.AutomergeRefused
	default:
		res.Action, res.Reason = "not-yet", "GitLab did not arm it yet (pipeline "+status+")"
	}
	return res
}

// disarm takes back the arm on a request whose merge waits for a window.
// An arm somebody else set is theirs and stays (the platform says so in
// AutomergeRefused); the request is reported as skipped then.
func disarm(ctx context.Context, w publish.ArmWatcher, mr publish.MergeRequest, res ArmResult, why string) ArmResult {
	after, err := w.CancelAutomerge(ctx, mr.Project, mr.IID)
	switch {
	case err != nil:
		res.Action, res.Reason = "failed", "cancel automerge: "+err.Error()
	case after.Automerge:
		res.Action, res.Reason = "skipped", strings.TrimSpace(res.Reason+"; armed, and not taken back: "+cmp.Or(after.AutomergeRefused, "the platform kept the arm"))
	default:
		res.Action = "disarmed"
		res.Reason = strings.TrimSpace(why + "; merge-when-pipeline-succeeds taken back. " + res.Reason)
	}
	return res
}
