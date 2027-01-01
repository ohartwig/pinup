// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

// Package runner executes a plan: for every branch that carries edits it
// checks out the branch, writes the edits, commits, pushes, and opens or
// updates the merge request.
//
// Layer 4. It receives the platform and the git checkout from wire and
// knows no implementation. Every step that fails is recorded on the plan
// as a warning against that branch and the run continues with the next
// one; a run fails as a whole only when nothing can be done at all.
//
// Order is the order a reviewer expects: the plan is complete before the
// first write, every write is to a branch never to the base, the push is
// leased on what the plan saw, and the merge request is touched last.
package runner

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ohartwig/pinup/apply"
	"github.com/ohartwig/pinup/git"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/planner"
	"github.com/ohartwig/pinup/publish"
)

// Options is what one execution needs beyond the plan.
type Options struct {
	Repo     *git.Repo
	Remote   string // "origin"
	Base     string // the default branch, e.g. "main"
	Identity git.Identity
	Signing  git.Signing

	Platform publish.Platform
	Project  publish.Project

	// Labels are added to every merge request on top of what the
	// configuration's labels and addLabels put on the branch. The run
	// sets none: until 2026-09-18 "renovate" was added here by name,
	// whatever the configuration said.
	Labels []string
	// Footer is appended to every merge-request description.
	Footer string
	// HourlyLimit caps the merge requests created in one run; further
	// branches are held with Reason hourlyLimit and recorded, not dropped.
	// Zero means no cap.
	HourlyLimit int
	// ConcurrentLimit caps the merge requests open at once, counting the
	// ones already open under the plan's prefixes; further new branches are held with
	// Reason concurrentLimit. Zero means no cap.
	ConcurrentLimit int
	// ConcurrentIgnoreLabels names labels whose open requests are not
	// counted against ConcurrentLimit (prConcurrentLimitIgnoreLabels).
	ConcurrentIgnoreLabels []string
	// Prune closes the open requests under the plan's prefixes whose branch the plan
	// no longer names - the value they carried reached the base by
	// another road, or the rule behind them is gone - and deletes their
	// branches. Only a full plan may say so: a run over one package or
	// one released dependency names one branch and must leave the rest.
	Prune bool
	// Tasks runs a branch's tasks - lock refreshes and postUpgradeTasks -
	// on the checkout after its edits are written. nil means a branch with
	// tasks fails rather than being pushed without them.
	Tasks TaskRunner
	// Sleep waits between retries; nil means no wait (tests).
	Sleep func(time.Duration)
	// Rebase names the branches to push again even when the rebuilt tree
	// equals what the remote holds - the dashboard's rebase and retry
	// boxes.
	Rebase map[string]bool
	// RebaseWhen "conflicted" leaves an existing request's branch alone when
	// only the base moved and it still merges cleanly, whatever its pipeline
	// is doing. Any other value rebuilds such a branch once its pipeline has
	// finished. A conflict, a changed edit or the dashboard's rebase box
	// pushes either way.
	RebaseWhen string
	// RebaseFailedSecurity rebuilds a security request the run would keep
	// (RebaseWhen "conflicted", or a busy pipeline) once its pipeline
	// failed and the default branch moved past its base - at most once per
	// default-branch commit, and only a request that is the bot's alone
	// (redrebase.go). The configuration's rebaseFailedSecurity, on unless
	// set to false. Needs a platform that is a publish.RebaseReader.
	RebaseFailedSecurity bool
	// LockedVersions reads a lock file's pinned versions by package name;
	// the runner reads a security refresh's lock back with it (unlifted).
	// wire supplies the managers' readers - the runner knows none - and
	// the task's manager picks one: a composer bump's refresh is read back
	// as composer.lock, an npm one as package-lock.json.
	LockedVersions func(manager string, lock []byte) (map[string]string, error)

	Now time.Time
	// Clock reads the time at the moment of merging, for the merge window:
	// a run's publish stage takes minutes (6m27s on devops/gitops-repo,
	// 2026-11-11), and a window judged at the plan's Now can have closed by
	// the time the request is touched. nil means Now.
	Clock func() time.Time
	// MergeWatch says that a watch outside the run merges a request whose
	// automerge waits for a merge window (the arm watch, GitLab): the run
	// then never arms merge-when-pipeline-succeeds on such a request and
	// takes back one that is armed, and the watch merges it once its
	// pipeline has succeeded inside the window. Without it the run arms
	// such a request inside the window and takes the arm back outside it.
	MergeWatch bool

	// warn records a warning on the plan Execute runs; set by Execute.
	warn func(model.Warning)
}

// Outcome is what happened to one branch.
type Outcome struct {
	Branch  string
	Action  string // "created", "updated", "unchanged", "held", "failed"
	MRIID   int
	SHA     string
	Message string
	// RedRebase is the decision on a security request the run would have
	// kept, when RebaseFailedSecurity judged it: why it was rebuilt or
	// not. RedRebased says it was rebuilt and pushed.
	RedRebase  string
	RedRebased bool
	// Foreign names the authors of the commits on a branch the run left
	// alone because they are not the bot's: Action is "held", not
	// "failed".
	Foreign []string
}

// foreignCommits is what pushBranch returns for a branch that carries
// somebody else's commits: not a failure, nothing is pushed, and Execute
// holds the branch with BlockForeignCommits.
type foreignCommits struct{ authors []string }

func (f *foreignCommits) Error() string {
	return fmt.Sprintf("branch carries commits by %s; leaving it to them", strings.Join(f.authors, ", "))
}

// Execute runs the plan's branches. It returns one outcome per branch and
// annotates the plan: ExistingBranch on each branch, a Block on updates of
// branches held by the hourly limit, warnings for failures.
func Execute(ctx context.Context, plan *model.Plan, o Options) ([]Outcome, error) {
	if o.Repo == nil || o.Platform == nil {
		return nil, fmt.Errorf("runner: a repository and a platform are required")
	}
	if o.Remote == "" {
		o.Remote = "origin"
	}
	// Every branch is built on the base and left behind; the checkout goes
	// back to where it was, so a second run over the same directory plans
	// from the tree it started with, not from the last branch pushed.
	// An empty repository (a project awaiting deletion, measured on the
	// live partition 2026-09-13) has no HEAD and nothing to return to.
	if start, err := o.Repo.Where(ctx); err == nil {
		defer func() { _ = o.Repo.Return(ctx, start) }()
	}

	o.warn = func(w model.Warning) { plan.Warnings = append(plan.Warnings, w) }
	var outcomes []Outcome
	var red *redRebaser
	if o.RebaseFailedSecurity {
		reader, _ := o.Platform.(publish.RebaseReader)
		red = &redRebaser{reader: reader, repo: o.Repo, project: o.Project.Path, base: o.Remote + "/" + o.Base, prefixes: plan.Branching.Prefixes()}
	}
	created := 0
	openNow := 0
	if o.ConcurrentLimit > 0 {
		open, err := openUnder(ctx, o, plan)
		if err != nil {
			return nil, fmt.Errorf("runner: counting open merge requests: %w", err)
		}
		// A request that waits for a person by design holds no slot. The
		// k3s minor and the kubectl that follows it wait for a runbook and
		// a human; counted, they held two of gitops-repo' ten slots for
		// weeks, and on 2026-09-24 the grafana and loki bumps carrying an
		// otel fix sat behind "10 merge requests already open" for hours.
		for _, m := range open {
			if !slices.ContainsFunc(m.Labels, func(l string) bool { return slices.Contains(o.ConcurrentIgnoreLabels, l) }) {
				openNow++
			}
		}
	}
	// Composer branches whose lock refresh was unresolvable, as planned;
	// after the regular branches, those that need each other are tried
	// once more as one branch (coresolve.go).
	var unresolved []pushFailure
	original := len(plan.Branches)
	order := windowFirst(plan.Branches)
	extended := false
	for i := 0; ; i++ {
		if i == original && !extended {
			extended = true
			combined, warnings := coResolve(unresolved)
			for _, w := range warnings {
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: w})
			}
			plan.Branches = append(plan.Branches, combined...)
		}
		if i >= len(plan.Branches) {
			break
		}
		at := i
		if i < original {
			at = order[i]
		}
		b := &plan.Branches[at]
		// A branch with neither edits nor tasks has nothing to write; a
		// lock-file maintenance branch has only tasks and still writes.
		if b.SuppressedBy != "" || (len(b.Edits) == 0 && len(b.Tasks) == 0) {
			continue
		}
		mr, hasMR, err := o.Platform.FindMergeRequest(ctx, o.Project, b.Name)
		if err != nil {
			outcomes = append(outcomes, fail(plan, b, "find merge request", err))
			continue
		}
		// A security fix is not held for a limit: the limits pace routine
		// updates, and the one update that closes an advisory is the one
		// that should not queue behind them. It is still counted once open.
		security := fixesAdvisory(b, plan.Updates)
		if !hasMR && !security && o.ConcurrentLimit > 0 && openNow+created >= o.ConcurrentLimit {
			hold(plan, b, model.Block{
				Reason: model.BlockConcurrentLimit, Org: model.Origin{Source: "config", Rule: model.NoRule},
				Note: fmt.Sprintf("prConcurrentLimit %d: %d merge requests already open", o.ConcurrentLimit, openNow+created),
			})
			outcomes = append(outcomes, Outcome{Branch: b.Name, Action: "held", Message: "concurrent limit"})
			continue
		}
		if !hasMR && !security && o.HourlyLimit > 0 && created >= o.HourlyLimit {
			hold(plan, b, model.Block{
				Reason: model.BlockHourlyLimit, Org: model.Origin{Source: "config", Rule: model.NoRule},
				Until: o.Now.Add(time.Hour).UTC(),
				Note:  fmt.Sprintf("prHourlyLimit %d reached in this run", o.HourlyLimit),
			})
			outcomes = append(outcomes, Outcome{Branch: b.Name, Action: "held", Message: "hourly limit"})
			continue
		}

		// The branch's request history, read once per branch that has no
		// open request: what a person closed and what merged before both
		// come out of the same list.
		var history []publish.MergeRequest
		if !hasMR {
			history, _ = o.Platform.History(ctx, o.Project, b.Name)
			// A request a person closed is an answer, not a gap. The same
			// edits are not pushed again and not reopened; a changed
			// update (another version, another file) is a new question
			// and opens as usual. Renovate's `recreateWhen: auto`.
			if prior, ok := closedBefore(history, b, plan.Updates); ok {
				hold(plan, b, model.Block{
					Reason: model.BlockClosedByHand, Org: model.Origin{Source: "platform", Rule: model.NoRule},
					Note: fmt.Sprintf("!%d carried exactly these edits and was closed without merging; reopen it or change the update", prior),
				})
				outcomes = append(outcomes, Outcome{Branch: b.Name, Action: "held", MRIID: prior, Message: "closed by hand"})
				continue
			}
		}

		// A branch whose pipeline is still queued or running, that merges
		// cleanly, and whose own files are unchanged is not rebuilt just
		// because the base moved: every push restarts that pipeline and
		// cancels the armed automerge. Measured on devops/gitops-repo,
		// 2026-09-29/30: !3246 and !3232 were rebased by every run on a
		// base that moves hourly, lost their automerge each time, never
		// finished a pipeline behind a runner backlog, and held eighteen
		// other updates at the concurrent limit. Merging with a merge
		// commit does not need the branch to be current; a conflict, a
		// changed edit or the dashboard's rebase box still pushes.
		//
		// rebaseWhen "conflicted" extends that to a finished pipeline. A
		// rebuild after every merge on the base was a new full pipeline per
		// open request per merge: on 2026-09-30 devops/gitops-repo ran two to
		// four 24-job pipelines per bump, and pinup/runner ~1,200 pipelines a
		// day, while the GitLab server sat at 99 % CPU.
		keep := hasMR && !mr.Conflict && (mr.PipelineBusy || o.RebaseWhen == "conflicted")
		// A kept security request whose pipeline failed is rebuilt after
		// all once the default branch moved past its base, once per
		// default-branch commit (redrebase.go). The commit it went onto is
		// kept in the description either way.
		var redSaid redDecision
		judged := false
		if hasMR {
			redSaid.Onto = rebasedOnto(mr.Description)
		}
		if red != nil && keep && security && !o.Rebase[b.Name] {
			judged = true
			redSaid = red.decide(ctx, mr)
			if redSaid.Rebase {
				keep = false
			}
		}
		planned := *b
		sha, pushed, err := pushBranch(ctx, o, b, keep)
		if dropped, ok := errors.AsType[*scopeUnchanged](err); ok {
			// Not a failure and not a gap: the plan, the run's log line and
			// the dashboard name the tasks and the scope they left as it
			// was. An open request on the branch is left exactly as it is
			// - the reason is not settled, so prune keeps it too.
			hold(plan, b, model.Block{
				Reason: model.BlockScopeUnchanged, Org: dropOrigin(b), Note: dropped.note,
			})
			outcomes = append(outcomes, Outcome{Branch: b.Name, Action: "held", MRIID: mr.IID, Message: "scope unchanged: " + dropped.note})
			continue
		}
		if left, ok := errors.AsType[*foreignCommits](err); ok {
			// Somebody else committed to the branch: it is theirs now and
			// is not rebuilt. A warning, not a failure - the run, the
			// project and the job go on (pinup/runner, devops partition,
			// 2027-01-01: an agent's fix on a pinup branch failed the
			// project, and with it all three attempts of the partition).
			// The plan counts it, so it can be alerted on apart from
			// failures; the summary names it.
			plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: %s", b.Name, left.Error())})
			hold(plan, b, model.Block{
				Reason: model.BlockForeignCommits, Org: model.Origin{Source: "platform", Rule: model.NoRule},
				Note: left.Error(),
			})
			plan.Stats.BranchesForeignCommits++
			outcomes = append(outcomes, Outcome{Branch: b.Name, Action: "held", MRIID: mr.IID, Message: "foreign commits: " + strings.Join(left.authors, ", "), Foreign: left.authors})
			continue
		}
		if err != nil {
			if i < original {
				unresolved = append(unresolved, pushFailure{branch: planned, err: err.Error()})
			}
			outcomes = append(outcomes, fail(plan, b, "push", err))
			continue
		}
		if sha == "" && !pushed {
			// Nothing was pushed and no branch exists: a task-only branch
			// whose tool found nothing to refresh. Nothing to open, and
			// the plan says why. A security branch that ends here did not
			// lift its package; with its siblings it may (coresolve.go).
			if security && i < original {
				unresolved = append(unresolved, pushFailure{branch: planned, stuck: true})
			}
			hold(plan, b, model.Block{
				Reason: model.BlockNothingToRefresh, Org: model.Origin{Source: "config", Rule: model.NoRule},
				Note: "the lock file is current; the refresh changed nothing",
			})
			outcomes = append(outcomes, Outcome{Branch: b.Name, Action: "unchanged", Message: "nothing to refresh"})
			continue
		}
		if redSaid.Rebase && !pushed {
			// Decided, and the rebuilt tree was what the branch held:
			// nothing went onto the default branch, so nothing is recorded.
			redSaid.Rebase, redSaid.Onto = false, rebasedOnto(mr.Description)
			redSaid.Reason += "; the rebuild pushed nothing"
		}
		footer := o.Footer
		automerge := b.Automerge
		if automerge {
			// The same bytes merged before and gone from the base again
			// is a revert; it does not land a second time on its own.
			// Renovate withholds automerge on the title alone, which
			// held a security bump for two days because an earlier bump
			// of the same module in other files carried the same title
			// (devops/wolfi-packages!404, 2026-09-14). The comparison
			// here is the edits themselves.
			//
			// The decision is read from the history once, when the
			// request opens, and kept in the request's own description
			// after that: the run that finds the request open reads the
			// note back and withholds again while the edits are the same.
			// It used to hold for one run only - the next run, finding
			// the request open, skipped the check, armed it and rewrote
			// the description without the note, while the dashboard
			// still said "withheld" (development/moselwal/collab-rte!248,
			// 2026-11-12: opened 15:59 withheld, armed and merged 16:39).
			prior, ok := 0, false
			if hasMR {
				prior, ok = stillWithheld(mr.Description, b, plan.Updates)
			} else {
				prior, ok = mergedBefore(history, b, plan.Updates)
			}
			if ok {
				automerge = false
				footer = fmt.Sprintf(withheldNote, prior) + "\n\n" + footer
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: automerge withheld, !%d merged the same edits before", b.Name, prior)})
			}
		}
		direct := b.AutomergeDirect == nil || *b.AutomergeDirect
		// An automerge that waits for a window is armed by this run only
		// where nothing else merges it and only inside the window; see
		// armDecision.
		//
		// A merge delay counts from the request's creation: the platform's
		// for a request that exists, this moment for one about to open.
		arm, deferred := automerge, ""
		var delay time.Duration
		if automerge && b.MergeDelay != "" {
			d, err := planner.ParseAge(b.MergeDelay)
			if err != nil {
				automerge = false
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: automerge withheld, the merge delay %q does not parse: %v", b.Name, b.MergeDelay, err)})
			}
			delay = d
		}
		if automerge {
			opened := o.clock()
			if hasMR && !mr.CreatedAt.IsZero() {
				opened = mr.CreatedAt
			}
			var err error
			arm, deferred, err = armDecision(b.MergeWindow, delay, delayFrom(opened, delay), o.clock(), o.MergeWatch)
			if err != nil {
				automerge, arm = false, false
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: automerge withheld, the merge window does not parse: %v", b.Name, err)})
			}
		} else {
			arm = false
		}
		// The marker records the decision in the request itself, so the arm
		// watch can arm it once GitLab has a pipeline - which can come
		// minutes after this run has moved on (armwatch.go) - together with
		// the window the merge waits for, which the watch judges again.
		req := publish.Request{
			SourceBranch: b.Name, TargetBranch: o.Base, Title: b.Title,
			Description: withAutomergeMarker(withRebasedMarker(description(b, plan.Updates, footer), redSaid.Onto), automerge, direct, b.MergeWindow, delay),
			Labels:      union(o.Labels, b.Labels),
			Automerge:   arm, AutomergeDirect: direct,
			RemoveSourceBranch: true,
		}
		if pushed {
			req.HeadSHA = sha
		}
		if hasMR && pushed && req.Automerge && !awaitHead(ctx, o, b.Name, sha) {
			plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf(
				"%s: the platform has not seen the pushed head %s yet; automerge is armed by a later run", b.Name, short(sha))})
		}
		if !hasMR {
			opened, found, err := createWithRetry(ctx, o, req, req.HeadSHA)
			if err != nil {
				outcomes = append(outcomes, fail(plan, b, "create merge request", err))
				continue
			}
			mr = opened
			if found {
				// A concurrent run opened it after this run looked: it is
				// brought in line like a request found at the start.
				hasMR = true
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf(
					"%s: !%d was opened by a concurrent run; updated instead of created", b.Name, mr.IID)})
			}
		}
		var out Outcome
		switch {
		case hasMR:
			updated, changed, err := o.Platform.UpdateMergeRequest(ctx, o.Project, mr.IID, req)
			if err != nil {
				outcomes = append(outcomes, fail(plan, b, "update merge request", err))
				continue
			}
			mr = updated
			if mr.DescriptionNotApplied != "" {
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf(
					"%s: !%d kept its old description (%s); title, labels and automerge went ahead", b.Name, mr.IID, mr.DescriptionNotApplied)})
			}
			// GitLab cancels an armed automerge on every push, and cannot
			// arm it again before the new head has a pipeline. The same
			// wait as for a new request, or the branch stays unarmed
			// until a run that happens not to push.
			if pushed && req.Automerge && !mr.Automerge && mr.State != "merged" && mr.AutomergeRefused == "" {
				var armed bool
				mr, armed = armNew(ctx, o, mr, req)
				if !armed && mr.AutomergeRefused == "" {
					plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf(
						"%s: !%d pushed, automerge not armed again yet - GitLab had no pipeline to wait for within %s; the arm watch arms it once there is one (every 10 minutes)", b.Name, mr.IID, armWindow)})
				}
			}
			action := "unchanged"
			if pushed || len(changed) > 0 {
				action = "updated"
			}
			out = Outcome{Branch: b.Name, Action: action, MRIID: mr.IID, SHA: sha, Message: fmt.Sprint(changed)}
		default:
			created++
			out = Outcome{Branch: b.Name, Action: "created", MRIID: mr.IID, SHA: sha}
			if req.Automerge && !mr.Automerge && mr.State != "merged" && mr.AutomergeRefused == "" {
				var armed bool
				mr, armed = armNew(ctx, o, mr, req)
				if !armed && mr.AutomergeRefused == "" {
					plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf(
						"%s: !%d opened, automerge not armed yet - GitLab had no pipeline to wait for within %s; the arm watch arms it once there is one (every 10 minutes)", b.Name, mr.IID, armWindow)})
				}
			}
		}
		if deferred != "" {
			// Said on the request's own line of the run's log, every run
			// that touches it outside the window.
			out.Message = strings.TrimSpace(out.Message + " " + deferred)
		}
		if mr.AutomergeRefused != "" {
			// The request is open; only the merge is somebody else's. Said
			// once per run, on the branch, not as a failure that would
			// re-create nothing.
			plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: %s", b.Name, mr.AutomergeRefused)})
			out.Message = strings.TrimSpace(out.Message + " " + mr.AutomergeRefused)
		}
		if judged {
			out.RedRebase, out.RedRebased = redSaid.Reason, redSaid.Rebase && pushed
		}
		b.Existing = &model.ExistingBranch{Name: b.Name, SHA: sha, MRIID: mr.IID, MRState: mr.State}
		outcomes = append(outcomes, out)
	}
	if o.Prune {
		outcomes = append(outcomes, prune(ctx, o, plan)...)
	}
	return outcomes, nil
}

// prune closes the open requests whose branch the plan does not name, as
// autoclosed, and deletes their branches. A branch somebody committed to
// is theirs and stays, with a warning. A branch the plan names stays
// whatever its state while it is only waiting - an age, a window, an
// approval; one the configuration has settled against (BlockReason.Settled)
// is named only to say why, and its request goes like one the plan
// dropped. The measured cases: a bump merged to the base through another
// request left its own open (gitops-repo!2647, 2026-09-16), which the
// comparison then read as an update pinup misses; and two component pins
// that `enabled: false` had retired stayed open for days, each one merge
// away from undoing the rollout that retired them (2026-09-23).
func prune(ctx context.Context, o Options, plan *model.Plan) []Outcome {
	open, err := openUnder(ctx, o, plan)
	if err != nil {
		plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("prune: listing open merge requests: %v", err)})
		return nil
	}
	named := map[string]bool{}
	settled := map[string]model.BlockReason{}
	for _, b := range plan.Branches {
		if b.SuppressedBy.Settled() {
			settled[b.Name] = b.SuppressedBy
			continue
		}
		named[b.Name] = true
	}
	var out []Outcome
	for _, m := range open {
		if named[m.SourceBranch] || m.State != "opened" {
			continue
		}
		if err := o.Repo.Fetch(ctx, o.Remote, m.SourceBranch); err == nil {
			if foreign, err := o.Repo.ForeignAuthors(ctx, o.Base, o.Remote+"/"+m.SourceBranch, o.Identity); err == nil && len(foreign) > 0 {
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: !%d is no longer planned but carries commits by %s; left to them", m.SourceBranch, m.IID, strings.Join(foreign, ", "))})
				continue
			}
		}
		title := m.Title
		if !strings.HasSuffix(title, " - autoclosed") {
			title += " - autoclosed"
		}
		if err := o.Platform.CloseMergeRequest(ctx, o.Project, m.IID, title); err != nil {
			plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: closing !%d: %v", m.SourceBranch, m.IID, err)})
			continue
		}
		if err := o.Repo.DeleteRemoteBranch(ctx, o.Remote, m.SourceBranch); err != nil {
			plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: !%d closed, the branch stays: %v", m.SourceBranch, m.IID, err)})
		}
		why := "no longer planned"
		if r, ok := settled[m.SourceBranch]; ok {
			why = "the configuration settled against it: " + string(r)
		}
		out = append(out, Outcome{Branch: m.SourceBranch, Action: "autoclosed", MRIID: m.IID, Message: why})
	}
	return out
}

// openUnder lists the open requests under every prefix the plan names -
// the current one and, during a rename, the old one. A plan from before
// the field existed names none and is read under Renovate's prefix, which
// is what every branch of that time was called.
func openUnder(ctx context.Context, o Options, plan *model.Plan) ([]publish.MergeRequest, error) {
	prefixes := plan.Branching.Prefixes()
	if len(prefixes) == 0 {
		prefixes = []string{"renovate/"}
	}
	all, err := o.Platform.OpenMergeRequests(ctx, o.Project, "")
	if err != nil {
		return nil, err
	}
	var out []publish.MergeRequest
	for _, m := range all {
		if slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(m.SourceBranch, p) }) {
			out = append(out, m)
		}
	}
	return out, nil
}

// withheldNote is the line a request whose automerge was withheld carries
// at the head of its footer; stillWithheld reads it back.
const withheldNote = "Automerge withheld: !%d merged exactly these edits before and the base no longer carries them; merge by hand if the revert is over."

var withheldRE = regexp.MustCompile(`(?m)^Automerge withheld: !(\d+) merged exactly these edits before`)

// stillWithheld reports the request a withhold named when the open
// request's description carries the note and its edits are still exactly
// this branch's. A changed update is a new question: its edits are not
// the ones that merged before, and it arms as usual.
func stillWithheld(open string, b *model.Branch, updates []model.Update) (int, bool) {
	m := withheldRE.FindStringSubmatch(open)
	if m == nil {
		return 0, false
	}
	mine := editRows(description(b, updates, ""))
	if mine == "" || editRows(open) != mine {
		return 0, false
	}
	prior, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return prior, true
}

// mergedBefore reports the newest merged request on the branch whose
// edits - the "| File | Change |" rows of its description - are exactly
// this branch's. That is a change that landed and was taken back; a bump
// that merely shares the title (the same module and version in other
// files) is not.
func mergedBefore(history []publish.MergeRequest, b *model.Branch, updates []model.Update) (int, bool) {
	if len(history) == 0 {
		return 0, false
	}
	mine := editRows(description(b, updates, ""))
	if len(mine) == 0 {
		return 0, false
	}
	for _, m := range history {
		if m.State != "merged" {
			continue
		}
		if theirs := editRows(m.Description); len(theirs) == len(mine) && theirs == mine {
			return m.IID, true
		}
	}
	return 0, false
}

// closedBefore reports the newest request on the branch when a person
// closed it without merging and its edits are exactly this branch's. Only
// the newest counts: a closed request followed by a merged one is history
// that ended in a merge, and mergedBefore reads that.
func closedBefore(history []publish.MergeRequest, b *model.Branch, updates []model.Update) (int, bool) {
	if len(history) == 0 || history[0].State != "closed" {
		return 0, false
	}
	// A request the run closed itself (autoclosed: the update was no
	// longer planned) is not a person's answer; the plan naming the
	// branch again is what changed.
	if strings.HasSuffix(history[0].Title, " - autoclosed") {
		return 0, false
	}
	mine := editRows(description(b, updates, ""))
	if len(mine) == 0 {
		return 0, false
	}
	if theirs := editRows(history[0].Description); len(theirs) == len(mine) && theirs == mine {
		return history[0].IID, true
	}
	return 0, false
}

// editRows is the set of "| `file` | `old` → `new` |" rows of a
// description together with the dependencies its updates table names,
// sorted and joined - the fingerprint of what the branch changes.
//
// The file rows alone do not say what moved: `composer.json` going from
// 5.10.0 to 5.10.1 reads the same for every package that happens to share
// those versions. moselwal-websites!1539 (koh/frankenphp 5.10.0 → 5.10.1,
// 2026-11-09) had its automerge withheld because !1248 had taken
// moselwal/typo3-config through the same two versions ten days earlier.
// The dependency names close that; only the first cell of the updates
// table is read, because its other cells carry release notes and counts
// that move between runs.
//
// A description without a single file row has no fingerprint at all.
// What a task-only branch changes - a lock file refresh - is whatever the
// tool wrote this time, and its rows name the command, not the bytes:
// every refresh of one repository read as "dependency lock file" and
// matched the refresh merged the day before. development/moselwal/
// collab-rte's lock file maintenance had its automerge withheld that way
// on 2026-11-12 (!248 against !245), each new refresh against the last.
func editRows(description string) string {
	var rows []string
	for _, line := range strings.Split(description, "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		switch n := strings.Count(line, "|"); {
		case n == 3 && strings.Contains(line, "` → `"):
			rows = append(rows, line)
		case n >= 5:
			if name, _, ok := strings.Cut(strings.TrimPrefix(line, "| `"), "` |"); ok && name != "" {
				rows = append(rows, "dependency "+name)
			}
		}
	}
	if !slices.ContainsFunc(rows, func(r string) bool { return !strings.HasPrefix(r, "dependency ") }) {
		return ""
	}
	sort.Strings(rows)
	rows = slices.Compact(rows)
	return strings.Join(rows, "\n")
}

// armWaits bounds armNew: armWaits attempts armWait apart, armWindow in all.
const (
	armWaits  = 12
	armWait   = 5 * time.Second
	armWindow = armWaits * armWait
)

// armNew arms automerge on a request this run just opened or pushed to. The call that
// creates it asks too, but GitLab cannot arm a request whose pipeline does
// not exist yet: it answers "not yet", and the request used to wait for the
// next run - four hours since the waves went four-hourly. Measured on
// devops/ci-mirrors!317, 2026-09-25: opened 06:46:24, pipeline created
// 06:46:39 and green 06:57, never armed, merged by hand at 07:22 while the
// log said nothing. It reports whether the request is armed or merged now.
func armNew(ctx context.Context, o Options, mr publish.MergeRequest, req publish.Request) (publish.MergeRequest, bool) {
	for range armWaits {
		if o.Sleep != nil {
			o.Sleep(armWait)
		}
		updated, _, err := o.Platform.UpdateMergeRequest(ctx, o.Project, mr.IID, req)
		if err != nil {
			return mr, false
		}
		mr = updated
		if mr.Automerge || mr.State == "merged" {
			return mr, true
		}
		if mr.AutomergeRefused != "" {
			return mr, false
		}
	}
	return mr, false
}

// headWaits bounds awaitHead: headWaits polls headWait apart. The lag it
// covers was eight seconds on devops/gitops-repo!2889 (2026-09-24): pushed at
// 09:37:16, "added 3 commits" recorded at 09:37:24.
const (
	headWaits = 15
	headWait  = 2 * time.Second
)

// awaitHead waits until the platform records sha as the head of branch's
// open request, and reports whether it did. Arming automerge before that
// arms the previous head: GitLab accepts it, then aborts it "because the
// source branch was updated" when it processes the push a few seconds later,
// and the request waits for the next run - which, on a base that moves every
// hour, rebases again and loses the same race again. Measured on
// devops/gitops-repo, 2026-09-24: !2878, !2889, !2890 and !2891 were armed and
// aborted every hour from 07:36 on while the log said "[automerge]".
//
// A platform that reports no head at all cannot be waited for, and is not.
func awaitHead(ctx context.Context, o Options, branch, sha string) bool {
	for attempt := range headWaits {
		if attempt > 0 && o.Sleep != nil {
			o.Sleep(headWait)
		}
		mr, ok, err := o.Platform.FindMergeRequest(ctx, o.Project, branch)
		if err != nil || !ok {
			return false
		}
		if mr.SHA == "" || mr.SHA == sha {
			return true
		}
	}
	return false
}

// branchBudget bounds createWithRetry: the time a pushed branch is given to
// become visible to the platform, waited out in branchWait steps that
// double up to branchWaitCap.
const (
	branchBudget  = 5 * time.Minute
	branchWait    = 2 * time.Second
	branchWaitCap = 30 * time.Second
)

// createWithRetry opens the merge request for a branch this run has just
// pushed (at sha; empty when nothing was pushed). It reports the request
// and whether a concurrent run had opened it already.
//
// GitLab answers 400 {"source_branch":["does not exist"]} for a branch it
// has not processed yet and accepts the same request later. Three attempts
// a second apart were not enough on the first live hour of forty
// repositories (2026-09-13, 20:33), and six attempts doubling from two
// seconds - a minute in all - were not enough under load: on the night of
// 2026-11-16, at ~3,300 CI jobs an hour, post-receive lagged by more than
// a minute and about 95 % of the failed pinup:release-triggered jobs died
// on this answer (devops/images/tumbleweed-builder pinup/snapshots: pushed
// 07:49:22, the create given up on ~1m50 later) while the branches API
// showed the branch minutes after. Each one turned the job red and left
// the request for the next run.
//
// So the run first waits until the branches API shows the branch at the
// pushed head - a cheap read that does not trip the create's own retries -
// and only then asks; a "does not exist" after that is waited out the same
// way. Both share one budget of five minutes, then the error stands and
// names the wait.
//
// A 409 "another open merge request already exists" means a concurrent run
// opened it between this run's lookup and its create: the request is
// looked up and adopted, not reported as a failure.
func createWithRetry(ctx context.Context, o Options, req publish.Request, sha string) (publish.MergeRequest, bool, error) {
	var waited time.Duration
	wait := branchWait
	var last error
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			if waited >= branchBudget {
				break
			}
			if o.Sleep != nil {
				o.Sleep(wait)
			}
			waited += wait
			wait = min(wait*2, branchWaitCap)
		}
		if sha != "" {
			// An error here is no verdict: the create below answers for
			// itself. A head the platform cannot name is not waited for.
			head, ok, err := o.Platform.BranchHead(ctx, o.Project, req.SourceBranch)
			if err == nil && (!ok || (head != "" && head != sha)) {
				last = fmt.Errorf("the platform shows no branch %s at %s yet", req.SourceBranch, short(sha))
				if ok {
					last = fmt.Errorf("the platform shows branch %s at %s, not yet at the pushed %s", req.SourceBranch, short(head), short(sha))
				}
				continue
			}
		}
		mr, err := o.Platform.CreateMergeRequest(ctx, o.Project, req)
		if err == nil {
			return mr, false, nil
		}
		if errors.Is(err, publish.ErrAlreadyOpen) {
			found, ok, ferr := o.Platform.FindMergeRequest(ctx, o.Project, req.SourceBranch)
			if ferr != nil {
				return publish.MergeRequest{}, false, fmt.Errorf("%w; looking it up: %v", err, ferr)
			}
			if !ok {
				return publish.MergeRequest{}, false, fmt.Errorf("%w, but no open one is found for %s", err, req.SourceBranch)
			}
			return found, true, nil
		}
		last = err
		if !strings.Contains(err.Error(), "does not exist") {
			return publish.MergeRequest{}, false, err
		}
	}
	return publish.MergeRequest{}, false, fmt.Errorf("waited %s for the platform to see the pushed branch: %w", waited, last)
}

// pushBranch rebuilds the branch from the base, writes the edits, commits,
// and pushes when the result differs from what the remote holds. With keep
// set, a result that differs from the remote only outside the branch's own
// files is not pushed either. It returns the branch head and whether
// anything was pushed.
//
// The branch is rebuilt rather than continued because the plan's edits are
// relative to the base: applying them on top of last run's branch would
// find the bytes already changed. A branch that carries a person's
// commits is not rebuilt - it is theirs now - and the run says so.
func pushBranch(ctx context.Context, o Options, b *model.Branch, keep bool) (string, bool, error) {
	before, existed, err := o.Repo.RemoteBranch(ctx, o.Remote, b.Name)
	if err != nil {
		return "", false, err
	}
	base := o.Remote + "/" + o.Base
	if existed {
		if err := o.Repo.Fetch(ctx, o.Remote, b.Name); err != nil {
			return "", false, err
		}
		foreign, err := o.Repo.ForeignAuthors(ctx, base, o.Remote+"/"+b.Name, o.Identity)
		if err != nil {
			return "", false, err
		}
		if len(foreign) > 0 {
			return "", false, &foreignCommits{authors: foreign}
		}
	}
	if err := o.Repo.Recreate(ctx, b.Name, base); err != nil {
		return "", false, err
	}
	if _, err := apply.WriteFiles(o.Repo.Dir, b.Edits); err != nil {
		return "", false, err
	}
	files := map[string]bool{}
	var paths []string
	for _, e := range b.Edits {
		if !files[e.File] {
			files[e.File] = true
			paths = append(paths, e.File)
		}
	}
	// Tasks run on the edited tree, one after the other; what each one
	// changes must lie within its file scope, or everything it did is
	// discarded and the branch fails by name. What survives is committed
	// together with the edits: a manifest never lands without its lock.
	b.Unlifted = nil
	lifts, checked := 0, true
	byTask := make([][]string, 0, len(b.Tasks))
	for _, t := range b.Tasks {
		changed, err := o.runTask(ctx, t)
		if err != nil {
			_ = o.Repo.Discard(ctx)
			return "", false, err
		}
		byTask = append(byTask, changed)
		for _, p := range changed {
			if !files[p] {
				files[p] = true
				paths = append(paths, p)
			}
		}
		left, err := o.unlifted(t)
		if err != nil {
			checked = false
			if o.warn != nil {
				o.warn(model.Warning{Stage: "refresh", Msg: fmt.Sprintf("%s: lifts not checked: %v", b.Name, err)})
			}
			continue
		}
		lifts += len(t.Lifts)
		for _, l := range left {
			b.Unlifted = append(b.Unlifted, l)
			if o.warn != nil {
				o.warn(unliftedWarning(t, l))
			}
		}
	}
	if checked {
		dropSecurityTitle(b, lifts, len(b.Unlifted))
	}
	// postUpgradeTasks' dropWhenUnchanged: the tasks left their scope as
	// it was, so the edits alone are not written - not pushed, not onto an
	// open request either. Decided after every task ran successfully; a
	// failed task returned above and fails the branch.
	if slices.ContainsFunc(b.Tasks, func(t model.Task) bool { return t.DropWhenUnchanged }) {
		tracked, err := o.Repo.Tracked(ctx)
		if err != nil {
			_ = o.Repo.Discard(ctx)
			return "", false, err
		}
		if note, drop := dropUnchanged(b.Tasks, byTask, tracked); drop {
			if err := o.Repo.Discard(ctx); err != nil {
				return "", false, err
			}
			return "", false, &scopeUnchanged{note: note}
		}
	}
	if len(paths) == 0 {
		// A task-only branch whose tool found nothing to refresh: not a
		// failure, there is simply nothing to open.
		return before, false, nil
	}
	// The type was decided on the planned edits; a task may have touched
	// more. Decided again on what is committed: a ci branch whose task
	// wrote outside the pipeline is a chore after all, and releases.
	if retitled := planner.CommitTypeFor(b.Title, paths); retitled != b.Title {
		b.Title = retitled
	}
	sha, committed, err := o.Repo.Commit(ctx, o.Identity, o.Signing, b.Title+"\n\n"+commitBody(b), paths...)
	if err != nil {
		return "", false, err
	}
	if !committed {
		return "", false, fmt.Errorf("the edits changed nothing against %s", base)
	}
	if existed && !o.Rebase[b.Name] {
		same, err := o.Repo.SameTree(ctx, sha, o.Remote+"/"+b.Name)
		if err != nil {
			return "", false, err
		}
		if same {
			// Last run's branch already holds these bytes on the current
			// base; nothing to push.
			return before, false, nil
		}
		if keep {
			current, err := o.Repo.SamePaths(ctx, sha, o.Remote+"/"+b.Name, paths...)
			if err != nil {
				return "", false, err
			}
			if current {
				// Only the base moved; the pipeline on the branch goes on.
				return before, false, nil
			}
		}
	}
	lease := ""
	if existed {
		lease = before
	}
	if err := o.Repo.Push(ctx, o.Remote, b.Name, lease); err != nil {
		return "", false, err
	}
	return sha, true, nil
}

// TaskRunner executes a branch's tasks on the checkout. wire supplies the
// exec flavour; Available answers before anything runs.
type TaskRunner interface {
	Available(tasks []model.Task) error
	Run(ctx context.Context, root string, t model.Task) error
}

// runTask executes one task and reports the paths it changed, refusing a
// change outside the task's scope. A task without a runner is a failed
// branch, not a pushed one.
func (o Options) runTask(ctx context.Context, t model.Task) ([]string, error) {
	if o.Tasks == nil {
		return nil, fmt.Errorf("no task runner for %s", strings.Join(t.Command, " "))
	}
	if err := o.Tasks.Available([]model.Task{t}); err != nil {
		return nil, err
	}
	before, err := o.Repo.Changed(ctx)
	if err != nil {
		return nil, err
	}
	// The scope check below reads `git status --porcelain`, which never
	// reports anything under `.git/`. A task runs inside the checkout as
	// the same user, so it can rewrite the machinery git executes -
	// core.hooksPath, a hook, gpg.program - and the scope check would see
	// a clean tree while the next `git commit -S` ran the payload with the
	// job's environment, platform token included. So the control surface
	// is fingerprinted around the task and a change discards its whole
	// result, exactly as a path outside the scope does.
	control, err := git.ControlFingerprint(o.Repo.Dir)
	if err != nil {
		return nil, err
	}
	if err := o.Tasks.Run(ctx, o.Repo.Dir, t); err != nil {
		return nil, err
	}
	switch after, err := git.ControlFingerprint(o.Repo.Dir); {
	case err != nil:
		return nil, err
	case after != control:
		return nil, fmt.Errorf("%s: the task changed .git (config or hooks); its result is discarded",
			strings.Join(t.Command, " "))
	}
	after, err := o.Repo.Changed(ctx)
	if err != nil {
		return nil, err
	}
	was := map[string]bool{}
	for _, p := range before {
		was[p] = true
	}
	var changed []string
	for _, p := range after {
		if !was[p] {
			changed = append(changed, p)
		}
	}
	if err := apply.InScope(t, changed); err != nil {
		return nil, err
	}
	return changed, nil
}

// commitBody is the configuration's commitBody as the planner rendered
// it; without one, the update type alone. Until 2026-09-18 this was
// "Refs: RENOVATE" by name, whatever the configuration said.
func commitBody(b *model.Branch) string {
	if b.CommitBody != "" {
		return b.CommitBody
	}
	return "Update-Type: " + updateTypesOf(b)
}

func updateTypesOf(b *model.Branch) string {
	if b.GroupName != "" {
		return "group"
	}
	return "update"
}

// description is the merge-request body: what changes, why anything is
// held, and the footer.
// maxNotesPerUpdate and maxNotesShown cap the release sections in one
// description: a dependency thirty-five patch releases behind is a
// compare link after its ten newest, and a group of many members is a
// compare link per member beyond forty sections in all.
const (
	maxNotesPerUpdate = 10
	maxNotesShown     = 40
)

// description is the merge request's body: what moves, from where to
// where and with what notes; the bytes that change; the tasks that ran;
// what the configuration's author wrote for the reader (prBodyNotes);
// then the release notes the forge publishes for the span, each collapsed,
// and the footer. updates are the plan's; only the branch's own are read,
// and a dependency read from several places is one row.
// fixesAdvisory reports whether any update on the branch is planned to clear
// an advisory (model.Update.SecurityFix).
func fixesAdvisory(b *model.Branch, updates []model.Update) bool {
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	for _, u := range updates {
		if u.SecurityFix && keys[u.Key()] {
			return true
		}
	}
	return false
}

func description(b *model.Branch, updates []model.Update, footer string) string {
	var s strings.Builder
	s.WriteString(unliftedNote(b))
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	var members []model.Update
	seen := map[string]bool{}
	for _, u := range updates {
		row := u.Dep.DepName + "\x00" + change(u)
		if !keys[u.Key()] || seen[row] {
			continue
		}
		seen[row] = true
		members = append(members, u)
	}
	// A fix for a CVE CISA lists as exploited says so before anything else:
	// it was planned ahead of every other update and waited for no release
	// age, and a major one was opened rather than held - the reader is the
	// check left.
	for _, u := range members {
		if !u.SecurityFix {
			continue
		}
		for _, a := range u.Dep.Advisories {
			e := a.Exploited
			if e == nil {
				continue
			}
			fmt.Fprintf(&s, "> **Known exploited:** %s (`%s`) is in CISA's KEV catalog since %s", e.CVE, u.Dep.DepName, e.DateAdded)
			if e.DueDate != "" {
				fmt.Fprintf(&s, ", remediation due %s", e.DueDate)
			}
			if e.Ransomware == "Known" {
				s.WriteString(", used in ransomware campaigns")
			}
			s.WriteString(". This fix was planned ahead of every other update.")
			if u.Type == model.UpdateMajor {
				s.WriteString(" **It is a major update** and was opened at once instead of being held: review it before merging.")
			}
			s.WriteString("\n\n")
		}
	}
	if len(members) > 0 {
		s.WriteString("| Dependency | Update | Change | Notes |\n|---|---|---|---|\n")
		for _, u := range members {
			fmt.Fprintf(&s, "| `%s` | %s | %s | %s |\n", u.Dep.DepName, u.Type.Renovate(), change(u), noteLinks(u))
		}
		s.WriteString("\n")
	}
	// What an analyzer saw, where one ran: the effective label beside the
	// declared one, and the rows it rests on, so a reader checks the label
	// against the facts rather than takes it.
	for _, u := range members {
		if u.Analyzer == "" && len(u.Evidence) == 0 {
			continue
		}
		fmt.Fprintf(&s, "**%s**: declared %s, effective %s (%s)\n\n| Compared | From | To | Finding |\n|---|---|---|---|\n", u.Dep.DepName, u.Declared, u.Effective, u.Analyzer)
		for _, ev := range u.Evidence {
			fmt.Fprintf(&s, "| %s | %s | %s | %s |\n", ev.Kind, cell(ev.From), cell(ev.To), Sanitize(escapeHTML(ev.Note)))
		}
		s.WriteString("\n")
	}
	s.WriteString("| File | Change |\n|---|---|\n")
	for _, e := range b.Edits {
		fmt.Fprintf(&s, "| `%s` | `%s` → `%s` |\n", e.File, e.Old, e.New)
	}
	for _, t := range b.Tasks {
		// A reader sees what ran on the branch beyond the edits - the
		// lock refresh behind a manifest change - and can rerun it.
		fmt.Fprintf(&s, "| `%s` | `%s` |\n", strings.Join(t.FileFilters, "`, `"), strings.Join(t.Command, " "))
	}
	if b.Body != "" {
		s.WriteString("\n---\n\n" + Sanitize(b.Body) + "\n")
	}
	shown := 0
	for _, u := range members {
		for i, n := range u.Notes {
			if shown == maxNotesShown || i == maxNotesPerUpdate {
				more := len(u.Notes) - i
				if u.CompareURL != "" {
					fmt.Fprintf(&s, "\n*… and %d more releases of `%s`: [compare](%s).*\n", more, u.Dep.DepName, u.CompareURL)
				} else {
					fmt.Fprintf(&s, "\n*… and %d more releases of `%s`.*\n", more, u.Dep.DepName)
				}
				break
			}
			shown++
			head := u.Dep.DepName + " " + n.Version
			if t := n.Title; t != "" && t != n.Version && t != strings.TrimPrefix(n.Version, "v") {
				head += ": " + t
			}
			// The summary is HTML: escape it, then break references in the
			// escaped text (the sanitiser's entities are HTML too).
			head = Sanitize(escapeHTML(head))
			if n.URL != "" {
				head = fmt.Sprintf("<a href=\"%s\">%s</a>", escapeHTML(n.URL), head)
			}
			body := Sanitize(strings.TrimSpace(n.Body))
			if body == "" {
				body = "*(no notes)*"
			}
			fmt.Fprintf(&s, "\n<details>\n<summary>%s</summary>\n\n%s\n\n</details>\n", head, body)
		}
	}
	if footer != "" {
		s.WriteString("\n" + footer + "\n")
	}
	return s.String()
}

// cell renders an evidence value as code, or a dash for none.
func cell(v string) string {
	if v == "" {
		return "—"
	}
	return "`" + Sanitize(escapeHTML(v)) + "`"
}

// change is the "from → to" cell of an update.
func change(u model.Update) string {
	from, to := u.Dep.CurrentValue, u.NewValue
	switch {
	case u.Type == model.UpdateLockFileMaintenance:
		return "lock file refresh"
	case u.Type == model.UpdateDigest || u.Type == model.UpdatePinDigest:
		if u.Dep.CurrentDigest != "" {
			from = short(u.Dep.CurrentDigest)
		}
		to = short(u.NewDigest)
		if u.Type == model.UpdatePinDigest {
			from = u.Dep.CurrentValue
			to = u.NewValue + "@" + to
		}
	case u.Dep.LockedVersion != "" && u.Dep.LockedVersion != from:
		from += " (" + u.Dep.LockedVersion + ")"
	}
	if from == "" {
		return "`" + to + "`"
	}
	return "`" + from + "` → `" + to + "`"
}

// noteLinks is the Notes cell: the forge's compare page and the release
// count, or the source alone, or nothing.
func noteLinks(u model.Update) string {
	var parts []string
	if u.CompareURL != "" {
		parts = append(parts, "[compare]("+u.CompareURL+")")
	} else if u.Dep.SourceURL != "" {
		parts = append(parts, "[source]("+u.Dep.SourceURL+")")
	}
	switch n := len(u.Notes); {
	case n == 1:
		parts = append(parts, "1 release")
	case n > 1:
		parts = append(parts, fmt.Sprintf("%d releases", n))
	}
	if u.SecurityFix && u.Type == model.UpdateLockFileMaintenance {
		parts = append(parts, "security fix: "+transitiveNote(u.Dep.Advisories))
	} else if u.SecurityFix && len(u.TransitiveFixes) > 0 {
		parts = append(parts, "security fix: "+transitiveNote(u.TransitiveFixes))
	} else if u.SecurityFix {
		if note := u.Dep.WithdrawnNote(); note != "" {
			parts = append(parts, "security fix ("+note+")")
		} else if linked := model.LinkedAdvisories(u.Dep.Advisories); linked != "" {
			// A repository advisory is found by its page, not its id.
			parts = append(parts, "security fix: "+linked)
		} else {
			parts = append(parts, "security fix")
		}
	}
	return strings.Join(parts, ", ")
}

// transitiveNote names the locked packages a security lock refresh is for:
// "`a/b` 1.0.0 (GHSA-… fixed in 1.0.1)", one entry per package, each
// advisory with its own fix, in the order they were found.
func transitiveNote(advisories []model.Advisory) string {
	var order []string
	installed := map[string]string{}
	ids := map[string][]string{}
	for _, a := range advisories {
		if _, ok := installed[a.Package]; !ok {
			installed[a.Package] = a.Installed
			order = append(order, a.Package)
		}
		id := a.ID
		if a.Fixed != "" {
			id += " fixed in " + a.Fixed
		}
		ids[a.Package] = append(ids[a.Package], id)
	}
	notes := make([]string, 0, len(order))
	for _, name := range order {
		notes = append(notes, fmt.Sprintf("`%s` %s (%s)", name, installed[name], strings.Join(ids[name], ", ")))
	}
	return strings.Join(notes, "; ")
}

func short(digest string) string {
	if i := strings.Index(digest, ":"); i >= 0 && len(digest) > i+13 {
		return digest[:i+13]
	}
	if len(digest) > 12 {
		return digest[:12]
	}
	return digest
}

func escapeHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;").Replace(s)
}

func fail(plan *model.Plan, b *model.Branch, step string, err error) Outcome {
	plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: fmt.Sprintf("%s: %s: %v", b.Name, step, err)})
	hold(plan, b, model.Block{
		Reason: model.BlockPublishFailed, Org: model.Origin{Source: "pinup", Rule: model.NoRule},
		Note: step + ": " + err.Error(),
	})
	return Outcome{Branch: b.Name, Action: "failed", Message: step + ": " + err.Error()}
}

// hold records a block on every update of the branch and drops its edits,
// so the plan says the branch was held and why, and nothing writes it.
func hold(plan *model.Plan, b *model.Branch, block model.Block) {
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	for i := range plan.Updates {
		if keys[plan.Updates[i].Key()] {
			plan.Updates[i].Blocks = append(plan.Updates[i].Blocks, block)
			if plan.Updates[i].SuppressedBy == "" {
				plan.Updates[i].SuppressedBy = block.Reason
			}
		}
	}
	b.Edits = nil
	// The branch says so too: the shadow comparator buckets on the
	// branch's reason, and a limit-held branch without one read as a
	// branch pinup plans and nobody opens (measured 2026-09-15: four in
	// gitops-repo, red for the second run running).
	if b.SuppressedBy == "" {
		b.SuppressedBy = block.Reason
	}
}

func union(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string(nil), a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// windowFirst is the order the runner works the planned branches in: those
// whose schedule restricts creation and is open now first, then the rest, each
// part in the plan's own order (an exploited fix first, then by name). A
// window closes and the other branches' does not: when prConcurrentLimit fills
// up during the run, the updates that could wait for the next run should be
// the ones held, not those that wait a whole day for their window again
// (gitops-repo on 2026-12-16: postgres, in a 03:00-05:59 window, held behind ten
// source bumps). The plan itself keeps its canonical order.
func windowFirst(branches []model.Branch) []int {
	order := make([]int, 0, len(branches))
	for i, b := range branches {
		if creationWindowOpen(b.Schedule) {
			order = append(order, i)
		}
	}
	for i, b := range branches {
		if !creationWindowOpen(b.Schedule) {
			order = append(order, i)
		}
	}
	return order
}

// creationWindowOpen says the window restricts when a branch may be created and is
// open at the plan's clock.
func creationWindowOpen(w model.Window) bool {
	return w.Active && w.Expr != "" && w.Expr != "at any time"
}
