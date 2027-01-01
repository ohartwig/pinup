// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/ohartwig/pinup/platform/github"
	"github.com/ohartwig/pinup/platform/gitlab"
	"github.com/ohartwig/pinup/plugin"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ohartwig/pinup/cache"
	"github.com/ohartwig/pinup/changelog"
	"github.com/ohartwig/pinup/config"
	"github.com/ohartwig/pinup/config/preset"
	"github.com/ohartwig/pinup/cvelist"
	"github.com/ohartwig/pinup/git"
	"github.com/ohartwig/pinup/glob"
	"github.com/ohartwig/pinup/httpx"
	"github.com/ohartwig/pinup/kev"
	"github.com/ohartwig/pinup/lookup"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/osv"
	"github.com/ohartwig/pinup/packagistadv"
	"github.com/ohartwig/pinup/publish"
	"github.com/ohartwig/pinup/repoadv"
	"github.com/ohartwig/pinup/report"
	"github.com/ohartwig/pinup/runner"
	"github.com/ohartwig/pinup/wire"
)

// cmdRun plans, then executes: the branches the plan carries are pushed
// and their merge requests opened or updated. --dry-run stops after the
// plan, which makes it whatif with the platform's view of existing merge
// requests folded in.
//
// The repository is either a checkout (--repo <dir>) or a project path
// (--project group/name), which is cloned into a temporary directory with
// the environment's token answering git's credential prompt through this
// binary's own askpass - the token never lands in a file or a URL.
func cmdRun(args []string, out, errw io.Writer) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(errw)
	repoDir := fs.String("repo", "", "path to an existing checkout with an origin remote")
	// --dir is the spelling yasrt uses for the same thing; one common word.
	fs.StringVar(repoDir, "dir", "", "alias for --repo")
	project := fs.String("project", "", "project path to clone and run against, e.g. devops/images/ci-tools")
	autodiscover := fs.String("autodiscover", "", `run against every project the token can see that matches these patterns, a JSON list of globs with ! negations, e.g. '["devops/images/**", "!devops/images/pinup"]'`)
	released := fs.String("released", "", "the fast lane: a project path that was just released, optionally @version; runs only its consumers from the index, only for that dependency, with fresh lookups")
	indexPath := fs.String("index", "", "path of the consumer index (default: consumers.json beside --cache); several, comma-separated or a pattern, are merged and read only")
	cfgPath := fs.String("config", "", "configuration file to resolve (required)")
	reportPath := fs.String("report", "", "write the plan as JSON to this path; with several projects a %s in it becomes the project path")
	cachePath := fs.String("cache", os.Getenv("PINUP_CACHE"), "path of the lookup cache file (bbolt)")
	cacheTTL := fs.Duration("cache-ttl", time.Hour, "how long a cached lookup counts as fresh")
	cacheTTLOwn := fs.Duration("cache-ttl-own", 0, "how long a cached lookup counts as fresh when --own-hosts serves it; 0 means --cache-ttl")
	ownHosts := fs.String("own-hosts", "", "comma-separated hosts of the estate's own registries, for --cache-ttl-own (e.g. git.example.org,registry.example.org)")
	dryRun := fs.Bool("dry-run", false, "plan only; push nothing, open nothing")
	baseBranch := fs.String("base", "", "plan and branch from this branch instead of the project's default branch")
	pkg := fs.String("package", "", "narrow the run to one external package, datasource:name (e.g. npm:lodash), with a fresh lookup for it - the advisory watch's targeted run; with --project or --autodiscover")
	coverage := fs.Bool("coverage", coverageFromEnv(os.Getenv), "scan each checkout for pinned versions nothing updates; the plan records them and the dashboard lists them (default from PINUP_COVERAGE)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *pkg != "" {
		ds, name, ok := strings.Cut(*pkg, ":")
		if !ok || ds == "" || name == "" {
			return fmt.Errorf("run: --package wants datasource:name, got %q", *pkg)
		}
		if *released != "" || *repoDir != "" {
			return fmt.Errorf("run: --package goes with --project or --autodiscover")
		}
		*pkg = ds + "|" + name
	}
	if *cfgPath == "" {
		return fmt.Errorf("run: --config is required")
	}
	chosen := 0
	for _, v := range []string{*repoDir, *project, *autodiscover, *released} {
		if v != "" {
			chosen++
		}
	}
	// --released takes --autodiscover as a restriction on its consumers:
	// the fast lane of a live partition acts on the projects that are
	// live and leaves the others to the dry run. Elsewhere the four are
	// exclusive.
	if *released != "" && *autodiscover != "" {
		chosen--
	}
	if chosen != 1 {
		return fmt.Errorf("run: exactly one of --repo, --project, --autodiscover and --released is required (--released may add --autodiscover as a filter)")
	}
	if *indexPath == "" && *cachePath != "" {
		*indexPath = filepath.Join(filepath.Dir(*cachePath), "consumers.json")
	}
	env, err := platformFromEnv(os.Getenv)
	if err != nil {
		return err
	}
	if env.Host == "" {
		return fmt.Errorf("run: the GitLab instance is not known; set PINUP_GITLAB_URL or CI_SERVER_URL")
	}
	// A dry run commits nothing, so it needs no author and no key; the
	// shadow phase runs that way with none provisioned.
	identity, signing, err := gitIdentityFromEnv(os.Getenv)
	if err != nil && !*dryRun {
		return err
	}
	ctx := context.Background()
	now := time.Now()

	platform := wire.Platform(env.Kind, env.URL, env.Token, env.Header)

	runnerProj := runnerProject(os.Getenv, *cfgPath)
	local, runnerDefault, cleanup, err := runnerConfig(ctx, platform, *cfgPath)
	if err != nil {
		return err
	}
	defer cleanup()
	*cfgPath = local

	var store lookup.Cache
	if *cachePath != "" {
		s, err := cache.Open(*cachePath)
		if err != nil {
			return fmt.Errorf("cache: %w", err)
		}
		defer s.Close()
		store = s
	}
	feed, err := privateFeed(os.Getenv, httpClient(env))
	if err != nil {
		return err
	}
	one := &runOptions{
		private: feed,
		charts:  &repoadv.Client{HTTP: httpClient(env)},
		cfgPath: *cfgPath, runnerDefault: runnerDefault, runnerProject: runnerProj, cache: store, cacheTTL: *cacheTTL, cacheTTLOwn: *cacheTTLOwn, ownHosts: splitHosts(*ownHosts), dryRun: *dryRun, env: env, pkg: *pkg,
		client: httpClient(env), identity: identity, signing: signing, platform: platform, now: now, base: *baseBranch,
		dashboardTitle: os.Getenv("PINUP_DASHBOARD_TITLE"),
		jobURL:         os.Getenv("CI_JOB_URL"),
		coverage:       *coverage,
	}
	if !*dryRun {
		one.isolate = taskIsolation(os.Getenv, errw, *cachePath, *indexPath)
		one.taskSlots = taskSlots(os.Getenv)
	}
	dsOpts, err := datasourceOptions(env, os.Getenv)
	if err != nil {
		return err
	}
	one.datasources = wire.Datasources(one.client, dsOpts)
	one.dsOptions = dsOpts
	if *indexPath != "" {
		// Several indexes - a pattern, or a comma-separated list - are
		// read and merged, never written: the partitions each write
		// their own, and the fast lane reads them all.
		idx, err := report.LoadIndexes(strings.Split(*indexPath, ",")...)
		if err != nil {
			return fmt.Errorf("index: %w", err)
		}
		one.index, one.indexPath, one.indexPattern = idx, *indexPath, *indexPath
		if report.IsPattern(*indexPath) {
			if *released == "" {
				return fmt.Errorf("index: %s names several indexes, which a run that records cannot write; name one file", *indexPath)
			}
			one.indexPath = ""
		}
	}

	if *released != "" {
		var only *glob.Set
		if *autodiscover != "" {
			var patterns []string
			if err := json.Unmarshal([]byte(*autodiscover), &patterns); err != nil {
				return fmt.Errorf("--autodiscover: %w", err)
			}
			only = glob.NewSet(patterns)
		}
		return runReleased(ctx, one, *released, only, *reportPath, out, errw)
	}

	if *autodiscover != "" {
		var patterns []string
		if err := json.Unmarshal([]byte(*autodiscover), &patterns); err != nil {
			return fmt.Errorf("--autodiscover: %w", err)
		}
		all, err := platform.ListProjects(ctx)
		if err != nil {
			return fmt.Errorf("run: listing projects: %w", err)
		}
		filter := glob.NewSet(patterns)
		var selected []string
		for _, p := range all {
			if filter.Match(p) {
				selected = append(selected, p)
			}
		}
		fmt.Fprintf(errw, "autodiscover: %d of %d projects match\n", len(selected), len(all))
		if len(selected) == 0 {
			return fmt.Errorf("run: --autodiscover matched no project; a partition that scans nothing is a broken partition")
		}
		failed := runEach(ctx, one, selected, repositoryConcurrency(os.Getenv), *reportPath, out, errw)
		reportSkipped(one, len(selected), out)
		if failed > 0 {
			return fmt.Errorf("run: %d of %d projects failed", failed, len(selected))
		}
		return dashboardFailures(one)
	}
	if err := runProject(ctx, one, *project, *repoDir, *reportPath, out, errw); err != nil {
		return err
	}
	return dashboardFailures(one)
}

// exitDashboard is the exit status of a run that did everything but write
// a dashboard. The runner's jobs allow it (allow_failure: exit_codes), so
// the job shows as passed with a warning: not red, as a failed project
// is, and not green either. Until this change the refusal was one warning line
// in a green job; devops/rpm-packages' dashboard went unwritten for two
// weeks on it (GitLab answered 400, description too long) and nobody saw.
const exitDashboard = 3

// exitError carries an exit status other than 1 out to main.
type exitError struct {
	code int
	msg  string
}

func (e *exitError) Error() string { return e.msg }

// dashboardFailures is the run's verdict on its dashboards: nil when every
// one was written, an exitError with exitDashboard when one was not.
func dashboardFailures(o *runOptions) error {
	if n := o.dashboardFailed.Load(); n > 0 {
		return &exitError{code: exitDashboard, msg: fmt.Sprintf("run: %d dashboard(s) could not be written; the ticked boxes there are not read until they are", n)}
	}
	return nil
}

// runEach runs the projects, up to parallel at a time, and returns how many
// failed. Every project has its own checkout and report; the lookup cache
// and the consumer index are shared, the cache through bbolt's own
// locking, the index through runOptions.indexMu. Measured before this: a
// partition of 67 repositories took 746 s one after the other, 393 s of it
// waiting on clones - time in which the runner's other cores sat idle.
func runEach(ctx context.Context, o *runOptions, projects []string, parallel int, reportPath string, out, errw io.Writer) int {
	return forEach(projects, parallel, func(p string, pout, perr io.Writer) error {
		return runProject(ctx, o, p, "", reportPath, pout, perr)
	}, out, errw)
}

// forEach calls run for every project, up to parallel at a time, reports
// each failure on errw and returns how many there were. Every project
// writes to buffers of its own, flushed together when it is done: eight
// repositories' warnings and summaries interleaved line by line is a log
// nobody can read.
func forEach(projects []string, parallel int, run func(string, io.Writer, io.Writer) error, out, errw io.Writer) int {
	if parallel < 1 {
		parallel = 1
	}
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		failed int
	)
	work := make(chan string)
	for range parallel {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range work {
				var pout, perr bytes.Buffer
				err := run(p, &pout, &perr)
				mu.Lock()
				_, _ = io.Copy(out, &pout)
				_, _ = io.Copy(errw, &perr)
				if err != nil {
					failed++
					fmt.Fprintf(errw, "%s: %v\n", p, err)
				}
				mu.Unlock()
			}
		}()
	}
	for _, p := range projects {
		work <- p
	}
	close(work)
	wg.Wait()
	return failed
}

// rebaseSet is the branches the dashboard asked to push again.
func rebaseSet(c report.Checks) map[string]bool {
	out := map[string]bool{}
	for b := range c.Rebase {
		out[b] = true
	}
	for b := range c.Retry {
		out[b] = true
	}
	if c.RebaseAll {
		out["*"] = true
	}
	return out
}

// holdGroupsInNarrowedRun leaves an OPEN group merge request to the runs
// that see the whole group. A narrowed run plans one package; rewriting a
// group branch that already carries other members' updates would drop them
// (2026-09-26: the php-runtime fast lane rebuilt the sites' apk group with
// the runtime alone). A group branch with no open request has nothing to
// lose, and holding it too meant the fast lane delivered nothing for a
// grouped package at all (2026-09-27: structured-content 2.11.3, group
// "first-party composer packages", waited for the next wave). open is the
// set of source branches with an open request.
//
// whole names the open group branches widenOpenGroups planned with every
// member (2026-10-03); they are written. The hold remains for the branches
// the widening could not plan whole - a failed lookup, a failed plan.
func holdGroupsInNarrowedRun(o *runOptions, plan *model.Plan, open, whole map[string]bool) {
	if o.pkg == "" && o.released == "" {
		return
	}
	for i := range plan.Branches {
		b := &plan.Branches[i]
		if b.GroupName == "" || b.SuppressedBy != "" || !open[b.Name] || whole[b.Name] {
			continue
		}
		holdBranch(b, plan.Updates, model.Block{
			Reason: model.BlockNarrowedRun, Org: model.Origin{Source: "pinup", Rule: model.NoRule},
			Note: "a run narrowed to one package sees only part of the group " + b.GroupName + "; the full scan writes the branch",
		})
	}
}

// publishDashboard renders the dashboard for the plan and what the run did
// and writes it: to the issue in a live run, beside the report in a dry
// run, where the shadow phase can read what the issue would say.
//
// A run narrowed to one package - the fast lane, --package - leaves the
// dashboard alone. Its plan looks up that package and marks every other
// dependency "not the released package", and written to the issue that
// replaced the repository's list with skip lines until the next full run
// (measured 2026-09-26: composed-default-pipelines' dashboard read so after
// each component release, and its pending approval for test-tools 4 was
// gone from it). The full scan and the push runs keep it current.
func publishDashboard(ctx context.Context, o *runOptions, platform publish.Platform, proj publish.Project, plan *model.Plan, outcomes []runner.Outcome, reportPath, project string, out, errw io.Writer) error {
	if o.pkg != "" || o.released != "" {
		return nil
	}
	states := map[string]report.BranchState{}
	for _, oc := range outcomes {
		states[oc.Branch] = report.BranchState{Action: oc.Action, MRIID: oc.MRIID, Message: oc.Message}
	}
	// Under every prefix the plan names: during a rename the dashboard
	// lists the requests still open under the old one.
	all, err := platform.OpenMergeRequests(ctx, proj, "")
	if err != nil {
		return err
	}
	prefixes := plan.Branching.Prefixes()
	if len(prefixes) == 0 {
		prefixes = []string{"renovate/"}
	}
	var open []publish.MergeRequest
	for _, m := range all {
		if slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(m.SourceBranch, p) }) {
			open = append(open, m)
		}
	}
	fitted := report.DashboardWithin(plan, states, open, o.now, report.DashboardBudget{
		Bytes:    dashboardBudget(platform.Name()),
		FullList: fullListAt(o.jobURL, reportPath, project),
	})
	if fitted.Detail != report.DetailFull {
		fmt.Fprintf(errw, "warning: %s: dashboard is %d bytes at full detail, over the budget of %d; written with detected dependencies %s (%d bytes)\n",
			proj.Path, fitted.Untrimmed, dashboardBudget(platform.Name()), fitted.Detail, len(fitted.Body))
	}
	body := fitted.Body
	if o.dryRun {
		if reportPath == "" {
			return nil
		}
		path := reportPath
		if project != "" && strings.Contains(reportPath, "%s") {
			path = fmt.Sprintf(reportPath, strings.ReplaceAll(project, "/", "-"))
		}
		return os.WriteFile(strings.TrimSuffix(path, ".json")+".dashboard.md", []byte(body), 0o644)
	}
	issue, changed, err := platform.UpsertIssue(ctx, proj, dashboardTitle(func(string) string { return o.dashboardTitle }, plan.Dashboard.Title), body, []string{"pinup"})
	if err != nil {
		return err
	}
	if changed {
		fmt.Fprintf(out, "%s: dashboard #%d updated\n", proj.Path, issue.IID)
	}
	return nil
}

// dashboardBudget is the most a dashboard may carry on the platform, in
// bytes, with a tenth to spare. GitLab refuses an issue description over
// 1 MiB (1048576 bytes); GitHub a body over 65536 characters, and a
// character is at least a byte, so a byte budget under it holds for both
// counts.
func dashboardBudget(platform string) int {
	if platform == github.Name {
		return 60000
	}
	return 900 << 10
}

// fullListAt names where the full dependency list of a condensed dashboard
// is: the plan report, in the job's artifacts when the run is a CI job.
func fullListAt(jobURL, reportPath, project string) string {
	if reportPath == "" {
		return "the plan (`pinup whatif --report`)"
	}
	path := reportPath
	if project != "" && strings.Contains(reportPath, "%s") {
		path = fmt.Sprintf(reportPath, strings.ReplaceAll(project, "/", "-"))
	}
	if jobURL == "" {
		return "the plan report `" + path + "`"
	}
	return fmt.Sprintf("the plan report `%s` in the [job's artifacts](%s/artifacts/browse)", path, jobURL)
}

// writeDashboard publishes the dashboard and, when the platform refuses
// it, says so where it is seen: an error line in the log, a warning in the
// plan report, and the run's exit status (exitDashboard). The project's
// branches stand; the run goes on.
func writeDashboard(ctx context.Context, o *runOptions, platform publish.Platform, proj publish.Project, plan *model.Plan, outcomes []runner.Outcome, reportPath, project string, out, errw io.Writer) {
	err := publishDashboard(ctx, o, platform, proj, plan, outcomes, reportPath, project, out, errw)
	if err == nil {
		return
	}
	o.dashboardFailed.Add(1)
	fmt.Fprintf(errw, "error: %s: dashboard not written: %v\n", proj.Path, err)
	plan.Warnings = append(plan.Warnings, model.Warning{Stage: "publish", Msg: "dashboard not written: " + err.Error()})
}

// runOptions is what every project in one invocation shares.
type runOptions struct {
	cfgPath       string
	runnerDefault string
	// private is the installation's advisory feed (PINUP_PRIVATE_ADVISORIES).
	private *osv.PrivateFeed
	// charts reads GitHub repository advisories for the whole run: a
	// repository several projects' charts name is read once.
	charts        *repoadv.Client
	runnerProject string
	cache         lookup.Cache
	cacheTTL      time.Duration
	cacheTTLOwn   time.Duration
	ownHosts      []string
	dryRun        bool
	env           platformEnv
	// client is the one HTTP client every project's lookups share: its
	// per-host concurrency limits and retry state are the job's, not a
	// repository's.
	client *httpx.Client
	// datasources, when set, replaces the wired registry: a test hands in
	// a canned one and proves the live path without a network.
	datasources lookup.Registry
	dsOptions   wire.DatasourceOptions
	identity    git.Identity
	signing     git.Signing
	platform    publish.Platform
	now         time.Time
	// dashboardTitle is PINUP_DASHBOARD_TITLE, the operator's override of
	// the configuration's dependencyDashboardTitle; empty means the
	// configuration names the issue (see dashboardTitle in env.go).
	dashboardTitle string
	// jobURL is CI_JOB_URL, where a condensed dashboard points for the
	// full list; empty outside CI.
	jobURL string
	// dashboardFailed counts the dashboards the run could not write.
	dashboardFailed atomic.Int32
	// projectsSkipped counts the projects the run skipped as a whole
	// (skipReason): not failed, and named in the summary.
	projectsSkipped atomic.Int32
	// index is the consumer index, updated after every plan; nil means
	// none is kept. indexMu serialises the projects that feed it.
	index     *report.Index
	indexMu   sync.Mutex
	indexPath string
	// indexPattern is what --index named: indexPath, or the several
	// indexes a fast-lane run read and does not write.
	indexPattern string
	// released narrows a run to one dependency; see whatifOptions.
	released string
	// pkg narrows a run to one external package, "datasource|name".
	pkg string
	// isolate is how every task of the process runs; see taskIsolation.
	isolate *isolation
	// taskSlots is shared by every repository of the process: how many
	// tasks may run at once; see taskSlots.
	taskSlots chan struct{}
	// base, when set, replaces the project's default branch as the
	// branch the run reads and branches from.
	base string
	// coverage is --coverage: every project's plan records the pins
	// nothing updates. A narrowed run (the fast lane, --package) looks at
	// one dependency and skips it.
	coverage bool
}

// runReleased is the fast lane. The consumers come from the index the
// scheduled runs maintain - no search, no clone of the estate - and a
// package nobody is known to consume is a no-op, not a full scan: the run
// that is too broad is what queued the Renovate runner's triggers for a
// day. A package@version seen within the last hour is not run again; 36
// triggers for 16 packages are 16 runs.
func runReleased(ctx context.Context, o *runOptions, spec string, only *glob.Set, reportPath string, out, errw io.Writer) error {
	path, version, _ := strings.Cut(spec, "@")
	if o.index == nil {
		return fmt.Errorf("run --released needs the consumer index: pass --cache or --index")
	}
	// The debounce record lives beside the index - beside the first of
	// several, when the run reads a merged set it does not write.
	seenPath := filepath.Join(filepath.Dir(strings.Split(o.indexPattern, ",")[0]), "released.json")
	if seenRecently(seenPath, spec, o.now) {
		fmt.Fprintf(out, "%s: already run within the hour; skipped\n", spec)
		return nil
	}
	consumers := o.index.ConsumersOf(path)
	if len(consumers) == 0 {
		fmt.Fprintf(out, "%s: no known consumer in the index (%d repositories indexed); nothing to do\n", path, len(o.index.Repositories))
		return nil
	}
	if only != nil {
		all := consumers
		consumers = consumers[:0:0]
		for _, c := range all {
			if only.Match(c) {
				consumers = append(consumers, c)
			}
		}
		fmt.Fprintf(errw, "fast lane: %s%s has %d consumers, %d within the filter\n", path, atVersion(version), len(all), len(consumers))
		if len(consumers) == 0 {
			fmt.Fprintf(out, "%s: no consumer within the filter; nothing to do\n", path)
			return nil
		}
	} else {
		fmt.Fprintf(errw, "fast lane: %s%s has %d consumers\n", path, atVersion(version), len(consumers))
	}
	consumers = skipFloatingMajors(o.index, path, version, consumers, errw)
	if len(consumers) == 0 {
		fmt.Fprintf(out, "%s: every consumer follows the release by its floating major; nothing to do\n", path)
		return nil
	}
	consumers = skipGoneProjects(ctx, o.platform, consumers, errw)
	if len(consumers) == 0 {
		fmt.Fprintf(out, "%s: no consumer is a live project any more; nothing to do\n", path)
		return nil
	}
	o.released = path
	failed := 0
	failed = runEach(ctx, o, consumers, repositoryConcurrency(os.Getenv), reportPath, out, errw)
	reportSkipped(o, len(consumers), out)
	if failed > 0 {
		return fmt.Errorf("run: %d of %d consumers failed", failed, len(consumers))
	}
	// Only a run that went through counts as done; a failed one may be
	// retried by the next trigger.
	if !o.dryRun {
		if err := markSeen(seenPath, spec, o.now); err != nil {
			// The run is done; only the debounce is lost, and the next
			// trigger for the same release would run again. Say so.
			fmt.Fprintf(errw, "warning: debounce record: %v\n", err)
		}
	}
	return nil
}

// skipFloatingMajors leaves out the consumers that refer to the release
// only by a floating major that already admits it (report.FloatingMajor),
// before anything is cloned: such a run plans nothing - GitLab resolves
// `component@2` to the newest 2.x itself - and cost a clone, a lookup and
// a plan per consumer (2026-10-23: 155 of 158 for composed-default-pipelines,
// fourteen minutes per release). Each one is named in the log with the
// reason; a consumer with an exact pin, or one the index cannot vouch for,
// is run as before.
func skipFloatingMajors(idx *report.Index, path, version string, consumers []string, errw io.Writer) []string {
	var kept, skipped []string
	major := ""
	for _, c := range consumers {
		if m, ok := idx.FloatingMajor(c, path, version); ok {
			major = m
			skipped = append(skipped, c)
			continue
		}
		kept = append(kept, c)
	}
	if len(skipped) == 0 {
		return consumers
	}
	fmt.Fprintf(errw, "fast lane: %d of %d consumers refer to %s only as @%s, which GitLab already resolves to %s; skipped, %d to run\n", len(skipped), len(consumers), path, major, version, len(kept))
	for _, c := range skipped {
		fmt.Fprintf(errw, "  skipped %s: floating major @%s\n", c, major)
	}
	return kept
}

// skipGoneProjects leaves out the consumers the platform no longer lists as
// live projects of the token: archived, moved or deleted since the index
// recorded them. Autodiscovery never sees such a project (ListProjects asks
// for archived=false), but the index outlives the archiving, and the fast
// lane would clone it, fail to push and count the release as failed, so the
// next trigger tried again (development/moselwal/ai-workflows, archived
// after its re-homing of 2026-10-13). A list that cannot be read, or reads
// empty, vouches for nothing: every consumer is run, as before.
func skipGoneProjects(ctx context.Context, platform publish.Platform, consumers []string, errw io.Writer) []string {
	live, err := platform.ListProjects(ctx)
	if err != nil {
		fmt.Fprintf(errw, "fast lane: cannot list the live projects (%v); every consumer is run\n", err)
		return consumers
	}
	if len(live) == 0 {
		fmt.Fprintf(errw, "fast lane: the platform lists no live project; every consumer is run\n")
		return consumers
	}
	var kept, gone []string
	for _, c := range consumers {
		if slices.Contains(live, c) {
			kept = append(kept, c)
		} else {
			gone = append(gone, c)
		}
	}
	for _, c := range gone {
		fmt.Fprintf(errw, "  skipped %s: not a live project (archived, moved or deleted)\n", c)
	}
	return kept
}

func atVersion(v string) string {
	if v == "" {
		return ""
	}
	return "@" + v
}

// seenRecently and markSeen keep the debounce record: spec -> last run.
func seenRecently(path, spec string, now time.Time) bool {
	seen := map[string]time.Time{}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &seen)
	}
	t, ok := seen[spec]
	return ok && now.Sub(t) < time.Hour
}

func markSeen(path, spec string, now time.Time) error {
	seen := map[string]time.Time{}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &seen)
	}
	for k, t := range seen {
		if now.Sub(t) > 24*time.Hour {
			delete(seen, k)
		}
	}
	seen[spec] = now.UTC()
	raw, err := json.MarshalIndent(seen, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

// runProject plans and executes one project, given as a path to clone or
// as an existing checkout.
func runProject(ctx context.Context, o *runOptions, project, repoDir, reportPath string, out, errw io.Writer) error {
	// Phase timings on the summary line: where a slow run spends its
	// minutes is the first thing anyone reading a job log wants to know.
	phase := time.Now()
	var took []string
	lap := func(name string) {
		took = append(took, fmt.Sprintf("%s %s", name, time.Since(phase).Round(100*time.Millisecond)))
		phase = time.Now()
	}

	repo, repoName, cleanup, err := checkout(ctx, o, project, repoDir)
	if err != nil {
		return err
	}
	defer cleanup()
	lap("clone")
	proj, err := o.platform.Project(ctx, repoName)
	if err != nil {
		return fmt.Errorf("run: %w", err)
	}
	lap("project")
	if reason := skipReason(proj); reason != "" {
		return skipProject(o, proj, reason, reportPath, project, out)
	}
	if o.base != "" {
		proj.DefaultBranch = o.base
	}

	opts, err := planOptions(ctx, o, repo, proj, errw)
	if err != nil {
		return err
	}
	plan, err := whatif(ctx, opts)
	if err != nil {
		return err
	}
	lap("plan")
	recordIndex(o, proj, plan, errw)
	if o.pkg != "" || o.released != "" {
		// Unknown is open: a failed listing holds every group branch, the
		// behaviour before the listing was asked for.
		open := map[string]bool{}
		mrs, err := o.platform.OpenMergeRequests(ctx, proj, "")
		for i := range plan.Branches {
			open[plan.Branches[i].Name] = err != nil
		}
		for _, m := range mrs {
			open[m.SourceBranch] = true
		}
		var whole map[string]bool
		plan, whole = widenOpenGroups(ctx, opts, plan, open, errw)
		holdGroupsInNarrowedRun(o, plan, open, whole)
	}

	var outcomes []runner.Outcome
	if !o.dryRun {
		outcomes, err = runner.Execute(ctx, plan, runner.Options{
			Repo: repo, Remote: "origin", Base: proj.DefaultBranch, Identity: o.identity, Signing: o.signing,
			Platform: o.platform, Project: proj,
			Footer:                 "This merge request was generated by pinup.",
			HourlyLimit:            plan.Limits.PRHourlyLimit,
			ConcurrentLimit:        plan.Limits.PRConcurrentLimit,
			ConcurrentIgnoreLabels: plan.Limits.PRConcurrentLimitIgnoreLabels,
			RebaseWhen:             plan.Limits.RebaseWhen,
			RebaseFailedSecurity:   !plan.Limits.NoRebaseFailedSecurity,
			Now:                    o.now,
			Clock:                  time.Now,
			MergeWatch:             o.platform.Name() == gitlab.Name,
			Prune:                  o.pkg == "" && o.released == "",
			Tasks:                  plugin.TaskRunner{Runner: taskRunner(os.Getenv, o.isolate, cmp.Or(project, repoDir), o.taskSlots)},
			Sleep:                  time.Sleep,
			Rebase:                 rebaseSet(*opts.checksRead),
			LockedVersions:         wire.LockedVersions,
		})
		if err != nil {
			return err
		}
	}
	if plan.Dashboard.Enabled {
		writeDashboard(ctx, o, o.platform, proj, plan, outcomes, reportPath, project, out, errw)
	}
	if err := writeReport(reportPath, project, plan); err != nil {
		return err
	}
	lap("publish")
	summarise(out, errw, proj.Path, plan, outcomes, took)
	return narrowedRunFailure(o, proj.Path, outcomes)
}

// skipReason is why a project is skipped as a whole, or "": merge requests
// switched off, or a repository with nothing in it. Both come from the
// project answer the run reads anyway. Until 2027-01-01 such a project ran
// on, the merge-request listing answered 403, and the project - and the
// partition job with it - failed on every attempt, for a project pinup has
// nothing to do in. Every other 403 stays an error.
func skipReason(proj publish.Project) model.SkipReason {
	switch {
	case proj.EmptyRepository:
		return model.SkipEmptyRepository
	case proj.MergeRequestsDisabled:
		return model.SkipMergeRequestsDisabled
	}
	return ""
}

// skipProject records a skipped project: one `skipped <project>: <reason>`
// line, the run's count, and a report that says so - no dependencies, no
// updates, stats.projectsSkipped 1 - so that the partition's reports count
// it. Not a failure.
func skipProject(o *runOptions, proj publish.Project, reason model.SkipReason, reportPath, project string, out io.Writer) error {
	o.projectsSkipped.Add(1)
	fmt.Fprintf(out, "skipped %s: %s\n", proj.Path, reason)
	plan := &model.Plan{
		SchemaVersion: model.SchemaVersion,
		PinupVersion:  version,
		GeneratedAt:   o.now.UTC(),
		Repo:          model.RepoRef{Path: proj.Path},
		Skipped:       reason,
		Stats:         model.Stats{ProjectsSkipped: 1},
	}
	return writeReport(reportPath, project, plan)
}

// reportSkipped prints the run's count of skipped projects, when there is
// one.
func reportSkipped(o *runOptions, total int, out io.Writer) {
	if n := o.projectsSkipped.Load(); n > 0 {
		fmt.Fprintf(out, "run: %d of %d projects skipped (merge requests disabled or empty repository), not failed\n", n, total)
	}
}

// narrowedRunFailure turns a branch that failed to publish into a failed
// project - in a narrowed run only. A full run puts the failure on the
// dashboard, where it stays until fixed. A narrowed run (the fast lane,
// --package) leaves the dashboard alone, so there the failure was a warning
// line in a green job and nothing else: on 2026-10-13 the fast lane for a
// bridge fix could not refresh composer.lock in any installation (a locked
// package had a security advisory, and composer refused to resolve), the job
// stayed green, no merge request appeared, and the release sat unshipped
// with nobody told. Failing the project makes the job red, and keeps the
// release out of the debounce record so the next trigger tries again.
func narrowedRunFailure(o *runOptions, project string, outcomes []runner.Outcome) error {
	if o.pkg == "" && o.released == "" {
		return nil
	}
	var failed []string
	for _, oc := range outcomes {
		if oc.Action == "failed" {
			failed = append(failed, oc.Branch+": "+oc.Message)
		}
	}
	if len(failed) == 0 {
		return nil
	}
	return fmt.Errorf("run: %s: %d branch(es) failed to publish: %s", project, len(failed), strings.Join(failed, "; "))
}

// checkout is the repository the run works on: a fresh blobless clone of
// project through the binary's own askpass, or the checkout at repoDir.
// cleanup removes what was cloned.
func checkout(ctx context.Context, o *runOptions, project, repoDir string) (repo *git.Repo, name string, cleanup func(), err error) {
	cleanup = func() {}
	if project == "" {
		repo, err = git.Open(repoDir)
		if err != nil {
			return nil, "", cleanup, err
		}
		return repo, strings.TrimSuffix(filepath.Base(repoDir), ".git"), cleanup, nil
	}
	dir, err := os.MkdirTemp("", "pinup-run-")
	if err != nil {
		return nil, "", cleanup, err
	}
	cleanup = func() { os.RemoveAll(dir) }
	self, err := os.Executable()
	if err != nil {
		return nil, "", cleanup, err
	}
	gitEnv := []string{"GIT_ASKPASS=" + self, "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_PARAMETERS='credential.helper='"}
	repo, err = git.Clone(ctx, o.env.URL+"/"+project+".git", filepath.Join(dir, "repo"), git.CloneOptions{Blobless: true}, gitEnv)
	if err != nil {
		return nil, "", cleanup, err
	}
	repo.Env = gitEnv
	if o.base != "" {
		if err := repo.Fetch(ctx, "origin", o.base); err != nil {
			return nil, "", cleanup, err
		}
		if err := repo.Checkout(ctx, o.base, "origin/"+o.base); err != nil {
			return nil, "", cleanup, err
		}
	}
	return repo, project, cleanup, nil
}

// planOptions is everything whatif needs for one project: the shared
// registry, cache and client, the dashboard's ticked boxes read before
// planning, the advisory checker, the changelog fetcher, the allowlist.
func planOptions(ctx context.Context, o *runOptions, repo *git.Repo, proj publish.Project, errw io.Writer) (whatifOptions, error) {
	opts := whatifOptions{
		Root: repo.Dir, ConfigPath: o.cfgPath, RepoName: proj.Path, Now: o.now,
		Coverage:      o.coverage && o.released == "" && o.pkg == "",
		Datasources:   o.datasources,
		Cache:         o.cache,
		CacheTTL:      o.cacheTTL,
		CacheTTLOwn:   o.cacheTTLOwn,
		OwnHosts:      o.ownHosts,
		Presets:       preset.Remote{Reader: o.platform, Ctx: ctx, Parse: config.ParsePreset},
		Released:      o.released,
		Package:       o.pkg,
		RunnerDefault: o.runnerDefault,
		RunnerProject: o.runnerProject,
	}
	opts.CustomDatasources = customDatasourcesHook(o.client, o.dsOptions)
	opts.Fetch = fetchWith(o.client)
	if o.platform != nil {
		opts.ReadArtifact = o.platform.ReadArtifact
	}
	opts.checksRead = new(report.Checks)
	// The dashboard's ticked boxes, read before planning: an approval, a
	// window or a release age lifted by a person, a rebase asked for.
	if !o.dryRun {
		// Read once the configuration has named the issue: the title is
		// resolved per repository, and a read under another name finds
		// nothing and lifts nothing.
		opts.ReadChecks = func(configured string) (report.Checks, bool) {
			title := dashboardTitle(func(string) string { return o.dashboardTitle }, configured)
			_, body, ok, err := o.platform.ReadIssue(ctx, proj, title)
			if err != nil {
				fmt.Fprintf(errw, "warning: %s: dashboard: %v\n", proj.Path, err)
				return report.Checks{}, false
			}
			if !ok {
				return report.Checks{}, false
			}
			return report.ParseChecks(body), true
		}
		// The open requests, read before planning too: a branch that has
		// one is kept current outside its schedule window, and one open
		// under branchPrefixOld is adopted. Every prefix, because the
		// configuration that names them is not resolved yet.
		if open, err := o.platform.OpenMergeRequests(ctx, proj, ""); err != nil {
			fmt.Fprintf(errw, "warning: %s: open merge requests: %v\n", proj.Path, err)
		} else {
			opts.Open = map[string]bool{}
			for _, m := range open {
				if m.State == "opened" {
					opts.Open[m.SourceBranch] = true
				}
			}
		}
	}
	advisories := &osv.Client{}
	if o.cache != nil {
		advisories.Store = advisoryStore{cache: o.cache, now: o.now, warn: func(m string) { fmt.Fprintf(errw, "warning: %s: %s\n", proj.Path, m) }}
	}
	opts.Advisories = advisorySources{osv: advisories, packagist: &packagistadv.Client{}, private: o.private}
	exploited := &kev.Client{HTTP: o.client}
	if o.cache != nil {
		exploited.Store = kevStore{cache: o.cache, warn: func(m string) { fmt.Fprintf(errw, "warning: %s: %s\n", proj.Path, m) }}
	}
	opts.Exploited = exploited
	opts.Analyzers = wire.Analyzers(o.client, o.datasources)
	notes := &changelog.Fetcher{Client: o.client, GitLabURL: o.env.gitLabURL(), TTL: changelogTTL, Now: o.now, MaxBody: noteBodyLimit}
	if o.cache != nil {
		notes.Cache = o.cache
	}
	opts.Changelog = notes
	cves := &cvelist.Client{HTTP: o.client, Now: o.now}
	if o.cache != nil {
		cves.Store = kevStore{cache: o.cache, what: "CVE record", warn: func(m string) { fmt.Fprintf(errw, "warning: %s: %s\n", proj.Path, m) }}
	}
	opts.Upstream = &upstreamSources{osv: advisories, notes: notes, cves: cves}
	if o.charts != nil {
		opts.ChartAdvisories = o.charts
	}
	opts.LookPath = exec.LookPath
	var err error
	if opts.AllowedCommands, err = allowedCommands(os.Getenv); err != nil {
		return opts, err
	}
	return opts, nil
}

// recordIndex feeds the consumer index. Every full plan feeds it; a
// fast-lane plan sees one dependency and must not overwrite what the
// repository has.
func recordIndex(o *runOptions, proj publish.Project, plan *model.Plan, errw io.Writer) {
	if o.index == nil || o.indexPath == "" || o.released != "" || o.pkg != "" {
		return
	}
	o.indexMu.Lock()
	o.index.Record(proj.Path, plan, o.now)
	err := o.index.Save(o.indexPath)
	o.indexMu.Unlock()
	if err != nil {
		fmt.Fprintf(errw, "warning: index: %v\n", err)
	}
}

// writeReport writes the plan and its markdown beside it. Several projects
// write several reports: the path gains the project's path with slashes
// folded when it is not one project.
func writeReport(reportPath, project string, plan *model.Plan) error {
	if reportPath == "" {
		return nil
	}
	path := reportPath
	if project != "" && strings.Contains(reportPath, "%s") {
		path = fmt.Sprintf(reportPath, strings.ReplaceAll(project, "/", "-"))
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := writeMarkdown(path, plan); err != nil {
		return err
	}
	return model.WritePlan(f, plan)
}

// summarise writes the project's line, one line per outcome, and the
// warnings a person running the job should see.
func summarise(out, errw io.Writer, path string, plan *model.Plan, outcomes []runner.Outcome, took []string) {
	fmt.Fprintf(out, "%s: %d dependencies, %d updates (%d held), %d branches [%s]\n",
		path, plan.Stats.DepsExtracted, plan.Stats.UpdatesFound, plan.Stats.UpdatesBlocked, plan.Stats.BranchesPlanned, strings.Join(took, ", "))
	for _, o := range outcomes {
		line := fmt.Sprintf("  %-9s %s", o.Action, o.Branch)
		if o.MRIID != 0 {
			line += fmt.Sprintf(" !%d", o.MRIID)
		}
		if o.Message != "" && o.Message != "[]" {
			line += "  " + o.Message
		}
		fmt.Fprintln(out, line)
	}
	// Every security request rebaseFailedSecurity judged, rebuilt or not,
	// with the reason, and the count on one line.
	judged, rebuilt := 0, 0
	for _, o := range outcomes {
		if o.RedRebase == "" {
			continue
		}
		judged++
		verdict := "kept"
		if o.RedRebased {
			verdict, rebuilt = "rebuilt", rebuilt+1
		}
		fmt.Fprintf(out, "  failed-security %s %s !%d: %s\n", verdict, o.Branch, o.MRIID, o.RedRebase)
	}
	if judged > 0 {
		fmt.Fprintf(out, "  failed security requests: %d judged, %d rebuilt onto the default branch\n", judged, rebuilt)
	}
	// Every branch left alone for somebody else's commits, by project and
	// author: a warning, not a failure, and greppable in the job log.
	foreign := 0
	for _, o := range outcomes {
		if len(o.Foreign) == 0 {
			continue
		}
		foreign++
		fmt.Fprintf(out, "  foreign-commits kept %s %s !%d: %s\n", path, o.Branch, o.MRIID, strings.Join(o.Foreign, ", "))
	}
	if foreign > 0 {
		fmt.Fprintf(out, "  foreign commits: %d branch(es) left to their authors, not failed\n", foreign)
	}
	for _, w := range plan.Warnings {
		if w.Stage == "publish" || w.Stage == "apply" || w.Stage == "cache" {
			fmt.Fprintf(errw, "warning: %s: %s\n", w.Stage, w.Msg)
		}
	}
}

// gitIdentityFromEnv reads who commits and how commits are signed:
// PINUP_GIT_NAME / PINUP_GIT_EMAIL, PINUP_SIGNING_FORMAT (ssh or openpgp),
// PINUP_SIGNING_KEY, PINUP_ALLOWED_SIGNERS. Unsigned is allowed only when
// PINUP_SIGNING_FORMAT is the explicit word "none": the estate's merge
// requests show Verified today, and a run that silently stopped signing
// would be a regression nobody asked for.
func gitIdentityFromEnv(getenv func(string) string) (git.Identity, git.Signing, error) {
	id := git.Identity{Name: getenv("PINUP_GIT_NAME"), Email: getenv("PINUP_GIT_EMAIL")}
	if id.Name == "" || id.Email == "" {
		return id, git.Signing{}, fmt.Errorf("PINUP_GIT_NAME and PINUP_GIT_EMAIL must be set: commits need an author")
	}
	format := getenv("PINUP_SIGNING_FORMAT")
	switch format {
	case "none":
		return id, git.Signing{}, nil
	case "ssh", "openpgp":
		s := git.Signing{Format: format, Key: getenv("PINUP_SIGNING_KEY"), AllowedSigners: getenv("PINUP_ALLOWED_SIGNERS")}
		if s.Key == "" {
			return id, s, fmt.Errorf("PINUP_SIGNING_KEY must be set for %s signing", format)
		}
		if format == "ssh" && s.AllowedSigners == "" {
			return id, s, fmt.Errorf("PINUP_ALLOWED_SIGNERS must be set for ssh signing, so the author can be checked against the key")
		}
		return id, s, nil
	}
	return id, git.Signing{}, fmt.Errorf("PINUP_SIGNING_FORMAT must be ssh, openpgp, or the explicit word none")
}

// defaultName is what the aliases resolve to when the run's own file is
// not the project's default: "local>project" means its default.json, and
// a project that keeps the file as YAML says so in PINUP_CONFIG
// (local>project:default.yaml), which then names the alias document too.
var defaultName = "default.json"

// isDefaultName is whether a path is the project's default configuration,
// whichever extension it carries.
func isDefaultName(path string) bool {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base)) == "default" && preset.HasConfigExtension(base)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// configReader reads a file from a project on the platform: what a
// local> configuration is fetched through.
type configReader interface {
	ReadFile(ctx context.Context, project, path, ref string) ([]byte, error)
}

// runnerConfig turns --config into the file a run resolves and the
// runner's default.json the repositories extend as local><project>.
//
// --config may name the runner's file on the platform rather than a path:
// "local>pinup/runner:release-fast". The job that runs pinup against its own
// repository has no checkout of the runner project, and a copy of the file
// would be a second truth. The alias the repositories extend is the
// project's default.json, whichever file of that project the run is
// configured with: release-fast.json extends it too. A local path that is
// not the default finds it beside itself, under whichever extension the
// runner keeps it in.
//
// runnerDefault is empty when --config is the default itself. Without it,
// a file that extends the runner - release-fast.json does - answers its
// own extends and resolves as a cycle; `whatif --config release-fast.json`
// did, until run and whatif shared this function.
//
// platform may be nil when cfgPath is a local path. cleanup removes what
// was fetched.
func runnerConfig(ctx context.Context, platform configReader, cfgPath string) (path, runnerDefault string, cleanup func(), err error) {
	var temp []string
	cleanup = func() {
		for _, f := range temp {
			os.Remove(f)
		}
	}
	if strings.HasPrefix(cfgPath, "local>") {
		if platform == nil {
			return "", "", cleanup, fmt.Errorf("--config %s needs the instance: set PINUP_GITLAB_URL or CI_SERVER_URL", cfgPath)
		}
		local, err := fetchConfig(ctx, platform, cfgPath)
		if err != nil {
			return "", "", cleanup, err
		}
		temp = append(temp, local)
		project, file, _, _ := preset.ParseLocal(strings.TrimPrefix(cfgPath, "local>"))
		if !isDefaultName(file) {
			def, err := fetchConfig(ctx, platform, "local>"+project+":"+defaultName)
			if err != nil {
				cleanup()
				return "", "", func() {}, err
			}
			temp = append(temp, def)
			runnerDefault = def
		}
		return local, runnerDefault, cleanup, nil
	}
	if !isDefaultName(cfgPath) {
		for _, ext := range []string{".json", ".yaml", ".yml", ".jsonc", ".json5"} {
			if def := filepath.Join(filepath.Dir(cfgPath), "default"+ext); fileExists(def) {
				runnerDefault = def
				break
			}
		}
	}
	return cfgPath, runnerDefault, cleanup, nil
}

// fetchConfig fetches a local> configuration through the platform into a
// temporary file, named so provenance still reads as the preset it is.
func fetchConfig(ctx context.Context, platform configReader, name string) (string, error) {
	project, path, ref, err := preset.ParseLocal(strings.TrimPrefix(name, "local>"))
	if err != nil {
		return "", err
	}
	raw, err := platform.ReadFile(ctx, project, path, ref)
	if err != nil {
		return "", fmt.Errorf("run: %s: %w", name, err)
	}
	// The temporary file keeps the fetched file's extension: the parser is
	// chosen by it, and a YAML runner file read as JSON is an error at
	// best.
	f, err := os.CreateTemp("", "pinup-config-*"+filepath.Ext(path))
	if err != nil {
		return "", err
	}
	if _, err := f.Write(raw); err != nil {
		f.Close()
		return "", err
	}
	return f.Name(), f.Close()
}

// splitHosts reads --own-hosts: comma-separated, blanks dropped.
func splitHosts(s string) []string {
	var hosts []string
	for h := range strings.SplitSeq(s, ",") {
		if h = strings.TrimSpace(h); h != "" {
			hosts = append(hosts, h)
		}
	}
	return hosts
}
