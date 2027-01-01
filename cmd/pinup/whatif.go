// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ohartwig/pinup/advise"
	"github.com/ohartwig/pinup/apply"
	"github.com/ohartwig/pinup/cache"
	"github.com/ohartwig/pinup/changelog"
	"github.com/ohartwig/pinup/classify"
	"github.com/ohartwig/pinup/config"
	"github.com/ohartwig/pinup/config/preset"
	"github.com/ohartwig/pinup/cvelist"
	"github.com/ohartwig/pinup/discover"
	"github.com/ohartwig/pinup/extract"
	"github.com/ohartwig/pinup/httpx"
	"github.com/ohartwig/pinup/kev"
	"github.com/ohartwig/pinup/lookup"
	"github.com/ohartwig/pinup/manager/terraform"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/osv"
	"github.com/ohartwig/pinup/packagistadv"
	"github.com/ohartwig/pinup/planner"
	"github.com/ohartwig/pinup/plugin"
	"github.com/ohartwig/pinup/repoadv"
	"github.com/ohartwig/pinup/report"
	"github.com/ohartwig/pinup/rules"
	"github.com/ohartwig/pinup/versioning"
	"github.com/ohartwig/pinup/wire"
)

func cmdWhatif(args []string, out, errw io.Writer) error {
	fs := flag.NewFlagSet("whatif", flag.ContinueOnError)
	fs.SetOutput(errw)
	repo := fs.String("repo", ".", "path to the repository checkout")
	fs.StringVar(repo, "dir", ".", "alias for --repo")
	cfgPath := fs.String("config", "", "configuration file to resolve (required until preset resolution lands)")
	report := fs.String("report", "", "write the plan as JSON to this path instead of stdout")
	name := fs.String("name", "", "repository path to record in the plan, e.g. devops/images/ci-tools")
	cachePath := fs.String("cache", os.Getenv("PINUP_CACHE"), "path of the lookup cache file (bbolt); empty means every lookup is cold")
	cacheTTL := fs.Duration("cache-ttl", time.Hour, "how long a cached lookup counts as fresh")
	nowFlag := fs.String("now", "", "plan as if it were this moment (RFC 3339); schedules and release ages are judged against it")
	coverage := fs.Bool("coverage", coverageFromEnv(os.Getenv), "scan the checkout for pinned versions nothing updates and record them in the plan (default from PINUP_COVERAGE)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	now := time.Now()
	if *nowFlag != "" {
		t, err := time.Parse(time.RFC3339, *nowFlag)
		if err != nil {
			return fmt.Errorf("--now: %w", err)
		}
		now = t
	}
	if *cfgPath == "" {
		return fmt.Errorf("whatif: --config is required")
	}

	env, err := platformFromEnv(os.Getenv)
	if err != nil {
		return err
	}
	project := runnerProject(os.Getenv, *cfgPath)
	var reader configReader
	if env.Host != "" {
		reader = wire.Platform(env.Kind, env.URL, env.Token, env.Header)
	}
	local, runnerDefault, cleanup, err := runnerConfig(context.Background(), reader, *cfgPath)
	if err != nil {
		return fmt.Errorf("whatif: %w", err)
	}
	defer cleanup()
	*cfgPath = local
	client := httpClient(env)
	dsOpts, err := datasourceOptions(env, os.Getenv)
	if err != nil {
		return err
	}
	opts := whatifOptions{
		Root: *repo, Coverage: *coverage, ConfigPath: *cfgPath, RepoName: *name, Now: now,
		Datasources:   wire.Datasources(client, dsOpts),
		CacheTTL:      *cacheTTL,
		RunnerDefault: runnerDefault,
		RunnerProject: project,
	}
	opts.CustomDatasources = customDatasourcesHook(client, dsOpts)
	opts.Fetch = fetchWith(client)
	opts.Analyzers = wire.Analyzers(client, opts.Datasources)
	advisories := &osv.Client{}
	feed, err := privateFeed(os.Getenv, client)
	if err != nil {
		return err
	}
	opts.Advisories = advisorySources{osv: advisories, packagist: &packagistadv.Client{}, private: feed}
	exploited := &kev.Client{HTTP: client}
	opts.Exploited = exploited
	notes := &changelog.Fetcher{Client: client, GitLabURL: env.gitLabURL(), TTL: changelogTTL, Now: now, MaxBody: noteBodyLimit}
	opts.Changelog = notes
	opts.Upstream = &upstreamSources{osv: advisories, notes: notes, cves: &cvelist.Client{HTTP: client, Now: now}}
	opts.ChartAdvisories = &repoadv.Client{HTTP: client}
	opts.LookPath = exec.LookPath
	if opts.AllowedCommands, err = allowedCommands(os.Getenv); err != nil {
		return err
	}
	// A repository's own `local>` presets are read from the instance when
	// there is one to read from; without a token they stay unknown and the
	// resolution says so.
	if env.Host != "" {
		opts.Presets = preset.Remote{Reader: wire.Platform(env.Kind, env.URL, env.Token, env.Header), Ctx: context.Background(), Parse: config.ParsePreset}
	}
	if *cachePath != "" {
		store, err := cache.Open(*cachePath)
		if err != nil {
			return fmt.Errorf("cache: %w", err)
		}
		defer store.Close()
		opts.Cache = store
		advisories.Store = advisoryStore{cache: store, now: now, warn: func(m string) { fmt.Fprintf(errw, "warning: %s\n", m) }}
		exploited.Store = kevStore{cache: store, warn: func(m string) { fmt.Fprintf(errw, "warning: %s\n", m) }}
		notes.Cache = store
	}
	plan, err := whatif(context.Background(), opts)
	if err != nil {
		return err
	}

	w := out
	if *report != "" {
		f, err := os.Create(*report)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	if err := model.WritePlan(w, plan); err != nil {
		return err
	}
	if *report != "" {
		// The rendering sits beside the plan, for the job summary and
		// for a person reading the artefact.
		if err := writeMarkdown(*report, plan); err != nil {
			return err
		}
		fmt.Fprintf(errw, "%s: %d dependencies in %d files, %d lookups, %d updates, %d warnings\n",
			*report, plan.Stats.DepsExtracted, plan.Stats.FilesDiscovered,
			plan.Stats.LookupsIssued, plan.Stats.UpdatesFound, len(plan.Warnings))
	}
	return nil
}

// writeMarkdown writes the plan's rendering next to its JSON: plan.json
// gets plan.md, anything else gets .md appended.
func writeMarkdown(jsonPath string, plan *model.Plan) error {
	path := strings.TrimSuffix(jsonPath, ".json") + ".md"
	return os.WriteFile(path, []byte(report.Markdown(plan)), 0o644)
}

// nearlyEmptyFirstSeen is the first-seen entry count below which a cache is
// warned about. The estate's smallest repository observes a few hundred
// versions on one run; a record below this has not seen a run at all.
const nearlyEmptyFirstSeen = 100

// changelogTTL is how long a source's release list serves from the cache;
// noteBodyLimit caps one note's body in the plan and the description.
const (
	changelogTTL  = 6 * time.Hour
	noteBodyLimit = 4000
)

// whatifOptions is everything a plan run needs. Datasources is injected so a
// test can hand in a fake registry and prove the run touched no network.
type whatifOptions struct {
	Root string
	// Coverage asks for the scan of Root for pins nothing updates; the
	// plan records them as Unmanaged. Off by default: it reads every file
	// of the checkout, which a fast-lane run has no use for.
	Coverage    bool
	ConfigPath  string
	RepoName    string
	Now         time.Time
	Datasources lookup.Registry
	// Cache is optional; nil means every lookup is cold.
	Cache    lookup.Cache
	CacheTTL time.Duration
	// CacheTTLOwn, when set, is the cache TTL for lookups served by one of
	// OwnHosts - see lookup.Fetcher.OwnTTL.
	CacheTTLOwn time.Duration
	OwnHosts    []string
	// Presets answers local> presets other than the runner's own file;
	// nil means only the builtin library is known.
	Presets preset.Source
	// Released, when set, is the project path of a package that was just
	// released: only dependencies on it are planned, every other one is
	// skipped by name, and its lookups bypass the cache.
	Released string
	// Package, when set, is an index key "datasource|packageName" - an
	// external package an advisory names: the same narrowing as Released,
	// by exact key, for the targeted run the advisory watch starts.
	Package string
	// Widen, in a run narrowed by Released or Package, names the open
	// group branches the run writes whole: planned branch name -> group
	// name. A dependency the rules may put in one of those groups is
	// looked up and planned as the full scan would; its update joins the
	// branch it is named for when that is one of these, and is held
	// (narrowedRun) when it is not. See widenOpenGroups.
	Widen map[string]string
	// widened receives what the widening looked at, for the caller that
	// decides whether the widened plan may be written.
	widened *widenOutcome
	// CustomDatasources builds the datasources a configuration declares;
	// nil means customDatasources are unknown. wire supplies it.
	CustomDatasources func(map[string]model.CustomDatasource) lookup.Registry
	// Checks are the dashboard's ticked boxes, read before the run; a
	// dry run has none. ReadChecks, when set, reads them once the
	// configuration has named the issue (dependencyDashboardTitle) and
	// takes precedence over Checks: the title is not known before the
	// resolution, and reading under the wrong one finds nothing.
	Checks     report.Checks
	ReadChecks func(title string) (report.Checks, bool)
	// checksRead receives what ReadChecks returned, for the caller that
	// needs the boxes after the plan (the runner's rebase set).
	checksRead *report.Checks
	// Open names the branches that already have an open merge request. A
	// schedule gates the creation of a branch, not its life: a request
	// that exists is kept current outside the window as well, as Renovate
	// does by default (updateNotScheduled). Its merge is not: that waits
	// for the branch's merge window (model.Branch.MergeWindow). Without it a
	// request opened at the end of a window sat green for four hours
	// (measured 2026-09-17, aws-cli in three images). nil means nothing
	// is known, and the schedule holds every branch.
	Open map[string]bool
	// Advisories asks the advisory database about current versions when
	// the configuration sets osvVulnerabilityAlerts; nil means it is never
	// asked, whatever the configuration says.
	Advisories advisoryChecker
	// Exploited reads CISA's Known Exploited Vulnerabilities catalog; a
	// security fix for a CVE listed there is planned first, labelled
	// security:kev and released from its release age. nil means the
	// catalog is never read.
	Exploited exploitedCatalog
	// Upstream asks about a dependency that follows a repository's tags,
	// which has no advisory ecosystem: OSV's GIT ecosystem by repository
	// and tag (osvVulnerabilityAlerts), and the CVE ids the newer releases'
	// notes name, as the CVE List confirms them (releaseNotesAdvisories).
	// nil means neither is asked.
	Upstream *upstreamSources
	// ChartAdvisories reads the security advisories a GitHub repository
	// publishes about its Helm charts (osvVulnerabilityAlerts); nil means
	// no repository is asked.
	ChartAdvisories chartAdvisoryReader
	// Analyzers classify what actually changed for an update whose
	// dependency a rule marked `analyze: true`; nil means no update gets
	// an effective label. wire supplies them.
	Analyzers classify.Registry
	// Changelog reads the release notes between the current and the new
	// version for every update the run will act on, unless a rule sets
	// fetchChangeLogs "off" for it; nil means no update carries notes.
	Changelog noteFetcher
	// LookPath tells whether a task's toolchain is on this machine; nil
	// means the plan lists tasks without judging them, which is what a
	// plan produced away from the runner should do.
	LookPath func(string) (string, error)
	// AllowedCommands are the anchored patterns a postUpgradeTasks command
	// must match; a self-hosted setting, never a repository's. nil means
	// the configuration file's own allowedCommands, if any.
	AllowedCommands []string
	// RunnerDefault is the runner's default.json, what the repositories
	// extend as local><RunnerProject>. Empty means ConfigPath is that
	// file. It differs for the fast lane, whose --config is
	// release-fast.json and itself extends the default.
	RunnerDefault string
	// RunnerProject is the platform project the repositories extend the
	// runner configuration from; empty means defaultRunnerProject.
	RunnerProject string
	// ReadArtifact reads one file out of a project's CI artifacts through
	// the platform, for an artifactManifests entry with an `artifact`
	// source; nil means such a manifest cannot be read and says so.
	ReadArtifact func(ctx context.Context, project, ref, job, path string) ([]byte, error)
	// Fetch reads a URL through the shared HTTP client, for an entry with
	// a `url` source; nil means such a manifest cannot be read.
	Fetch func(ctx context.Context, url string) ([]byte, error)
}

// defaultRunnerProject is the project the estate's repositories extend -
// what --config local>... names, or PINUP_RUNNER_PROJECT, overrides it.
const defaultRunnerProject = "devops/renovate-runner"

// runnerAliases are the names the repositories extend the runner
// configuration by. They resolve to the runner's own file without a fetch
// and without changing a byte in any renovate.json - which is why the
// project the repositories were written against stays an alias after the
// configuration moved: the estate's renovate.json files extend
// devops/renovate-runner, and that project is archived (cutover step 12,
// 2026-09-16) while pinup/runner carries the file.
func runnerAliases(project string) []string {
	if project == "" {
		project = defaultRunnerProject
	}
	spell := func(project string) []string {
		return []string{"local>" + project, "local>" + project + ":default",
			"local>" + project + ":default.json", "local>" + project + ":default.yaml",
			"local>" + project + ":default.yml", "local>" + project + ":default.jsonc"}
	}
	names := spell(project)
	if project != defaultRunnerProject {
		names = append(names, spell(defaultRunnerProject)...)
	}
	return names
}

// runnerProject is the project the runner configuration lives in: the one
// --config local>... names, else PINUP_RUNNER_PROJECT, else the default.
func runnerProject(getenv func(string) string, cfgPath string) string {
	if strings.HasPrefix(cfgPath, "local>") {
		if project, _, _, err := preset.ParseLocal(strings.TrimPrefix(cfgPath, "local>")); err == nil && project != "" {
			return project
		}
	}
	if v := getenv("PINUP_RUNNER_PROJECT"); v != "" {
		return v
	}
	return defaultRunnerProject
}

// resolveConfig resolves the configuration a repository runs under.
//
// The runner's file is the global configuration, and the repository's own
// renovate.json (or .pinup.*) is layered over it: global first, the
// repository's keys and rules last, where they decide - the way Renovate
// composes them in production (testdata/upstream/.../presets/README.md).
// A repository without a file runs under the runner's file alone.
//
// Every estate repository that carries a file extends the runner by its
// alias, so the global layer is already the first thing its chain merges,
// and resolving the file alone gives the same document Renovate did - the
// runner's file twice, the later copy deciding - with the rules numbered
// once. Such a repository is resolved from its file, with the runner's
// default.json answering the alias. That is also why a run configured with
// another file of the runner's (release-fast.json, images.json) does not
// reach it: the alias is default.json, and images.json relies on exactly
// that (its description).
//
// A file that does not extend the runner at all is the case that differs.
// Renovate still had the global configuration under it; pinup resolved the
// file alone, and a two-line .pinup.yaml holding back doctrine/dbal took
// the runner's 91 rules, 37 custom managers, branch prefix, release age and
// advisory checks off ai-ready-platform/platform/consent from 2026-09-26.
// Such a file is now resolved over the run's configuration as its first
// extends (runnerBasePreset), so the repository adds to the runner instead
// of replacing it.
//
// resolveConfig returns the repository's resolved document and, separately,
// the RUNNER's own allowedCommands. The two must not be confused: `layer`
// below is the repository's file whenever it has one, so a value read back
// out of the resolved document is the repository's - and allowedCommands
// is the list that decides whether the repository's own postUpgradeTasks
// command may run. It comes from the runner's file and nowhere else.
func resolveConfig(root, cfgPath, runnerDefault, runnerProject string, remote preset.Source) (config.Decoded, *config.Resolved, []string, []string, error) {
	global, err := config.LoadFile(cfgPath)
	if err != nil {
		return config.Decoded{}, nil, nil, nil, err
	}
	aliasDoc := global.Raw
	runnerDoc := global.Raw
	if runnerDefault != "" && runnerDefault != cfgPath {
		def, err := config.LoadFile(runnerDefault)
		if err != nil {
			return config.Decoded{}, nil, nil, nil, err
		}
		aliasDoc = def.Raw
		runnerDoc = def.Raw
	}
	runnerAllowed := stringList(runnerDoc["allowedCommands"])
	sources := runnerSources(aliasDoc, runnerProject, remote)

	repoCfg, err := config.FindConfigFile(root)
	if err != nil {
		return config.Decoded{}, nil, nil, nil, err
	}
	layer := global
	if repoCfg != "" {
		layer, err = config.LoadFile(repoCfg)
		if err != nil {
			return config.Decoded{}, nil, nil, nil, err
		}
	}
	r, warnings, err := config.ResolveLayer(layer, sources)
	if err != nil {
		return config.Decoded{}, nil, nil, nil, err
	}
	if repoCfg != "" && !reachesRunner(r.Visited, runnerProject) {
		r, warnings, err = config.ResolveLayer(overRunner(layer), append(preset.Chain{preset.Aliases{runnerBasePreset: global.Raw}}, sources...))
		if err != nil {
			return config.Decoded{}, nil, nil, nil, err
		}
	}
	if repoCfg == "" {
		// A repository without a configuration file runs under the
		// onboarding default on top of the runner's file, and the one
		// key that changes is ignorePaths: the recommended list, not the
		// runner's own. Measured twice - print-config against a bare
		// repository (testdata/<root>/.../full-resolved.json) and the
		// pinned container on a repository with a committed
		// node_modules: one package file matched, not two - and on the
		// estate, where partner-a-jobs' vendored node_modules/dropzone/
		// package.json is not among Renovate's dependencies.
		if def, _, ok, err := preset.Builtin().Get(":ignoreModulesAndTests"); err == nil && ok {
			if paths, ok := def["ignorePaths"]; ok {
				r.Raw["ignorePaths"] = paths
				r.Prov["/ignorePaths"] = append(r.Prov["/ignorePaths"], model.Origin{Source: "preset::ignoreModulesAndTests", Rule: model.NoRule})
			}
		}
	}
	d, err := config.Decode(r.Raw)
	return d, r, warnings, runnerAllowed, err
}

// runnerBasePreset is the name the run's configuration is merged under
// when a repository's file does not extend the runner (resolveConfig). It
// appears in provenance as preset:runner>global.
const runnerBasePreset = "runner>global"

// reachesRunner is whether a resolution merged the runner's file: one of
// the names the alias answers, under the configured project or the old one.
// A repository's own local>pinup/runner:typo3-extension counts because that
// file extends the alias in turn.
func reachesRunner(visited []string, runnerProject string) bool {
	names := runnerAliases(runnerProject)
	for _, v := range visited {
		if slices.Contains(names, v) {
			return true
		}
	}
	return false
}

// overRunner is the repository's layer with the run's configuration as its
// first extends: global first, then the repository's own presets, then its
// own keys and rules.
func overRunner(l config.Layer) config.Layer {
	raw := maps.Clone(l.Raw)
	ext := []any{runnerBasePreset}
	switch x := l.Raw["extends"].(type) {
	case string:
		ext = append(ext, x)
	case []any:
		ext = append(ext, x...)
	}
	raw["extends"] = ext
	return config.Layer{Source: l.Source, Raw: raw}
}

// whatif runs everything up to the plan. It writes nothing to the repository,
// which is what makes it safe to point at anything.
//
// config → discover → extract → rules → lookup → plan → rules. Rules run
// twice, as they do in Renovate: once per dependency before lookup, where
// they can disable it or change its versioning and registries, and once per
// update, where the update type is known and a rule can hold it.
func whatif(ctx context.Context, o whatifOptions) (*model.Plan, error) {
	r := &whatifRun{ctx: ctx, o: o, now: o.Now}
	for _, stage := range []func() error{r.configure, r.extractAll, r.readArtifacts, r.lookupAll, r.planUpdates, r.realise} {
		if err := stage(); err != nil {
			return nil, err
		}
	}
	if o.Coverage {
		r.plan.Unmanaged = advise.UnmanagedPins(os.DirFS(o.Root), r.plan.Deps, r.decoded.IgnorePaths)
	}
	return r.finish()
}

// coverageFromEnv reads PINUP_COVERAGE: "1" or "true" switches the scan
// on for every run of the process, which is how a CI job asks for it.
func coverageFromEnv(getenv func(string) string) bool {
	v := strings.ToLower(getenv("PINUP_COVERAGE"))
	return v == "1" || v == "true"
}

// whatifRun is one run's state as it passes through the stages: the
// configuration as resolved, the files as read, the lookups as answered,
// and the plan as it fills.
type whatifRun struct {
	ctx context.Context
	o   whatifOptions
	now time.Time

	decoded  config.Decoded
	resolved *config.Resolved
	// runnerAllowed is the runner file's allowedCommands - never the
	// repository's, which is what `resolved` would give.
	runnerAllowed []string
	engine        *rules.Engine
	managers      extract.Registry
	found         discover.Result
	plan          *model.Plan
	// contents is one read per file, however many managers claim it.
	contents map[string][]byte
	// locks maps "manager|dir" to the lock file present there, so the
	// refresh task and the maintenance branch name the one that exists.
	locks map[string]string
	// lockSets are the locks a refresh regenerates, by "manager|path":
	// every package each one pins, transitive ones included, for the
	// advisory check on the lock (osvTransitiveAlerts).
	lockSets map[string]lockSet
	// transitive are the advisories found on a lock's transitive
	// packages, by the same key; lockMaintenance turns them into a
	// security refresh.
	transitive map[string][]model.Advisory
	// lockPaths maps "manager|dir" to the path of the lock a manifest's
	// versions were read from - beside it or, for terraform, an ancestor's
	// - for the edit that moves the lock with the manifest.
	lockPaths map[string]string
	// foreignLocks maps "manager|dir" to a lock pinup finds there but can
	// neither read nor refresh (unrefreshableLocks); a branch that edits
	// such a manifest is held rather than pushed without its lock.
	foreignLocks map[string]string
	// releaseAges maps an npm manifest's directory to the release ages its
	// project's package managers are told to enforce (releaseAgeFloor).
	releaseAges map[string]releaseAgeFloor
	// widened are the dependencies, by index key, a narrowed run plans
	// because they may belong to a group in Widen.
	widened map[string]bool

	datasources   lookup.Registry
	fetcher       *lookup.Fetcher
	results       map[string]lookup.Result
	fromCache     int
	digestLookups int

	// postUpgrade and changelogOff are per update key: the rule's
	// postUpgradeTasks and its fetchChangeLogs "off".
	postUpgrade  map[string]plugin.PostUpgrade
	changelogOff map[string]bool
	branches     []model.Branch
}

// configure resolves the configuration, compiles the rules, discovers the
// files and opens the plan.
func (r *whatifRun) configure() error {
	o := r.o
	decoded, resolved, presetWarnings, runnerAllowed, err := resolveConfig(o.Root, o.ConfigPath, o.RunnerDefault, o.RunnerProject, o.Presets)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	packageRules, _ := resolved.Raw["packageRules"].([]any)
	engine, err := rules.Compile(packageRules, wire.Versionings())
	if err != nil {
		return fmt.Errorf("packageRules: %w", err)
	}
	r.decoded, r.resolved, r.engine, r.runnerAllowed = decoded, resolved, engine, runnerAllowed
	r.managers = wire.Managers()
	found, err := discover.Discover(discover.Request{
		Root:            o.Root,
		EnabledManagers: wire.EnabledKeys(decoded),
		IgnorePaths:     decoded.IgnorePaths,
		Patterns:        wire.DiscoveryPatterns(decoded, r.managers),
	})
	if err != nil {
		return fmt.Errorf("discover: %w", err)
	}
	r.found = found

	plan := &model.Plan{
		SchemaVersion: model.SchemaVersion,
		PinupVersion:  version,
		GeneratedAt:   r.now.UTC(),
		Repo:          model.RepoRef{Path: o.RepoName},
		Warnings:      found.Warnings,
	}
	for _, w := range presetWarnings {
		plan.Warnings = append(plan.Warnings, model.Warning{Stage: "config", Msg: w})
	}
	plan.Limits = model.Limits{PRHourlyLimit: intOf(resolved.Raw["prHourlyLimit"]), PRConcurrentLimit: intOf(resolved.Raw["prConcurrentLimit"]),
		PRConcurrentLimitIgnoreLabels: stringsOf(resolved.Raw["prConcurrentLimitIgnoreLabels"]),
		RebaseWhen:                    rebaseWhenOf(resolved.Raw["rebaseWhen"]),
		NoRebaseFailedSecurity:        isFalse(resolved.Raw["rebaseFailedSecurity"])}
	plan.Branching = model.Branching{Prefix: stringOf(resolved.Raw["branchPrefix"]), PrefixOld: stringOf(resolved.Raw["branchPrefixOld"])}
	if plan.Branching.PrefixOld == plan.Branching.Prefix {
		plan.Branching.PrefixOld = ""
	}
	if on, _ := resolved.Raw["dependencyDashboard"].(bool); on {
		plan.Dashboard = model.Dashboard{Enabled: true, Title: stringOf(resolved.Raw["dependencyDashboardTitle"])}
		// Renovate's own default sits in the builtin layer; a title
		// nobody configured is pinup's, not Renovate's. The provenance
		// says which: a configured title has a file or a preset as its
		// winner.
		if plan.Dashboard.Title == "" || configuredBy(resolved, "/dependencyDashboardTitle") == config.DefaultsSource {
			plan.Dashboard.Title = defaultDashboardTitle
		}
	}
	if o.ReadChecks != nil {
		if checks, ok := o.ReadChecks(plan.Dashboard.Title); ok {
			r.o.Checks = checks
			if o.checksRead != nil {
				*o.checksRead = checks
			}
		}
	}
	for _, w := range engine.Warnings {
		plan.Warnings = append(plan.Warnings, model.Warning{Stage: "rules", Msg: w})
	}
	r.plan = plan
	return nil
}

// ignoredDeps is the set ignoreDeps names: dependencies that are never
// looked up, whether a manager read them or a build manifest listed them.
func ignoredDeps(raw map[string]any) map[string]bool {
	ignored := map[string]bool{}
	if list, ok := raw["ignoreDeps"].([]any); ok {
		for _, e := range list {
			if name, ok := e.(string); ok {
				ignored[name] = true
			}
		}
	}
	return ignored
}

// extractAll reads every discovered file once and runs each claiming
// manager over it, applying the pre-lookup rules to what comes out.
func (r *whatifRun) extractAll() error {
	o, plan, decoded, resolved := r.o, r.plan, r.decoded, r.resolved
	r.widened = map[string]bool{}
	ignored := ignoredDeps(resolved.Raw)

	// One read per file, however many managers claim it. Reading a file once
	// per manager would multiply IO by the number of definitions that match
	// it, and several match every .gitlab-ci.yml in the estate.
	r.contents = map[string][]byte{}
	for _, m := range r.found.Matches {
		if _, ok := r.contents[m.Path]; ok {
			continue
		}
		if _, isManifest := wire.ArtifactIndex(m.Manager); isManifest {
			// The file of an artifact manifest is read by the manifest
			// stage when a pin needs it; here it would only be read for
			// managers that never claimed it.
			continue
		}
		b, err := os.ReadFile(filepath.Join(o.Root, m.Path))
		if err != nil {
			plan.Warnings = append(plan.Warnings, model.Warning{
				Stage: "extract", File: m.Path, Msg: err.Error(),
			})
			continue
		}
		r.contents[m.Path] = b
	}

	// locks remembers the lock files the run read, by manager and
	// directory: a manifest edit there needs a lock refresh task.
	r.locks = map[string]string{}
	r.lockPaths = map[string]string{}
	r.lockSets = map[string]lockSet{}
	r.foreignLocks = map[string]string{}
	r.releaseAges = map[string]releaseAgeFloor{}
	for _, match := range r.found.Matches {
		if _, isManifest := wire.ArtifactIndex(match.Manager); isManifest {
			continue
		}
		body, ok := r.contents[match.Path]
		if !ok {
			continue
		}
		p, err := wire.Resolve(match.Manager, decoded, r.managers)
		if err != nil {
			plan.Warnings = append(plan.Warnings, model.Warning{
				Stage: "extract", File: match.Path, Msg: err.Error(),
			})
			continue
		}
		res, err := extract.Run(r.ctx, p.Manager,
			extract.File{Path: match.Path, Content: body}, p.Config)
		if err != nil {
			plan.Warnings = append(plan.Warnings, model.Warning{
				Stage: "extract", File: match.Path, Msg: err.Error(),
			})
			continue
		}
		plan.Warnings = append(plan.Warnings, res.Warnings...)
		lock := lockedVersions(o.Root, match.Path, wire.ManagerNameOf(match.Manager), lockFilesOf(res), plan)
		scopes := npmrcRegistries(o.Root, match.Path, wire.ManagerNameOf(match.Manager))
		if wire.ManagerNameOf(match.Manager) == "npm" {
			floor, warnings := readReleaseAgeFloor(o.Root, match.Path)
			plan.Warnings = append(plan.Warnings, warnings...)
			if len(floor) > 0 {
				r.releaseAges[filepath.Dir(match.Path)] = floor
			}
		}
		if lock.versions == nil {
			if f := foreignLock(o.Root, match.Path, wire.ManagerNameOf(match.Manager)); f != "" {
				r.foreignLocks[wire.ManagerNameOf(match.Manager)+"|"+filepath.Dir(match.Path)] = f
			}
		}
		if lock.versions != nil {
			r.lockPaths[wire.ManagerNameOf(match.Manager)+"|"+filepath.Dir(match.Path)] = filepath.Join(lock.dir, lock.name)
		}
		if lock.versions != nil && lock.dir == filepath.Dir(match.Path) {
			// The lock beside the manifest is the one maintenance refreshes
			// and a task regenerates; a terraform ancestor's lock only says
			// what is pinned.
			r.locks[wire.ManagerNameOf(match.Manager)+"|"+filepath.Dir(match.Path)] = lock.name
			r.addLockSet(wire.ManagerNameOf(match.Manager), lock)
		} else if lock.versions != nil && wire.ManagerNameOf(match.Manager) == "npm" {
			// An npm workspace: the root lock is the member's lock, and the
			// one a refresh regenerates - recorded by its path from the
			// member, so the task runs where the lock is.
			if rel, err := filepath.Rel(filepath.Dir(match.Path), lock.dir); err == nil {
				r.locks["npm|"+filepath.Dir(match.Path)] = filepath.Join(rel, lock.name)
				r.addLockSet("npm", lock)
			}
		}
		for _, d := range res.Deps {
			d.Manager = wire.ManagerNameOf(match.Manager)
			// A lock keys by whatever the lock file calls the package:
			// composer and npm by the name the manifest uses, terraform by
			// the registry source (`cloudflare/cloudflare`) behind the
			// local name (`cloudflare`).
			key := d.DepName
			if _, ok := lock.versions[d.PackageName]; ok && d.PackageName != "" {
				key = d.PackageName
			}
			if v, ok := lock.versions[key]; ok {
				d.LockedVersion = v
			}
			// A terraform lock also says where a provider was resolved from;
			// a registry other than the default is where the lookup goes. A
			// skipped dependency is never looked up and records none
			// (measured: the versionless legacy provider blocks).
			if reg, ok := lock.registries[key]; ok && len(d.RegistryURLs) == 0 && d.SkipReason == "" {
				d.RegistryURLs = []string{reg}
			}
			// A scoped npm package is looked up where the project's .npmrc
			// installs it from, unless the configuration says otherwise.
			d = scopeRegistry(scopes, d)
			if d.SkipReason == "" && ignored[d.DepName] {
				d.SkipReason = "listed in ignoreDeps"
			}
			if r.widens(d, resolved.Raw) {
				// A member of an open group branch: planned as the full
				// scan plans it, so the branch is written whole.
				r.widened[report.Key(d)] = true
			}
			if o.Released != "" && d.SkipReason == "" && !r.widened[report.Key(d)] && !report.RefersTo(report.Key(d), o.Released) {
				d.SkipReason = "not the released package " + o.Released + "; the scheduled run covers it"
			}
			if o.Package != "" && d.SkipReason == "" && !r.widened[report.Key(d)] && report.Key(d) != o.Package {
				d.SkipReason = "not the package " + o.Package + " this run is for; the scheduled run covers it"
			}
			before := report.Key(d)
			d = applyDepRules(r.engine, resolved.Raw, d)
			if r.widened[before] {
				// A rule may move the lookup elsewhere (packageName); the
				// update and the lookup answer under the key it moved to.
				r.widened[report.Key(d)] = true
			}
			if f, ok := r.releaseAgeFor(d.Manager, d.File, d.DepName, ""); ok && d.InternalChecksFilter != "" {
				// strict and flexible choose among releases old enough;
				// old enough is what the package manager will install, too.
				d.MinimumReleaseAge = f.longer(d.MinimumReleaseAge)
			}
			plan.Deps = append(plan.Deps, d)
		}
	}
	plan.Warnings = append(plan.Warnings, orphanAnnotations(r.contents, plan.Deps)...)

	// A nearly empty first-seen record makes every release look brand new,
	// and minimumReleaseAge then holds everything for the full duration.
	// That is the safe direction, but it is also a whole estate's worth of
	// updates arriving a day late without anyone knowing why - so say so.
	if counter, ok := o.Cache.(interface{ FirstSeenCount() (int, error) }); ok {
		if n, err := counter.FirstSeenCount(); err == nil && n < nearlyEmptyFirstSeen {
			plan.Warnings = append(plan.Warnings, model.Warning{
				Stage: "cache",
				Msg: fmt.Sprintf("the first-seen record holds only %d versions: releases without a published timestamp will look newly seen and be held for the full minimumReleaseAge; seed the cache from a previous run's export before trusting the hold times",
					n),
			})
		}
	}
	return nil
}

// lookupAll asks every unique (datasource, package, registry) once, then
// the advisory database, then the registries again for the disabled
// dependencies the database flagged.
func (r *whatifRun) lookupAll() error {
	o, plan, ctx := r.o, r.plan, r.ctx
	// The configuration's own datasources join the registry now that the
	// configuration is known; a name the registry already serves natively
	// stays native.
	r.datasources = lookup.Registry{}
	for k, v := range o.Datasources {
		r.datasources[k] = v
	}
	if o.CustomDatasources != nil {
		for k, v := range o.CustomDatasources(r.decoded.CustomDatasources) {
			if _, ok := r.datasources[k]; !ok {
				r.datasources[k] = v
			}
		}
	}

	// Every unique (datasource, package, registry) once, however many
	// dependencies share it - the same component pinned in three jobs is
	// one round trip.
	r.fetcher = &lookup.Fetcher{Registry: r.datasources, Cache: o.Cache, TTL: o.CacheTTL, OwnTTL: o.CacheTTLOwn, OwnHosts: o.OwnHosts, Now: r.now}
	// The widened run follows a narrowed one that has just looked the
	// package up past the cache and stored the answer: asking the registry
	// a second time within seconds buys nothing.
	if o.Released != "" && o.Widen == nil {
		r.fetcher.Bypass = func(ref lookup.Ref) bool { return report.RefersTo(ref.Datasource+"|"+ref.PackageName, o.Released) }
	}
	if o.Package != "" && o.Widen == nil {
		r.fetcher.Bypass = func(ref lookup.Ref) bool { return ref.Datasource+"|"+ref.PackageName == o.Package }
	}
	// The widened run rewrites an open group branch, whose members may
	// already be newer than a cached answer that is still fresh by the
	// TTL: an earlier fast lane wrote them from its own bypassed lookup,
	// and that answer need not have reached this job's cache. Read from
	// the cache, the rewrite stepped a member back (2026-12-02: a site package
	// went 2.13.104 -> 2.13.103 in a group request, merged so). So
	// every member is asked past the cache as the released package is;
	// the first consumer of the invocation pays, the others read its
	// answer, and a registry that fails is a failed member lookup, which
	// keeps the hold rather than falling back to the older answer.
	if o.Widen != nil {
		r.fetcher.Bypass = func(ref lookup.Ref) bool { return r.widened[ref.Datasource+"|"+ref.PackageName] }
	}
	// A disabled dependency is not looked up - unless the advisory
	// database says it is vulnerable, which is checked after the first
	// round of lookups (a range without a lock is asked about the lowest
	// release it admits, and that takes the registry's answer) and
	// followed by a second round for the vulnerable ones.
	for i := range plan.Deps {
		d := &plan.Deps[i]
		if d.Disabled != "" && d.SkipReason == "" {
			d.SkipReason = d.Disabled
		}
	}
	r.results = r.fetcher.Fetch(ctx, plan.Deps)
	if o.Advisories != nil {
		warns, coverage := checkAdvisories(ctx, o.Advisories, r.resolved.Raw, plan.Deps, wire.DefaultVersioning(r.datasources), r.releasesOf)
		plan.Warnings = append(plan.Warnings, warns...)
		plan.AdvisoryCoverage = coverage
		r.transitive, warns = checkLockedAdvisories(ctx, o.Advisories, r.resolved.Raw, r.lockSets, plan.Deps, wire.DefaultVersioning(r.datasources))
		for _, l := range transitiveLocked(r.resolved.Raw, r.lockSets, plan.Deps, wire.DefaultVersioning(r.datasources)) {
			plan.LockedPackages = append(plan.LockedPackages, l.pkg)
		}
		plan.Warnings = append(plan.Warnings, warns...)
		// A dependency that follows a repository's tags has no ecosystem
		// the database was asked in; its upstream is asked here, before
		// the exploited marks, which then cover its CVEs as well.
		plan.Warnings = append(plan.Warnings, checkUpstreamAdvisories(ctx, o.Upstream, r.resolved.Raw, plan.Deps, plan.AdvisoryCoverage, wire.DefaultVersioning(r.datasources), r.releasesOf)...)
		// A Helm chart has no advisory ecosystem either; its vendor's
		// GitHub repository advisories name it.
		plan.Warnings = append(plan.Warnings, checkChartAdvisories(ctx, o.ChartAdvisories, r.resolved.Raw, plan.Deps, plan.AdvisoryCoverage, wire.DefaultVersioning(r.datasources), r.releasesOf)...)
		plan.Warnings = append(plan.Warnings, markExploited(ctx, o.Exploited, r.now, plan.Deps, r.transitive)...)
	}
	// A version its repository withdrew is moved off like an advisory -
	// after the database, whose bound it may raise. It needs no database:
	// the list travels on the release set.
	plan.Warnings = append(plan.Warnings, applyWithdrawals(r.resolved.Raw, plan.Deps, wire.DefaultVersioning(r.datasources), r.releasesOf)...)
	coverWithdrawals(plan.AdvisoryCoverage, plan.Deps, r.releasesOf)
	// A manifest component nothing can pin stays skipped, with the
	// finding as its reason; one a pin covers is reactivated below like
	// every vulnerable disabled dependency.
	plan.Warnings = append(plan.Warnings, stateArtifactFindings(plan.Deps)...)
	{
		var vulnerable []model.Dependency
		for i := range plan.Deps {
			d := &plan.Deps[i]
			if d.Disabled != "" && d.SkipReason == d.Disabled && d.VulnerabilityBound != "" {
				d.SkipReason = ""
				vulnerable = append(vulnerable, *d)
			}
		}
		for k, res := range r.fetcher.Fetch(ctx, vulnerable) {
			r.results[k] = res
		}
	}
	for _, res := range r.results {
		if res.Warning != nil {
			plan.Warnings = append(plan.Warnings, *res.Warning)
		}
		// A member whose lookup failed, or was answered from a stale
		// cache, may plan an older version than the open branch carries,
		// or none at all; the caller then keeps the hold.
		if o.widened != nil && res.Warning != nil && r.widened[res.Ref.Datasource+"|"+res.Ref.PackageName] {
			o.widened.Failed = append(o.widened.Failed, res.Warning.Msg)
		}
		if res.Releases != nil && res.Releases.FromCache {
			r.fromCache++
		}
	}
	return nil
}

// releasesOf answers a dependency's lookup result, nil when none was made.
func (r *whatifRun) releasesOf(d model.Dependency) *model.ReleaseSet {
	if res, ok := r.results[lookup.RefOf(d).Key()]; ok {
		return res.Releases
	}
	return nil
}

// planUpdates decides every dependency, applies the per-update rules and
// composes the branches.
func (r *whatifRun) planUpdates() error {
	o, plan, resolved := r.o, r.plan, r.resolved
	planned := planner.Plan(planner.Request{
		Deps:              plan.Deps,
		Releases:          r.releasesOf,
		Versionings:       wire.Versionings(),
		DefaultVersioning: wire.DefaultVersioning(r.datasources),
		Digest: func(d model.Dependency, version string) (string, error) {
			r.digestLookups++
			return r.fetcher.Digest(r.ctx, d, version)
		},
		Now: r.now,
	})
	plan.Deps = planned.Deps
	plan.Warnings = append(plan.Warnings, planned.Warnings...)
	// A bump that moves a transitive package off an advisory is a
	// security fix, whatever bucket it came from (transitivefix.go).
	plan.Warnings = append(plan.Warnings, markTransitiveFixes(planned.Updates, r.locks, r.transitive, func(d model.Dependency, version string) (map[string]string, error) {
		return r.fetcher.Requirements(r.ctx, d, version)
	}, wire.Versionings(), wire.DefaultVersioning(r.datasources))...)
	// lockFileMaintenance: one refresh per lock file the run read, planned
	// as its own update so the branch Renovate opens for it exists here
	// too; the branch's task is the toolchain run, and a machine without
	// the toolchain holds it. A run narrowed to one package plans only the
	// security refreshes: routine maintenance is the scheduled run's.
	planned.Updates = append(planned.Updates, lockMaintenance(resolved.Raw, plan.Deps, r.locks, r.transitive, o.Released != "" || o.Package != "")...)

	var named []planner.Named
	r.postUpgrade = map[string]plugin.PostUpgrade{}
	r.changelogOff = map[string]bool{}
	for _, u := range planned.Updates {
		// The effective label, where a rule asked for one and an analyzer
		// can read the thing: what actually changed, beside what the
		// version number says. Its failure to look is a warning; the
		// label stays unknown and nothing relaxes.
		if u.Dep.Analyze && o.Analyzers != nil && !u.Blocked() && u.NewVersion != "" && u.Dep.CurrentValue != "" {
			e, name, ok, err := o.Analyzers.Run(r.ctx, u.Dep, u.Dep.CurrentValue, u.NewVersion)
			switch {
			case err != nil:
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "analyze", File: u.Dep.File, Msg: fmt.Sprintf("%s %s → %s: %s: %v", u.Dep.DepName, u.Dep.CurrentValue, u.NewVersion, name, err)})
			case ok:
				u.Effective, u.Analyzer, u.Evidence = e.Risk, name, e.Evidence
			}
		}
		var floor *ageRule
		if f, ok := r.releaseAgeFor(u.Dep.Manager, u.Dep.File, u.Dep.DepName, u.NewVersion); ok && !r.liftsAge(u) {
			floor = &f
		}
		decided, cfg, amsWritten, err := applyUpdateRules(r.engine, resolved.Raw, u, r.now, floor)
		if err != nil {
			return fmt.Errorf("%s: %w", u.DepKey, err)
		}
		if pu, ok := postUpgradeOf(cfg); ok {
			r.postUpgrade[u.Key()] = pu
		}
		if off, _ := cfg["fetchChangeLogs"].(string); off == "off" {
			r.changelogOff[u.Key()] = true
		}
		n, err := planner.Name(decided, cfg, wire.Versionings())
		if err != nil {
			return fmt.Errorf("%s: %w", u.DepKey, err)
		}
		n.MergeSchedule = planner.MergeSchedule(n, amsWritten || automergeScheduleConfigured(resolved, decided.Type))
		n.MergeDelay = majorSecurityMergeDelay(cfg, decided)
		if len(decided.ExploitedFix()) > 0 && !slices.Contains(n.Labels, kevLabel) {
			n.Labels = append(n.Labels, kevLabel)
		}
		if r.widened[report.Key(decided.Dep)] {
			if _, member := o.Widen[n.Branch]; !member && !decided.Blocked() {
				// Looked up because the rules may put it in an open
				// group; this update is named for another branch, which
				// the narrowed run leaves to the full scan.
				blk := model.Block{Reason: model.BlockNarrowedRun, Org: model.Origin{Source: "pinup", Rule: model.NoRule},
					Note: "planned only as a possible member of an open group; this update belongs to " + n.Branch + ", which the full scan writes"}
				decided.Blocks = append(decided.Blocks, blk)
				decided.SuppressedBy = blk.Reason
				n.Update = decided
			}
			if o.widened != nil {
				o.widened.Updates++
			}
		}
		plan.Updates = append(plan.Updates, decided)
		named = append(named, n)
	}
	branches, err := planner.Compose(named)
	if err != nil {
		return fmt.Errorf("branches: %w", err)
	}
	// The dashboard's ticked boxes lift the holds they name: an approval,
	// a schedule, a release age. The plan records the lift on the branch,
	// so "why did this open" has an answer.
	for i := range branches {
		adoptOld(&branches[i], plan.Branching, o.Open)
		liftByDashboard(&branches[i], plan.Updates, o.Checks)
		liftForOpen(&branches[i], plan.Updates, o.Open)
		if err := planner.JudgeMergeWindow(&branches[i], r.now); err != nil {
			return fmt.Errorf("branches: %s: %w", branches[i].Name, err)
		}
	}
	r.branches = branches
	return nil
}

// configuredBy names the layer that won a pointer: "builtin" for a value
// nothing but the defaults set, else the file or preset.
func configuredBy(r *config.Resolved, pointer string) string {
	chain := r.Prov[pointer]
	if len(chain) == 0 {
		return ""
	}
	return chain[len(chain)-1].Source
}

// runnerSources is the preset chain every resolution uses: the runner's
// document under its alias names, then the platform's local> presets, then
// the builtin library. migrate and print-config build the same chain from
// --runner, so a file that extends the runner resolves there as it does
// in a run.
func runnerSources(runnerDoc map[string]any, runnerProject string, remote preset.Source) preset.Chain {
	aliases := preset.Aliases{}
	if runnerDoc != nil {
		for _, name := range runnerAliases(runnerProject) {
			aliases[name] = runnerDoc
		}
	}
	sources := preset.Chain{aliases}
	if remote != nil {
		sources = append(sources, remote)
	}
	return append(sources, preset.Builtin())
}

// runnerChain resolves --runner for migrate and print-config: a local
// path, or local>project fetched through the platform in the environment.
// Empty means the builtin library alone. The chain is returned with the
// temporary file's cleanup.
func runnerChain(ctx context.Context, runner string, getenv func(string) string) (preset.Chain, func(), error) {
	if runner == "" {
		return runnerSources(nil, "", nil), func() {}, nil
	}
	cleanup := func() {}
	path := runner
	if strings.HasPrefix(runner, "local>") {
		env, err := platformFromEnv(getenv)
		if err != nil {
			return nil, nil, err
		}
		if env.Host == "" {
			return nil, nil, fmt.Errorf("--runner %s needs the instance: set PINUP_GITLAB_URL or CI_SERVER_URL", runner)
		}
		local, err := fetchConfig(ctx, wire.Platform(env.Kind, env.URL, env.Token, env.Header), runner)
		if err != nil {
			return nil, nil, err
		}
		cleanup = func() { os.Remove(local) }
		path = local
	}
	doc, err := config.LoadFile(path)
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return runnerSources(doc.Raw, runnerProject(getenv, runner), nil), cleanup, nil
}

// adoptOld keeps a branch under branchPrefixOld while a merge request is
// open there. GitLab cannot rename a request's source branch; closing it
// and opening another loses its discussion and its number. So the old
// name stays for as long as the request does, the plan records what the
// branch would be called today, and everything downstream - push, update,
// prune, the dashboard - sees one branch. A new branch, or one whose old
// request is gone, takes the current prefix.
func adoptOld(b *model.Branch, br model.Branching, open map[string]bool) {
	if br.PrefixOld == "" || br.Prefix == "" || open[b.Name] {
		return
	}
	slug, ok := strings.CutPrefix(b.Name, br.Prefix)
	if !ok {
		return
	}
	if old := br.PrefixOld + slug; open[old] {
		b.PlannedName = b.Name
		b.Name = old
	}
}

// realise gives every actionable branch its edits and tasks, and every
// held one the block a member brought onto it.
func (r *whatifRun) realise() error {
	o, plan, branches := r.o, r.plan, r.branches
	// Every branch carries the byte-range edits that realise its updates,
	// produced by the manager that extracted each dependency against the
	// bytes it extracted from. A conflict - two managers claiming the same
	// bytes - is reported on the plan and the branch carries no edits, so
	// nothing downstream can write half of it.
	// PINUP_ALLOWED_COMMANDS first, the runner's configuration file second,
	// and nothing else - never r.resolved, which is the REPOSITORY's
	// document whenever it carries a configuration file. Reading it there
	// let a repository ship `"allowedCommands": [".*"]` and authorise its
	// own postUpgradeTasks command; config.GlobalOnly now also strips the
	// key from anything a repository brings, so this is the second lock.
	// Both empty means every task is refused: an allowlist nobody set is
	// not an invitation.
	allowed := o.AllowedCommands
	if allowed == nil {
		allowed = r.runnerAllowed
	}
	for i := range branches {
		if branches[i].SuppressedBy != "" {
			if branches[i].HeldWith.Reason != "" {
				// The branch-level hold reaches the members that were
				// actionable on their own; the plan says which member
				// brought it.
				blk := branches[i].HeldWith
				if blk.Note == "" {
					blk.Note = "held with the branch: a member's " + string(blk.Reason) + " is the branch's"
				}
				holdBranch(&branches[i], plan.Updates, blk)
			}
			continue
		}
		edits, warnings, refused := editsFor(r.ctx, branches[i], plan.Updates, r.contents, r.decoded, r.managers)
		plan.Warnings = append(plan.Warnings, warnings...)
		if refused != "" {
			// An update whose edit the manager refused leaves the branch
			// incomplete; written anyway it would carry its tasks and the
			// other members' edits around a hole. Hold it and say which
			// edit (measured 2026-10-15: the epoch-only merge requests in
			// devops/wolfi-packages, see model.BlockEditRefused).
			holdBranch(&branches[i], plan.Updates, model.Block{Reason: model.BlockEditRefused, Org: model.Origin{Source: "pinup", Rule: model.NoRule}, Note: refused})
			continue
		}
		// A terraform provider bump moves its lock too, in the same branch:
		// the version and the hashes of the new release, computed here,
		// never by a tool on the checkout. A lock that cannot be moved
		// holds the branch - a manifest ahead of its lock is a branch
		// `tofu init` refuses (measured 2026-09-15: infra-repo).
		if lockEdits, err := r.terraformLockEdits(o.Root, branches[i], plan.Updates); err != nil {
			plan.Warnings = append(plan.Warnings, model.Warning{Stage: "plan", File: branches[i].Name, Msg: err.Error()})
			holdBranch(&branches[i], plan.Updates, model.Block{Reason: model.BlockTaskRefused, Org: model.Origin{Source: "pinup", Rule: model.NoRule}, Note: err.Error()})
			continue
		} else {
			edits = append(edits, lockEdits...)
		}
		branches[i].Edits = edits
		// A pin an artifact manifest writes must be a line a manager reads
		// afterwards, or it is written once and never moved; the run checks
		// by extracting the edited file (docs/artifact-manifests.md).
		plan.Warnings = append(plan.Warnings, r.pinProof(branches[i], plan.Updates, edits)...)
		// The commands the branch needs beyond its edits: a lock refresh
		// where a manifest with a lock changed, and the configuration's
		// postUpgradeTasks. A command the allowlist refuses or a toolchain
		// this machine lacks holds the branch by name; the edits are then
		// dropped, since half a branch is worse than none.
		tasks, hold := tasksFor(branches[i], plan.Updates, r.postUpgrade, r.locks, r.foreignLocks, allowed, o.LookPath)
		branches[i].Tasks = tasks
		if hold != nil {
			holdBranch(&branches[i], plan.Updates, *hold)
		}
	}
	plan.Branches = branches
	if o.Changelog != nil {
		plan.Warnings = append(plan.Warnings, fillNotes(r.ctx, o.Changelog, plan, r.changelogOff, wire.Versionings(), wire.DefaultVersioning(r.datasources))...)
	}
	return nil
}

// finish counts, sorts and validates: a plan that is not valid is not
// returned.
func (r *whatifRun) finish() (*model.Plan, error) {
	plan := r.plan
	blocked := 0
	for _, u := range plan.Updates {
		if u.Blocked() {
			blocked++
		}
	}
	actionable := 0
	for _, b := range plan.Branches {
		if b.SuppressedBy == "" {
			actionable++
		}
	}
	for _, msg := range r.fetcher.Problems() {
		plan.Warnings = append(plan.Warnings, model.Warning{Stage: "lookup", Msg: msg})
	}
	plan.Stats = model.Stats{
		FilesDiscovered:  r.found.Stats.FilesMatched,
		DepsExtracted:    len(plan.Deps),
		LookupsIssued:    len(r.results) + r.digestLookups,
		LookupsFromCache: r.fromCache,
		UpdatesFound:     len(plan.Updates),
		UpdatesBlocked:   blocked,
		BranchesPlanned:  actionable,
	}
	plan.Sort()
	if err := plan.Validate(); err != nil {
		return nil, fmt.Errorf("the plan this run produced is not valid: %w", err)
	}
	return plan, nil
}

// editsFor asks each update's manager for its edits and checks the set for
// overlaps. The warnings name what could not be edited and why; refused
// repeats the first such reason, for the caller to hold the branch on - a
// branch missing one member's edit is not written.
func editsFor(ctx context.Context, b model.Branch, updates []model.Update, contents map[string][]byte,
	decoded config.Decoded, managers extract.Registry) (edits []model.Edit, warnings []model.Warning, refused string) {
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	for _, u := range updates {
		if !keys[u.Key()] || u.Blocked() || u.LockOnly || u.Type == model.UpdateLockFileMaintenance {
			// A lock-only update writes no manifest byte; its lock
			// refresh is the branch's task. A maintenance update names
			// the lock itself and no range in it - asking its manager
			// for an edit reported "no editable range" on every run.
			continue
		}
		body, ok := contents[u.Dep.File]
		if !ok {
			continue
		}
		key := u.Dep.Manager
		if u.Dep.CustomManager != model.NoCustomManager {
			key = config.CustomManagerName(u.Dep.CustomManager)
		}
		p, err := wire.Resolve(key, decoded, managers)
		if err != nil {
			warnings = append(warnings, model.Warning{Stage: "apply", File: u.Dep.File, Msg: err.Error()})
			if refused == "" {
				refused = err.Error()
			}
			continue
		}
		es, err := extract.EditsOf(ctx, p.Manager, extract.File{Path: u.Dep.File, Content: body}, u)
		if err != nil {
			warnings = append(warnings, model.Warning{Stage: "apply", File: u.Dep.File, Msg: err.Error()})
			if refused == "" {
				refused = err.Error()
			}
			continue
		}
		edits = append(edits, es...)
	}
	// Two managers reading the same line and proposing the same bytes -
	// the estate's custom manager and gitlabci on a component include -
	// are one edit; only what remains distinct can conflict.
	edits = apply.Dedupe(edits)
	if conflicts := apply.Check(edits); len(conflicts) > 0 {
		for _, c := range conflicts {
			warnings = append(warnings, model.Warning{Stage: "apply", File: c.A.File, Msg: b.Name + ": " + c.Error()})
		}
		if refused == "" {
			refused = conflicts[0].Error()
		}
		return nil, warnings, refused
	}
	return edits, warnings, refused
}

// applyDepRules is the pre-lookup pass: a rule may disable the dependency
// or change how it is looked up. The rule that decided is named, because
// "disabled" without a rule index is the question, not the answer.
func applyDepRules(engine *rules.Engine, base map[string]any, d model.Dependency) model.Dependency {
	if d.SkipReason != "" {
		return d
	}
	res := engine.Apply(base, rules.SubjectOf(d, ""))
	if res.SkipReason != "" {
		// Disabled, not skipped: the advisory check still sees it, and a
		// security fix travels under vulnerabilityAlerts' own enabled.
		d.Disabled = fmt.Sprintf("disabled by %s", lastWriter(res, "enabled"))
		return d
	}
	if v, ok := res.Config["versioning"].(string); ok && v != "" && len(res.Wrote["versioning"]) > 0 {
		d.Versioning = v
	}
	if av, ok := res.Config["allowedVersions"].(string); ok && av != "" {
		d.AllowedVersions = av
		d.AllowedVersionsBy = lastWriter(res, "allowedVersions")
	}
	if rs, ok := res.Config["rangeStrategy"].(string); ok && rs != "" {
		d.RangeStrategy = rs
	}
	if pin, ok := res.Config["pinDigests"].(bool); ok {
		d.PinDigests = pin
	}
	if a, ok := res.Config["analyze"].(bool); ok {
		d.Analyze = a
	}
	if iu, ok := res.Config["ignoreUnstable"].(bool); ok {
		d.AllowUnstable = !iu
	}
	if repos := advisoryRepositories(res.Config["advisoryRepository"]); len(repos) > 0 && len(res.Wrote["advisoryRepository"]) > 0 {
		d.AdvisoryRepositories = repos
		d.AdvisoryRepositoriesBy = lastWriter(res, "advisoryRepository")
	}
	if m, ok := res.Config["osvPackage"].(map[string]any); ok && len(res.Wrote["osvPackage"]) > 0 {
		eco, _ := m["ecosystem"].(string)
		name, _ := m["name"].(string)
		if eco != "" && name != "" {
			d.OSVPackage = &model.OSVPackage{Ecosystem: eco, Name: name}
			d.OSVPackageBy = lastWriter(res, "osvPackage")
		}
	}
	if f, ok := res.Config["internalChecksFilter"].(string); ok && f != "" && f != "none" {
		d.InternalChecksFilter = f
		if age, ok := res.Config["minimumReleaseAge"].(string); ok {
			d.MinimumReleaseAge = age
		}
		if b, ok := res.Config["minimumReleaseAgeBehaviour"].(string); ok {
			d.TimestampOptional = b == "timestamp-optional"
		}
	}
	// Where the dependency is looked up, as Renovate's override keys say.
	// A manager's default source can run ahead of what the estate ships:
	// composer's "php" resolves against containerbase's prebuilds, the
	// upstream PHP release, while the images run the Wolfi package built
	// here. On 2026-09-26 that raised php to ^8.5.11 in four sites whose
	// image and config.platform.php were still 8.5.10, and every release
	// was withdrawn. A rule points php at the package the images pin.
	if ds, ok := res.Config["overrideDatasource"].(string); ok && ds != "" && len(res.Wrote["overrideDatasource"]) > 0 {
		d.Datasource = ds
		d.RegistryURLs = nil
	}
	if pn, ok := res.Config["overridePackageName"].(string); ok && pn != "" && len(res.Wrote["overridePackageName"]) > 0 {
		d.PackageName = pn
	}
	if ev, ok := res.Config["extractVersion"].(string); ok && ev != "" && len(res.Wrote["extractVersion"]) > 0 {
		d.ExtractVersion = ev
	}
	if urls, ok := res.Config["registryUrls"].([]any); ok && len(res.Wrote["registryUrls"]) > 0 {
		d.RegistryURLs = d.RegistryURLs[:0:0]
		for _, u := range urls {
			if s, ok := u.(string); ok {
				d.RegistryURLs = append(d.RegistryURLs, s)
			}
		}
	}
	return d
}

// holdMajorSecurityFix keeps a major security fix - KEV included - from
// merging on its own, whatever vulnerabilityAlerts.automerge says: a major
// changes behaviour, and the urgency of the CVE is a reason to open it now
// (KEV skips the soak and the approval), not to merge it unread. Decided
// 2026-10-04 (I-055, I-237), in code rather than only in the runner preset.
//
// vulnerabilityAlerts.automergeMajor: true is the explicit way back: the
// fix then keeps the configured automerge, and the evidence says which key
// armed it. It is pinup's own key and off by default. Added 2026-12-10:
// ai-ready-platform/platform/caddy-inflight-limit!7, otel/sdk/log v0.22.0
// to v1.47.0, sat open and green for 27 days waiting for a person.
//
// vulnerabilityAlerts.automergeMajorDelay ("2 hours") makes such a fix
// wait that long after its merge request opens before it merges
// (majorSecurityMergeDelay, model.Branch.MergeDelay). A value that is not
// an age arms nothing: a wait nobody can read is not skipped.
func holdMajorSecurityFix(cfg map[string]any, u *model.Update) {
	if u.Type != model.UpdateMajor {
		return
	}
	if armed, _ := cfg["automerge"].(bool); !armed {
		return
	}
	if va, ok := cfg["vulnerabilityAlerts"].(map[string]any); ok {
		if on, _ := va["automergeMajor"].(bool); on {
			delay, err := automergeMajorDelay(va)
			switch {
			case err != nil:
				cfg["automerge"] = false
				u.Evidence = append(u.Evidence, model.Evidence{Kind: "automerge", From: "vulnerabilityAlerts.automerge", To: "off",
					Note: fmt.Sprintf("not armed: vulnerabilityAlerts.automergeMajorDelay %v", err)})
			case delay != "":
				u.Evidence = append(u.Evidence, model.Evidence{Kind: "automerge", From: "vulnerabilityAlerts.automerge", To: "on",
					Note: fmt.Sprintf("armed: vulnerabilityAlerts.automergeMajor lets a major security fix merge on a green pipeline, no sooner than %s after its merge request opens (vulnerabilityAlerts.automergeMajorDelay)", delay)})
			default:
				u.Evidence = append(u.Evidence, model.Evidence{Kind: "automerge", From: "vulnerabilityAlerts.automerge", To: "on",
					Note: "armed: vulnerabilityAlerts.automergeMajor lets a major security fix merge on a green pipeline"})
			}
			return
		}
	}
	cfg["automerge"] = false
	u.Evidence = append(u.Evidence, model.Evidence{Kind: "automerge", From: "vulnerabilityAlerts.automerge", To: "off",
		Note: "not armed: a major security fix is opened for review, never merged automatically; vulnerabilityAlerts.automergeMajor: true would let it"})
}

// automergeMajorDelay reads vulnerabilityAlerts.automergeMajorDelay: the
// age as written, "" for none (absent, null, "" or "0"), or an error for
// a value that is not one.
func automergeMajorDelay(va map[string]any) (string, error) {
	raw, ok := va["automergeMajorDelay"]
	if !ok || raw == nil {
		return "", nil
	}
	s, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("is %v, not an age such as \"2 hours\"", raw)
	}
	d, err := planner.ParseAge(s)
	if err != nil {
		return "", fmt.Errorf("does not parse: %w", err)
	}
	if d <= 0 {
		return "", nil
	}
	return strings.TrimSpace(s), nil
}

// majorSecurityMergeDelay is the wait an automerging major security fix
// takes after its merge request opens (model.Branch.MergeDelay): the
// configured vulnerabilityAlerts.automergeMajorDelay, read off the
// configuration holdMajorSecurityFix left. Every other update, and a fix
// that does not automerge, has none.
func majorSecurityMergeDelay(cfg map[string]any, u model.Update) string {
	if !u.SecurityFix || u.Type != model.UpdateMajor {
		return ""
	}
	if armed, _ := cfg["automerge"].(bool); !armed {
		return ""
	}
	va, ok := cfg["vulnerabilityAlerts"].(map[string]any)
	if !ok {
		return ""
	}
	if on, _ := va["automergeMajor"].(bool); !on {
		return ""
	}
	delay, err := automergeMajorDelay(va)
	if err != nil {
		return ""
	}
	return delay
}

// applyUpdateRules is the per-update pass: the rules see the update type,
// and the policy they select decides whether the update is acted on now.
// Held, not deleted: the plan still says what would have happened and why
// not, with the thaw time and the rule that held it.
//
// written reports whether a rule wrote automergeSchedule for the update
// (planner.MergeSchedule).
func applyUpdateRules(engine *rules.Engine, base map[string]any, u model.Update, now time.Time, floor *ageRule) (_ model.Update, _ map[string]any, written bool, _ error) {
	// The rules were written for Renovate and see the type Renovate would
	// report: a majorAvailable update is a major to them.
	subject := rules.SubjectOf(u.Dep, u.Type.Renovate().String())
	if u.Type == model.UpdateLockFileMaintenance {
		subject = lockRefreshSubject(subject)
	}
	if u.Effective != model.RiskUnknown {
		subject.Effective = u.Effective.String()
	}
	res := resolveUpdate(engine, base, subject, u.Type)
	// The update type's own object, already merged by resolveUpdate and
	// rewritten to the values the rules left; this overlay is idempotent.
	cfg := planner.Overlay(res.Config, u.Type)
	// The safety rule of the effective label: it may relax an automerge
	// only where a rule says the analyzer's word is to be trusted. An
	// automerge that a matchEffective rule switched on stays off without
	// trustEffective, and the plan says so on the update.
	if on, _ := cfg["automerge"].(bool); on && u.Effective != model.RiskUnknown && u.Effective < u.Declared {
		trusted, _ := cfg["trustEffective"].(bool)
		if !trusted && wroteByEffectiveRule(engine, res, "automerge") {
			// Both views: the policy reads the overlay, the branch's name
			// and merge request read the rules' own result.
			cfg["automerge"] = false
			res.Config["automerge"] = false
			// The naming merges the update type's object again; it must
			// carry the same answer, or digest.automerge arms it anyway.
			if obj, ok := res.Config[planner.UpdateTypeKey(u.Type)].(map[string]any); ok {
				if _, has := obj["automerge"]; has {
					obj = maps.Clone(obj)
					obj["automerge"] = false
					res.Config[planner.UpdateTypeKey(u.Type)] = obj
				}
			}
			// Opened, not merged on its own; the evidence table says why.
			u.Evidence = append(u.Evidence, model.Evidence{Kind: "automerge", From: u.Declared.String(), To: u.Effective.String(),
				Note: fmt.Sprintf("not armed: %s set it on the analyzer's %s over a declared %s; trustEffective: true would let it", lastWriter(res, "automerge"), u.Effective, u.Declared)})
		}
	}
	if u.SecurityFix && u.Type == model.UpdateLockFileMaintenance {
		cfg = securityLockOverlay(cfg)
	} else if u.SecurityFix && len(u.TransitiveFixes) > 0 {
		// A bump that moves a transitive package off an advisory keeps
		// its branch and takes when and how a security fix runs; a major
		// is opened, never merged on its own, as below.
		cfg = transitiveSecurityOverlay(cfg)
		holdMajorSecurityFix(cfg, &u)
	} else if u.SecurityFix {
		// Measured: a security fix travels under the vulnerabilityAlerts
		// object - its own branch topic, the security label, no release
		// age, no schedule, no dashboard approval - forced over whatever
		// the rules said. The branch is named from the same view.
		cfg = planner.OverlayKey(cfg, "vulnerabilityAlerts")
		// Measured on the estate: a composer security fix is titled "to
		// ^11.5.50" - the manager's bump, not the object's update-lockfile
		// - so the strategy the pre-lookup rules gave the dependency
		// stands; the planner already used it to pick the fix.
		holdMajorSecurityFix(cfg, &u)
	}
	policy := planner.PolicyOf(cfg, func(key string) model.Origin { return origin(res, key) })
	if res.SkipReason != "" {
		policy.Enabled = false
	}
	if u.SecurityFix && len(u.TransitiveFixes) == 0 {
		if enabled, ok := cfg["enabled"].(bool); ok {
			policy.Enabled = enabled
		}
	}
	// A fix for a CVE CISA lists as exploited waits for no soak and no
	// approval, whatever the configuration says: the soak guards against a
	// bad release, and an exploited vulnerability is the worse risk. A major
	// fix is no exception - it opens and says so (the dashboard's KEV
	// section, the merge request), it is not held for a person to find.
	if cves := u.ExploitedFix(); len(cves) > 0 {
		kevOrigin := model.Origin{Source: "kev", Pointer: strings.Join(cves, ","), Rule: model.NoRule}
		policy.MinimumReleaseAge = ""
		policy.Origins["minimumReleaseAge"] = kevOrigin
		policy.DashboardApproval = false
		policy.Origins["dependencyDashboardApproval"] = kevOrigin
	}
	// The project's release age raises pinup's, never lowers it - and for a
	// security fix too, which otherwise travels with none, wherever the
	// lock's tool cannot be told to set the age aside: the package manager
	// refuses a version younger than its age whatever pinup's reason for
	// proposing it - npm by looping, pnpm and yarn by failing. A fix it
	// will not install is a fix that lands nowhere. Where it can (npm's and
	// pnpm's lock, whatifRun.liftsAge), the caller passes no floor and the
	// lock refresh carries the tool's override.
	if floor != nil {
		floor.raise(&policy)
	}
	decided, err := planner.Decide(u, policy, now)
	written = len(res.Wrote["automergeSchedule"]) > 0
	if u.SecurityFix {
		return decided, cfg, written, err
	}
	return decided, res.Config, written, err
}

// automergeScheduleConfigured reports whether the resolved configuration -
// the repository's, a preset's, the runner's - sets automergeSchedule at the
// top or in the update type's own object, rather than leaving it at the
// builtin default.
func automergeScheduleConfigured(r *config.Resolved, t model.UpdateType) bool {
	for _, p := range []string{"/automergeSchedule", "/" + planner.UpdateTypeKey(t) + "/automergeSchedule"} {
		if by := configuredBy(r, p); by != "" && by != config.DefaultsSource {
			return true
		}
	}
	return false
}

// lockRefreshSubject is what a rule sees of a lock refresh. Renovate builds
// the refresh from the package file's configuration (flatten.ts), with no
// dependency in it: a rule naming packages, dependencies, datasources or
// versions never matches it - matchPackageNames ["*"] included, since the
// matcher returns false for a missing name. pinup's refresh carries the
// placeholder name "lock file" for the plan and the dashboard; the rules
// must not see it. The manager, the file and the update type stay.
func lockRefreshSubject(s rules.Subject) rules.Subject {
	return rules.Subject{Manager: s.Manager, PackageFile: s.PackageFile, UpdateType: s.UpdateType}
}

// resolveUpdate is Renovate's per-update merge (lib/workers/repository/
// updates/flatten.ts): the package rules, the update type's own object over
// their result, and the rules once more, "in case any were added by the
// updateType config". A rule therefore wins over the object: automerge:
// false on a digest update beats :automergeDigest's digest.automerge, and a
// rule's schedule beats lockFileMaintenance.schedule. Until 2026-10-06 pinup
// stopped after the object, so the object won and such a rule was inert.
//
// The object stays in the result, rewritten to the values the second pass
// left, because the branch naming merges it again (planner.Name); merging
// the final values over themselves changes nothing. description appends,
// so the second pass would list every rule twice; it keeps the first pass's.
func resolveUpdate(engine *rules.Engine, base map[string]any, subject rules.Subject, t model.UpdateType) rules.Resolution {
	first := engine.Apply(base, subject)
	second := engine.Apply(planner.Overlay(first.Config, t), subject)
	if d, ok := first.Config["description"]; ok {
		second.Config["description"] = d
	} else {
		delete(second.Config, "description")
	}
	key := planner.UpdateTypeKey(t)
	if obj, ok := second.Config[key].(map[string]any); ok {
		synced := make(map[string]any, len(obj))
		for k, v := range obj {
			if final, ok := second.Config[k]; ok {
				synced[k] = final
			} else {
				synced[k] = v
			}
		}
		second.Config[key] = synced
	}
	return second
}

// wroteByEffectiveRule reports whether the rule that last wrote key was one
// matching on the analyzer's label.
func wroteByEffectiveRule(engine *rules.Engine, res rules.Resolution, key string) bool {
	chain := res.Wrote[key]
	if len(chain) == 0 {
		return false
	}
	idx := chain[len(chain)-1]
	for _, r := range engine.Rules {
		if r.Index == idx {
			return r.UsesEffective
		}
	}
	return false
}

func lastWriter(res rules.Resolution, key string) string {
	chain := res.Wrote[key]
	if len(chain) == 0 {
		return "the base configuration"
	}
	return fmt.Sprintf("packageRules[%d]", chain[len(chain)-1])
}

func origin(res rules.Resolution, key string) model.Origin {
	chain := res.Wrote[key]
	if len(chain) == 0 {
		return model.Origin{Source: "config", Rule: model.NoRule}
	}
	return model.Origin{Source: "packageRules", Rule: chain[len(chain)-1]}
}

// advisoryChecker is what the run asks about advisories; osv.Client is
// the one that talks to OSV, the golden harness replays recorded answers.
type advisoryChecker interface {
	Check(ctx context.Context, vs versioning.Registry, queries []osv.Query) ([]osv.Finding, error)
}

// checkAdvisories is the vulnerability fast path's first half: every
// dependency at a single version is asked about at the advisory database
// (osvVulnerabilityAlerts), and one that is affected gets its advisories
// and the highest fix version written on it for the planner. A database
// that cannot be reached is a warning, never a failed run - the ordinary
// updates still happen. Measured: Renovate queries npm and Packagist
// dependencies this way and skips a range like ^1.2.5.
func checkAdvisories(ctx context.Context, client advisoryChecker, cfg map[string]any, deps []model.Dependency, defaultVersioning func(string) string, releasesOf func(model.Dependency) *model.ReleaseSet) ([]model.Warning, *model.AdvisoryCoverage) {
	if on, _ := cfg["osvVulnerabilityAlerts"].(bool); !on {
		return nil, nil
	}
	if va, ok := cfg["vulnerabilityAlerts"].(map[string]any); ok {
		if enabled, ok := va["enabled"].(bool); ok && !enabled {
			return nil, nil
		}
	}
	custom := customOSVEcosystems(cfg)
	coverage := &model.AdvisoryCoverage{NotCovered: map[string]int{}, WithdrawalOnly: map[string]int{}, Reasons: map[string]int{}}
	notAsked := func(d *model.Dependency, reason string) {
		d.AdvisoryCoverage = &model.DependencyCoverage{State: model.NotCovered, Reason: reason}
		coverage.NotCovered[d.Datasource]++
		coverage.Reasons[reason]++
	}
	var queries []osv.Query
	var index []int
	schemes := wire.Versionings()
	for i, d := range deps {
		if (d.SkipReason != "" && d.SkipReason != d.Disabled) || d.CurrentValue == "" {
			continue
		}
		scheme := d.Versioning
		if scheme == "" {
			scheme = defaultVersioning(d.Datasource)
		}
		eco := custom[d.Datasource]
		explicit := d.OSVPackage != nil
		if explicit {
			eco = d.OSVPackage.Ecosystem
		}
		if !asks(client, osv.Query{Datasource: d.Datasource, Versioning: scheme, Ecosystem: eco, Explicit: explicit}) {
			reason := model.ReasonNoEcosystem
			if eco != "" || osv.Ecosystem(d.Datasource) != "" {
				reason = model.ReasonOtherVersioning
			}
			notAsked(&deps[i], reason)
			continue
		}
		if osv.Ecosystem(d.Datasource) == "" || explicit {
			deps[i].OSVEcosystem = eco
		}
		name := d.PackageName
		if name == "" {
			name = d.DepName
		}
		if explicit {
			name = d.OSVPackage.Name
		}
		// The version actually in use: the lock's when there is one -
		// a range like ^4.0.0 says nothing about what is installed, and
		// Renovate opened vitest's security fix from the lock. A range
		// without a lock is asked about the lowest release it admits.
		// Measured: sylius/sylius "^2.0" and no composer.lock gets
		// "update dependency sylius/sylius to ^2.0.18 [security]".
		version := d.CurrentValue
		if d.LockedVersion != "" {
			version = d.LockedVersion
		}
		v, err := schemes.Get(scheme)
		if err != nil {
			notAsked(&deps[i], model.ReasonNoVersion)
			continue
		}
		if d.Datasource == "golang-version" && !explicit && !osv.StdlibVersion(version) {
			notAsked(&deps[i], model.ReasonNoVersion)
			continue
		}
		if !v.IsVersion(version) {
			version = lowestAdmitted(v, version, releasesOf(d))
			if version == "" {
				notAsked(&deps[i], model.ReasonNoVersion)
				continue
			}
		}
		queries = append(queries, osv.Query{Datasource: d.Datasource, PackageName: name, Version: version, Versioning: scheme, Ecosystem: eco, Explicit: explicit})
		index = append(index, i)
		deps[i].AdvisoryCoverage = &model.DependencyCoverage{State: model.CoveredByAdvisories, Sources: advisorySourceNames(client, d.Datasource)}
	}
	coverage.Asked = len(queries)
	if len(queries) == 0 {
		return nil, coverage
	}
	// A Packagist advisory names no fix, only the range it covers; with
	// the releases the lookup found, the fix is the lowest one the range
	// no longer covers.
	if ra, ok := client.(releaseAware); ok {
		known := map[string][]string{}
		for _, i := range index {
			d := deps[i]
			if d.Datasource != "packagist" {
				continue
			}
			if rs := releasesOf(d); rs != nil {
				for _, r := range rs.Releases {
					known[cmp.Or(d.PackageName, d.DepName)] = append(known[cmp.Or(d.PackageName, d.DepName)], r.Version)
				}
			}
		}
		client = ra.withReleases(func(pkg string) []string { return known[pkg] })
	}
	findings, err := client.Check(ctx, schemes, queries)
	if err != nil {
		return []model.Warning{{Stage: "lookup", Msg: fmt.Sprintf("advisory database: %v; updates are planned without vulnerability alerts", err)}}, coverage
	}
	var warns []model.Warning
	for k, f := range findings {
		d := &deps[index[k]]
		for _, w := range f.Warnings {
			warns = append(warns, model.Warning{Stage: "lookup", File: d.File, Msg: d.DepName + ": " + w})
		}
		if len(f.Advisories) == 0 {
			continue
		}
		for _, a := range f.Advisories {
			d.Advisories = append(d.Advisories, model.Advisory{
				ID: a.ID, Aliases: a.Aliases, Summary: a.Summary, Severity: a.Severity, Fixed: a.Fixed, Published: a.Published,
			})
		}
		d.VulnerabilityBound = f.Bound
	}
	return warns, coverage
}

// customOSVEcosystems maps "custom.<name>" to the advisory ecosystem its
// configuration names (customDatasources.<name>.osvEcosystem). A custom
// datasource without one is not asked - pinup cannot know what a URL
// template serves - and counts as not covered.
//
// Not covered means neither source asks: Packagist (advisorySources) is
// asked only about packagist dependencies, which OSV asks as well, so what
// osv.Asks rejects is exactly what no advisory database sees.
func customOSVEcosystems(cfg map[string]any) map[string]string {
	out := map[string]string{}
	defs, _ := cfg["customDatasources"].(map[string]any)
	for name, v := range defs {
		def, _ := v.(map[string]any)
		if eco, _ := def["osvEcosystem"].(string); eco != "" {
			out["custom."+name] = eco
		}
	}
	return out
}

// lowestAdmitted is the lowest release a range admits, "" when none is
// known: what a range without a lock is taken to be running. An OR of
// ranges is not asked at all - measured in the pinned container: "^2.0",
// ">=7.0 <7.5" and "3.0.*" resolve to their lowest release, "^6.4 || ^7.4"
// is skipped as an unsupported version, and the estate's symfony packages
// carry exactly that shape without a security branch.
func lowestAdmitted(v versioning.Versioning, rng string, rs *model.ReleaseSet) string {
	if rs == nil || strings.Contains(rng, "||") {
		return ""
	}
	var admitted []string
	for _, r := range rs.Releases {
		if v.IsVersion(r.Version) && v.Satisfies(r.Version, rng) {
			admitted = append(admitted, r.Version)
		}
	}
	if len(admitted) == 0 {
		return ""
	}
	return versioning.Sort(v, admitted)[0]
}

// advisoryStore adapts the lookup cache to the advisory client: a record
// is keyed by id and modification time, so it never goes stale, and thirty
// days is only how long an unreferenced one lingers.
type advisoryStore struct {
	cache lookup.Cache
	now   time.Time
	// warn receives a cache write failure; nil drops it.
	warn func(string)
}

func (s advisoryStore) Get(key string) ([]byte, bool) {
	payload, fresh, err := s.cache.GetReleases("advisory\x00"+key, 30*24*time.Hour, s.now)
	return payload, err == nil && fresh && len(payload) > 0
}

func (s advisoryStore) Put(key string, payload []byte) {
	if err := s.cache.PutReleases("advisory\x00"+key, payload, s.now); err != nil && s.warn != nil {
		s.warn(fmt.Sprintf("cache: advisory %s: %v", key, err))
	}
}

// customDatasourcesHook lets whatif build the datasources a configuration
// declares, with the same client the fixed ones use.
// fetchWith reads a URL's body through the shared client, for the
// manifests an artifactManifests entry names by url: host rules apply as
// for a custom datasource, and a non-2xx answer is the error.
func fetchWith(client *httpx.Client) func(context.Context, string) ([]byte, error) {
	if client == nil {
		return nil
	}
	return func(ctx context.Context, rawURL string) ([]byte, error) {
		resp, err := client.Get(ctx, rawURL, httpx.ReqOptions{})
		if err != nil {
			return nil, err
		}
		return resp.Body, nil
	}
}

func customDatasourcesHook(client *httpx.Client, o wire.DatasourceOptions) func(map[string]model.CustomDatasource) lookup.Registry {
	views := o.ApkViews
	if views == nil {
		views = wire.DefaultApkViews()
	}
	return func(defs map[string]model.CustomDatasource) lookup.Registry {
		return wire.CustomDatasources(client, defs, views)
	}
}

// intOf reads a JSON number as an int; anything else is zero.
// rebaseWhenOf keeps rebaseWhen only where it changes what a run does, so a
// plan names it exactly when it matters: config:recommended sets "auto", and
// every existing plan would otherwise gain a field that changes nothing.
func rebaseWhenOf(v any) string {
	if s := stringOf(v); s == "conflicted" {
		return s
	}
	return ""
}

// isFalse is whether a value is the JSON literal false; unset is not.
func isFalse(v any) bool {
	b, ok := v.(bool)
	return ok && !b
}

func intOf(v any) int {
	f, ok := v.(float64)
	if !ok {
		return 0
	}
	return int(f)
}

// lockedVersions reads the lock file next to a manifest, once, and returns
// the versions it pins by package name. A manager receives the manifest
// only; the lock is the run's to read. A missing lock is nothing pinned; an
// unreadable one is a warning, since "no locked version" is a different
// fact from "the lock could not be read".
// lockFilesOf is the lock files an extraction names: on the result, or on
// any of its dependencies - sorted first is not necessarily one that has a
// lock (go.mod's go directive has none, its modules do).
func lockFilesOf(res extract.Result) []string {
	if len(res.LockFiles) > 0 {
		return res.LockFiles
	}
	for _, d := range res.Deps {
		if len(d.LockFiles) > 0 {
			return d.LockFiles
		}
	}
	return nil
}

// lockFile is what a manifest's lock file pins: versions by package name,
// registries by package name where the lock names one (terraform), and the
// lock's name relative to the manifest's directory.
type lockFile struct {
	versions   map[string]string
	registries map[string]string
	name, dir  string
}

// lockedVersions reads the first lock file present of the candidates and
// returns what it pins. A composer or npm lock sits beside its manifest; a
// terraform lock sits wherever init ran, at the manifest's directory or an
// ancestor of it (measured: a module's versions.tf three directories down
// carries the root lock's versions), so the search walks up to the root.
func lockedVersions(root, manifest, manager string, lockFiles []string, plan *model.Plan) lockFile {
	if len(lockFiles) == 0 {
		return lockFile{}
	}
	dirs := []string{filepath.Dir(manifest)}
	// terraform: init ran at the manifest's directory or an ancestor. npm:
	// a workspace member's versions are in the root's lock (measured
	// 2026-09-15: nozzleops/platform, four package.json under one
	// package-lock.json - a pnpm-lock.yaml since, see unrefreshableLocks).
	if manager == "terraform" || manager == "npm" {
		for d := dirs[0]; d != "." && d != "/" && d != ""; {
			d = filepath.Dir(d)
			dirs = append(dirs, d)
		}
	}
	for _, dir := range dirs {
		for _, name := range lockFiles {
			path := filepath.Join(dir, name)
			raw, err := os.ReadFile(filepath.Join(root, path))
			if err != nil {
				continue
			}
			member := ""
			if dir != filepath.Dir(manifest) {
				member, _ = filepath.Rel(dir, filepath.Dir(manifest))
			}
			locked, err := wire.LockedVersionsFor(manager, raw, member)
			if err != nil {
				plan.Warnings = append(plan.Warnings, model.Warning{Stage: "extract", File: path, Msg: err.Error()})
				continue
			}
			return lockFile{versions: locked, registries: wire.LockedRegistries(manager, raw), name: name, dir: dir}
		}
	}
	return lockFile{}
}

// unrefreshableLocks are the lock files of a manager's ecosystem that pinup
// can neither read nor regenerate. Where one sits beside or above a
// manifest, an edit to the manifest leaves it behind: the manifest names
// one version, the lock another, and the next frozen install fails. That is
// what a manifest-only branch did to nozzleops/platform from 2026-09-17 -
// a pnpm workspace, four package.json and one pnpm-lock.yaml, the lock two
// bumps behind within a week. pnpm's lock has been read and refreshed
// since; bun's is the one left, and a lock added here is held, not broken.
var unrefreshableLocks = map[string][]string{
	"npm": {"bun.lock", "bun.lockb"},
}

// foreignLock is the path of an unrefreshable lock governing manifest: in
// its directory or, for npm, where a workspace root may keep it, an
// ancestor's. Empty when there is none.
func foreignLock(root, manifest, manager string) string {
	names := unrefreshableLocks[manager]
	if len(names) == 0 {
		return ""
	}
	for d := filepath.Dir(manifest); ; d = filepath.Dir(d) {
		for _, name := range names {
			if _, err := os.Stat(filepath.Join(root, d, name)); err == nil {
				return filepath.Join(d, name)
			}
		}
		if d == "." || d == "/" || d == "" {
			return ""
		}
	}
}

// postUpgradeOf reads an update's resolved postUpgradeTasks object.
func postUpgradeOf(cfg map[string]any) (plugin.PostUpgrade, bool) {
	obj, ok := cfg["postUpgradeTasks"].(map[string]any)
	if !ok {
		return plugin.PostUpgrade{}, false
	}
	pu := plugin.PostUpgrade{
		Commands:      stringList(obj["commands"]),
		ExecutionMode: model.ExecutionMode(stringOf(obj["executionMode"])),
		FileFilters:   stringList(obj["fileFilters"]),
		Origin:        model.Origin{Source: "config", Rule: model.NoRule},
	}
	// Only a JSON true opts in: a string "true" is no decision to drop
	// anything, and a bump that silently stopped coming is the failure
	// this key can cause.
	pu.DropWhenUnchanged, _ = obj["dropWhenUnchanged"].(bool)
	return pu, len(pu.Commands) > 0
}

// stringsOf reads a JSON list of strings; anything else is none.
func stringsOf(v any) []string {
	items, _ := v.([]any)
	var out []string
	for _, it := range items {
		if s, ok := it.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

func stringOf(v any) string {
	s, _ := v.(string)
	return s
}

func stringList(v any) []string {
	items, ok := v.([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, it := range items {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// tasksFor composes a branch's tasks: one lock refresh per (manager,
// directory) whose lock the run read and whose manifest the branch edits,
// then the postUpgradeTasks of its updates, deduplicated by command. The
// hold, when set, names the first thing that stops the branch: a refused
// command, a missing toolchain, or a lock the branch would leave behind.
func tasksFor(b model.Branch, updates []model.Update, postUpgrade map[string]plugin.PostUpgrade, locks, foreign map[string]string, allowed []string, lookPath func(string) (string, error)) ([]model.Task, *model.Block) {
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	var mine []model.Update
	for _, u := range updates {
		if keys[u.Key()] && !u.Blocked() {
			mine = append(mine, u)
		}
	}
	var tasks []model.Task
	// Lock refreshes, one per manager and directory, in a stable order.
	type lockKey struct{ manager, dir string }
	names := map[lockKey][]string{}
	maintenance := map[lockKey]bool{}
	// What a security fix asks of the lock's tool: the locked packages a
	// maintenance refresh must move (its advisories), and whether a direct
	// bump on the lock is a security fix that may take a version younger
	// than the project's release age.
	lifts := map[lockKey][]model.Lift{}
	security := map[lockKey]bool{}
	// The transitive packages a bump is a security fix for: not lifted by
	// a task of their own - the bump's refresh moves them or nothing does -
	// but read back after it, like a maintenance refresh's lifts.
	moved := map[lockKey][]model.Advisory{}
	var order []lockKey
	for _, u := range mine {
		dir := filepath.Dir(u.Dep.File)
		if dir == "." {
			dir = ""
		}
		k := lockKey{u.Dep.Manager, dir}
		if u.Type == model.UpdateLockFileMaintenance {
			if !maintenance[k] {
				maintenance[k] = true
				order = append(order, k)
			}
			if u.SecurityFix {
				lifts[k] = append(lifts[k], liftsOf(u.Dep.Advisories)...)
			}
			continue
		}
		if u.SecurityFix {
			security[k] = true
		}
		moved[k] = append(moved[k], u.TransitiveFixes...)
		if locks[u.Dep.Manager+"|"+filepath.Dir(u.Dep.File)] == "" {
			// No lock pinup reads: a manifest-only edit is the whole
			// change - unless a lock it cannot refresh governs this
			// manifest, in which case the edit alone would break it.
			if f := foreign[u.Dep.Manager+"|"+filepath.Dir(u.Dep.File)]; f != "" {
				return nil, &model.Block{Reason: model.BlockPluginRequired, Org: model.Origin{Source: "pinup", Rule: model.NoRule},
					Note: fmt.Sprintf("%s governs %s and pinup cannot refresh it; the branch would leave the lock behind its manifest", f, u.Dep.File)}
			}
			continue
		}
		if _, seen := names[k]; !seen {
			order = append(order, k)
		}
		names[k] = append(names[k], u.Dep.DepName)
	}
	// One refresh per lock, not per manifest: a workspace member's lock
	// is the root's, so the refresh runs where the lock is and regenerates
	// it whole, as every manifest under it now reads - naming the member's
	// packages there would add them to the root instead. A root manifest's
	// own refresh on the same lock folds into that one.
	type refresh struct {
		lockFile    string
		names       []string
		maintenance bool
		whole       bool
		security    bool
		lifts       []model.Lift
		moved       []model.Advisory
	}
	byLock := map[lockKey]*refresh{}
	var lockOrder []lockKey
	for _, k := range order {
		lockFile := locks[k.manager+"|"+k.dir]
		if lockFile == "" && k.dir == "" {
			lockFile = locks[k.manager+"|."]
		}
		dir, whole := k.dir, false
		if strings.Contains(lockFile, "/") {
			dir = filepath.Clean(filepath.Join(k.dir, filepath.Dir(lockFile)))
			if dir == "." {
				dir = ""
			}
			lockFile, whole = filepath.Base(lockFile), true
		}
		at := lockKey{k.manager, dir}
		r, seen := byLock[at]
		if !seen {
			r = &refresh{lockFile: lockFile}
			byLock[at] = r
			lockOrder = append(lockOrder, at)
		}
		r.names = append(r.names, names[k]...)
		r.maintenance = r.maintenance || maintenance[k]
		r.whole = r.whole || whole
		r.security = r.security || security[k]
		r.lifts = append(r.lifts, lifts[k]...)
		r.moved = append(r.moved, moved[k]...)
	}
	for _, at := range lockOrder {
		r := byLock[at]
		refreshNames := r.names
		if r.whole {
			refreshNames = nil
		}
		t, ok := plugin.LockRefresh(at.manager, at.dir, r.lockFile, refreshNames, r.maintenance, r.security)
		if !ok && r.maintenance {
			// A maintenance branch is nothing but its refresh; without a
			// refresh for this manager's lock it would be a branch with
			// no edit and no task, which the runner skips without a word
			// and the comparison reads as planned and never opened
			// (measured 2026-09-16: infra-repo's .terraform.lock.hcl).
			return tasks, &model.Block{Reason: model.BlockPluginRequired, Org: model.Origin{Source: "pinup", Rule: model.NoRule},
				Note: fmt.Sprintf("no lock refresh for %s (%s)", at.manager, filepath.Join(at.dir, r.lockFile))}
		}
		if ok {
			if !r.maintenance {
				t.Lifts = liftsOf(r.moved)
			}
			tasks = append(tasks, t)
		}
		// The security half of a maintenance refresh: the advised packages
		// alone, past the release age the routine refresh above keeps.
		if lift, ok := plugin.SecurityLift(at.manager, at.dir, r.lockFile, r.lifts); ok && r.maintenance {
			tasks = append(tasks, lift)
		}
	}
	// postUpgradeTasks: grouped by the rule object that set them, so a
	// branch-mode command carries every update the same object applies to.
	type puKey struct {
		commands, mode, filters string
		drop                    bool
	}
	groups := map[puKey][]model.Update{}
	confs := map[puKey]plugin.PostUpgrade{}
	var puOrder []puKey
	// dropWhenUnchanged decides for the whole branch, so it holds only
	// when every update on the branch asked for it: an update whose own
	// configuration did not would otherwise be dropped with the others.
	droppable := len(mine) > 0
	for _, u := range mine {
		pu, ok := postUpgrade[u.Key()]
		if !ok || !pu.DropWhenUnchanged {
			droppable = false
		}
		if !ok {
			continue
		}
		k := puKey{strings.Join(pu.Commands, "\x00"), string(pu.ExecutionMode), strings.Join(pu.FileFilters, "\x00"), pu.DropWhenUnchanged}
		if _, seen := groups[k]; !seen {
			puOrder = append(puOrder, k)
			confs[k] = pu
		}
		groups[k] = append(groups[k], u)
	}
	for _, k := range puOrder {
		pu := confs[k]
		pu.DropWhenUnchanged = pu.DropWhenUnchanged && droppable
		compiled, err := plugin.Compile(pu, groups[k], allowed)
		if err != nil {
			return tasks, &model.Block{Reason: model.BlockTaskRefused, Org: pu.Origin, Note: err.Error()}
		}
		tasks = append(tasks, compiled...)
	}
	if lookPath != nil && len(tasks) > 0 {
		r := &plugin.Runner{LookPath: lookPath}
		if err := r.Available(tasks); err != nil {
			return tasks, &model.Block{Reason: model.BlockPluginRequired, Org: model.Origin{Source: "pinup", Rule: model.NoRule}, Note: err.Error()}
		}
	}
	return tasks, nil
}

// noteFetcher is what the run asks for release notes; changelog.Fetcher
// is the one implementation, and a test hands in a fake.
type noteFetcher interface {
	Notes(ctx context.Context, sourceURL string, v versioning.Versioning, current, target string) ([]model.ReleaseNote, string, error)
}

// fillNotes gives every update on a branch the run will push the release
// notes between its current and its new version, and the forge's compare
// link. Held updates get none: their merge request does not exist yet,
// and the notes are fetched the run it does. A digest move has no
// versions to span; a lock-file maintenance names no dependency. A fetch
// that fails leaves the update without notes and says so in a warning -
// the update itself is fine, only the description is poorer.
func fillNotes(ctx context.Context, f noteFetcher, plan *model.Plan, off map[string]bool, schemes versioning.Registry, defaultVersioning func(string) string) []model.Warning {
	index := map[string]int{}
	for i, u := range plan.Updates {
		index[u.Key()] = i
	}
	var warnings []model.Warning
	fetched := map[string]bool{}
	for _, b := range plan.Branches {
		if b.SuppressedBy != "" {
			continue
		}
		for _, k := range b.UpdateKeys {
			i, ok := index[k]
			if !ok || fetched[k] || off[k] {
				continue
			}
			fetched[k] = true
			u := &plan.Updates[i]
			current, target := u.Dep.CurrentValue, u.NewVersion
			if target == "" {
				target = u.NewValue
			}
			if u.Dep.LockedVersion != "" {
				current = u.Dep.LockedVersion
			}
			switch {
			case u.Dep.SourceURL == "", current == "", target == "", current == target:
				continue
			case u.Type == model.UpdateDigest, u.Type == model.UpdatePinDigest, u.Type == model.UpdateLockFileMaintenance:
				continue
			}
			scheme := u.Dep.Versioning
			if scheme == "" {
				scheme = defaultVersioning(u.Dep.Datasource)
			}
			v, err := schemes.Get(scheme)
			if err != nil {
				continue
			}
			notes, compare, err := f.Notes(ctx, u.Dep.SourceURL, v, current, target)
			u.Notes, u.CompareURL = notes, compare
			if err != nil {
				warnings = append(warnings, model.Warning{Stage: "changelog", Msg: fmt.Sprintf("%s: %v", u.DepKey, err)})
			}
		}
	}
	return warnings
}

// liftByDashboard clears a branch's hold when the dashboard ticked the box
// for it: the named block leaves every member update, the branch's
// suppression is recomputed from what remains, and the branch carries the
// dashboard as an origin.
//
// A schedule hold that surfaces behind a lifted one goes in the same run.
// The dashboard shows one box per branch, for the hold in front, and a run
// clears every box it read. Without this, a branch held by its release age
// AND its schedule could never be created by hand: the age box lifted the
// age, the schedule held the branch, the box was cleared, and the next run
// showed the age box again (wolfi-packages, frankenphp 1.13.0, 2026-10-04).
// The schedule only says when; the tick said now - the reason liftForOpen
// lifts it for an open request. An approval or a release age behind the
// lifted hold stays: those are decisions, and each has its own box.
func liftByDashboard(b *model.Branch, updates []model.Update, checks report.Checks) {
	ticked := false
	for b.SuppressedBy != "" {
		reason := b.SuppressedBy
		if !checks.Lifted(b.Name, reason) && !(ticked && reason == model.BlockSchedule) {
			return
		}
		lift(b, updates, reason, model.Origin{Source: "dashboard", Pointer: string(reason), Rule: model.NoRule})
		ticked = true
	}
}

// liftForOpen clears a schedule hold on a branch whose merge request is
// already open: the window gates creation, and a request that exists is
// rebased whatever the hour, as Renovate's updateNotScheduled default
// does. It is not merged whatever the hour: the merge waits for the
// branch's merge window, judged when merging (runner.mergeWindowOpen).
// Through 0.65.4 the lift took the merge with it - devops/gitops-repo!8807, a
// mariadb bump under a night window, was rebased by the four-hourly run at 08:56 and
// merged by the arm watch at 09:13 Berlin, and every tenant's database
// restarted in the daytime (2026-11-11). Any other hold - an approval, a
// release age - stays; those are decisions, not timing.
func liftForOpen(b *model.Branch, updates []model.Update, open map[string]bool) {
	if b.SuppressedBy != model.BlockSchedule || !open[b.Name] {
		return
	}
	lift(b, updates, model.BlockSchedule, model.Origin{Source: "existing", Pointer: "schedule", Rule: model.NoRule})
}

// lift removes the named block from every member update of the branch,
// recomputes the branch's suppression from what remains and records why
// on the branch.
func lift(b *model.Branch, updates []model.Update, reason model.BlockReason, why model.Origin) {
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	remaining := model.BlockReason("")
	for i := range updates {
		u := &updates[i]
		if !keys[u.Key()] {
			continue
		}
		kept := u.Blocks[:0]
		for _, blk := range u.Blocks {
			if blk.Reason != reason {
				kept = append(kept, blk)
			}
		}
		u.Blocks = kept
		u.SuppressedBy = ""
		if len(kept) > 0 {
			u.SuppressedBy = kept[0].Reason
			if remaining == "" {
				remaining = kept[0].Reason
			}
		}
	}
	b.SuppressedBy = remaining
	b.HeldWith = model.Block{}
	if reason == model.BlockSchedule {
		b.Schedule.Active = true
	}
	b.Prov = append(b.Prov, why)
}

// holdBranch marks a branch held for one reason: every update on it gets
// the block, the branch records it and carries no edits.
func holdBranch(b *model.Branch, updates []model.Update, block model.Block) {
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	for i := range updates {
		if keys[updates[i].Key()] && !updates[i].Blocked() {
			updates[i].Blocks = append(updates[i].Blocks, block)
			updates[i].SuppressedBy = block.Reason
		}
	}
	b.SuppressedBy = block.Reason
	b.Edits = nil
}

// lockMaintenance plans the lock-file refreshes lockFileMaintenance asks
// for: one per (manager, lock file) among the dependencies that carry a
// locked version, each an update of type lockFileMaintenance. A lock whose
// transitive packages carry advisories gets its refresh as a security fix -
// planned even where lockFileMaintenance is off, and released from its
// schedule by the vulnerabilityAlerts keys securityLockOverlay applies.
//
// narrowed - the fast lane, --package - plans the security refreshes alone.
// Routine maintenance has nothing to do with the package such a run is for,
// and the scheduled run plans it anyway; in the fast lane it ran composer
// or npm in every consumer that had a lock, and one consumer whose refresh
// could not be pushed failed the whole run, which was then retried:
// 2026-10-23, ai-ready-platform/platform/commerce failed 12 of the 18
// composed-default-pipelines runs of the night, each over 158 consumers.
func lockMaintenance(cfg map[string]any, deps []model.Dependency, locks map[string]string, transitive map[string][]model.Advisory, narrowed bool) []model.Update {
	on := false
	if lfm, ok := cfg["lockFileMaintenance"].(map[string]any); ok && !narrowed {
		on, _ = lfm["enabled"].(bool)
	}
	if !on && len(transitive) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []model.Update
	for _, d := range deps {
		if d.LockedVersion == "" || len(d.LockFiles) == 0 {
			continue
		}
		// A version pinned by an ancestor's lock names nothing to maintain
		// beside this manifest.
		name := locks[d.Manager+"|"+filepath.Dir(d.File)]
		if name == "" {
			continue
		}
		lock := filepath.Join(filepath.Dir(d.File), name)
		key := d.Manager + "|" + lock
		if seen[key] {
			continue
		}
		seen[key] = true
		found := transitive[key]
		if !on && len(found) == 0 {
			continue
		}
		out = append(out, model.Update{
			DepKey: "lockFileMaintenance|" + key,
			Dep: model.Dependency{
				Manager: d.Manager, File: lock, DepName: "lock file", CustomManager: model.NoCustomManager,
				Locus:      model.Locus{DigestStart: model.NoDigest, DigestEnd: model.NoDigest},
				Advisories: found,
			},
			Type: model.UpdateLockFileMaintenance, TimeSource: model.TimeUnknown,
			SecurityFix: len(found) > 0,
		})
	}
	return out
}

// liftsOf is what a security lock refresh must move: each advised package
// once, with the version the lock pins and the highest first-fixed version
// among its advisories - the one that clears them all.
func liftsOf(advisories []model.Advisory) []model.Lift {
	var out []model.Lift
	at := map[string]int{}
	for _, a := range advisories {
		i, seen := at[a.Package]
		if !seen {
			at[a.Package] = len(out)
			out = append(out, model.Lift{Package: a.Package, Installed: a.Installed, Fixed: a.Fixed})
			continue
		}
		if a.Fixed != "" && (out[i].Fixed == "" || npmScheme.Compare(a.Fixed, out[i].Fixed) > 0) {
			out[i].Fixed = a.Fixed
		}
	}
	return out
}

// lockSet is one lock file a refresh regenerates and every package it pins.
type lockSet struct {
	manager, path string
	versions      map[string]string
}

// addLockSet records a lock the run read. An npm workspace root is read
// once per member, each time with that member's view; the union is the
// lock.
func (r *whatifRun) addLockSet(manager string, lock lockFile) {
	path := filepath.Join(lock.dir, lock.name)
	key := manager + "|" + path
	ls, ok := r.lockSets[key]
	if !ok {
		ls = lockSet{manager: manager, path: path, versions: map[string]string{}}
	}
	for name, v := range lock.versions {
		if _, seen := ls.versions[name]; !seen {
			ls.versions[name] = v
		}
	}
	r.lockSets[key] = ls
}

// lockDatasources are the managers whose locks name packages OSV knows:
// the datasource each locked name is asked under.
var lockDatasources = map[string]string{"composer": "packagist", "npm": "npm"}

// checkLockedAdvisories asks the advisory database about every package a
// lock pins that no manifest names - the transitive ones checkAdvisories
// never sees, because only a dependency is extracted. Until 2026-10-03 a
// vulnerable transitive composer, pnpm or yarn package left only with the
// next nightly refresh, and an npm one (whose refresh was a no-op) never.
// What is found goes on the lock's refresh as a security fix; a fix outside
// the constraints of whatever requires the package is out of the refresh's
// reach, so each finding is also a warning, repeated every run while it
// lasts. Opt-in (osvTransitiveAlerts) under the same switches as the
// dependency check.
func checkLockedAdvisories(ctx context.Context, client advisoryChecker, cfg map[string]any, locks map[string]lockSet, deps []model.Dependency, defaultVersioning func(string) string) (map[string][]model.Advisory, []model.Warning) {
	locked := transitiveLocked(cfg, locks, deps, defaultVersioning)
	if len(locked) == 0 {
		return nil, nil
	}
	schemes := wire.Versionings()
	queries := make([]osv.Query, 0, len(locked))
	for _, l := range locked {
		queries = append(queries, osv.Query{Datasource: l.pkg.Datasource, PackageName: l.pkg.PackageName, Version: l.pkg.Version, Versioning: l.pkg.Versioning})
	}
	findings, err := client.Check(ctx, schemes, queries)
	if err != nil {
		return nil, []model.Warning{{Stage: "lookup", Msg: fmt.Sprintf("advisory database: %v; transitive packages are not checked", err)}}
	}
	out := map[string][]model.Advisory{}
	var warns []model.Warning
	for k, f := range findings {
		l := locked[k]
		path := locks[l.key].path
		for _, w := range f.Warnings {
			warns = append(warns, model.Warning{Stage: "lookup", File: path, Msg: l.pkg.PackageName + ": " + w})
		}
		if len(f.Advisories) == 0 {
			continue
		}
		ids := make([]string, 0, len(f.Advisories))
		for _, a := range f.Advisories {
			out[l.key] = append(out[l.key], model.Advisory{
				ID: a.ID, Aliases: a.Aliases, Summary: a.Summary, Severity: a.Severity, Fixed: a.Fixed, Published: a.Published,
				Package: l.pkg.PackageName, Installed: l.pkg.Version,
			})
			ids = append(ids, a.ID)
		}
		fix := "no fixed version"
		if f.Bound != "" {
			fix = "fixed in " + f.Bound
		}
		warns = append(warns, model.Warning{Stage: "lookup", File: path, Msg: fmt.Sprintf(
			"transitive %s %s: %s (%s); %s", l.pkg.PackageName, l.pkg.Version, strings.Join(ids, ", "), fix, reachOf(locks[l.key]))})
	}
	return out, warns
}

// reachOf says what can keep a transitive fix out of the lock's security
// refresh - the second half of the warning, after the advisory. Until
// 2026-10-24 it named the constraints alone, also where the project's
// release age was what held the fix: fast-uri 3.1.9 sat four days behind
// a seven-day min-release-age in ten repositories whose dashboards blamed
// ajv's ^3.0.1, which admitted it all along.
//
// gitlab-housekeeping matches the line up to the advisory's parentheses;
// this half is free text for the reader.
func reachOf(ls lockSet) string {
	if plugin.LiftsTransitive(ls.manager, ls.path) {
		return "the security lock refresh lifts it past any release age, as far as the constraints that require it allow"
	}
	return "the lock refresh moves it only as far as the constraints that require it and the project's release age allow"
}

// lockedEntry is one transitive package of a lock, with the lockSets key
// its findings go back to.
type lockedEntry struct {
	key string
	pkg model.LockedPackage
}

// transitiveLocked lists every package a lock pins that no manifest names
// and whose pin is a version an advisory range can contain - what the lock
// advisory check asks about, and what the consumer index records for the
// watch. Empty unless osvTransitiveAlerts is on under the same switches as
// the dependency check.
func transitiveLocked(cfg map[string]any, locks map[string]lockSet, deps []model.Dependency, defaultVersioning func(string) string) []lockedEntry {
	if on, _ := cfg["osvTransitiveAlerts"].(bool); !on {
		return nil
	}
	if on, _ := cfg["osvVulnerabilityAlerts"].(bool); !on {
		return nil
	}
	if va, ok := cfg["vulnerabilityAlerts"].(map[string]any); ok {
		if enabled, ok := va["enabled"].(bool); ok && !enabled {
			return nil
		}
	}
	direct := map[string]bool{}
	for _, d := range deps {
		name := d.PackageName
		if name == "" {
			name = d.DepName
		}
		direct[d.Manager+"|"+name] = true
	}
	var out []lockedEntry
	schemes := wire.Versionings()
	for _, key := range slices.Sorted(maps.Keys(locks)) {
		ls := locks[key]
		ds := lockDatasources[ls.manager]
		if ds == "" {
			continue
		}
		scheme := defaultVersioning(ds)
		v, err := schemes.Get(scheme)
		if err != nil {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(ls.versions)) {
			version := ls.versions[name]
			// A branch or a path install (dev-main, a workspace link) is
			// no version an advisory range can contain.
			if direct[ls.manager+"|"+name] || !v.IsVersion(version) {
				continue
			}
			out = append(out, lockedEntry{key: key, pkg: model.LockedPackage{Datasource: ds, PackageName: name, Version: version, Versioning: scheme, Lock: ls.path}})
		}
	}
	return out
}

// securityLockKeys are the vulnerabilityAlerts keys a security lock refresh
// takes: when it runs and how it is marked. Not the branch topic, the group
// or the range strategy - the refresh stays the lock's one maintenance
// branch, the one the nightly refresh already uses.
var securityLockKeys = []string{"enabled", "schedule", "minimumReleaseAge", "labels", "automerge", "prCreation", "dependencyDashboardApproval", "commitMessageSuffix"}

func securityLockOverlay(cfg map[string]any) map[string]any {
	out := maps.Clone(cfg)
	va, ok := cfg["vulnerabilityAlerts"].(map[string]any)
	if !ok {
		return out
	}
	for _, k := range securityLockKeys {
		if v, ok := va[k]; ok {
			out[k] = v
		}
	}
	return out
}

// providerHasher is what the terraform-provider datasource offers beyond
// lookup.Datasource: the hashes a lock records for a version.
type providerHasher interface {
	ProviderHashes(ctx context.Context, ref lookup.Ref, version string) ([]string, error)
}

// terraformLockEdits returns the edits that move the .terraform.lock.hcl
// entries of a branch's terraform provider updates, one per provider. A
// provider without a lock in its manifest's reach needs none.
func (r *whatifRun) terraformLockEdits(root string, b model.Branch, updates []model.Update) ([]model.Edit, error) {
	keys := map[string]bool{}
	for _, k := range b.UpdateKeys {
		keys[k] = true
	}
	var edits []model.Edit
	done := map[string]bool{}
	for _, u := range updates {
		if !keys[u.Key()] || u.Blocked() || u.Dep.Manager != "terraform" || u.Dep.Datasource != "terraform-provider" {
			continue
		}
		lockPath := r.lockPaths["terraform|"+filepath.Dir(u.Dep.File)]
		if lockPath == "" {
			continue
		}
		name := u.Dep.PackageName
		if name == "" {
			name = u.Dep.DepName
		}
		if done[lockPath+"|"+name] {
			continue
		}
		done[lockPath+"|"+name] = true
		hasher, ok := r.datasources["terraform-provider"].(providerHasher)
		if !ok {
			return nil, fmt.Errorf("%s: the terraform-provider datasource computes no lock hashes", lockPath)
		}
		hashes, err := hasher.ProviderHashes(r.ctx, lookup.Ref{Datasource: "terraform-provider", PackageName: name, RegistryURLs: u.Dep.RegistryURLs}, u.NewValue)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", lockPath, name, err)
		}
		lock, err := os.ReadFile(filepath.Join(root, lockPath))
		if err != nil {
			return nil, err
		}
		es, err := terraform.LockEdits(lockPath, lock, name, u.NewValue, hashes)
		if err != nil {
			return nil, err
		}
		edits = append(edits, es...)
	}
	return edits, nil
}

// advisorySourceNames are the advisory sources a query about a dependency
// of datasource reaches, by the names the plan and the dashboard use.
func advisorySourceNames(client advisoryChecker, datasource string) []string {
	if n, ok := client.(sourceNamer); ok {
		return n.sourcesFor(datasource)
	}
	return []string{"osv"}
}

// sourceNamer is an advisory checker that knows which sources it asks for
// a datasource; one that does not is OSV alone.
type sourceNamer interface {
	sourcesFor(datasource string) []string
}

// coverWithdrawals completes the coverage once the release sets are known:
// a dependency no advisory source was asked about, but its publisher's
// withdrawal list speaks for, moves from NotCovered to WithdrawalOnly; one
// that was asked keeps its state and names the list beside the sources.
func coverWithdrawals(c *model.AdvisoryCoverage, deps []model.Dependency, releasesOf func(model.Dependency) *model.ReleaseSet) {
	if c == nil {
		return
	}
	for i := range deps {
		d := &deps[i]
		if d.AdvisoryCoverage == nil {
			continue
		}
		rs := releasesOf(*d)
		if rs == nil || rs.WithdrawalList == "" {
			continue
		}
		d.AdvisoryCoverage.Withdrawal = rs.WithdrawalList
		if d.AdvisoryCoverage.State != model.NotCovered {
			continue
		}
		d.AdvisoryCoverage.State = model.CoveredByWithdrawal
		c.NotCovered[d.Datasource]--
		if c.NotCovered[d.Datasource] == 0 {
			delete(c.NotCovered, d.Datasource)
		}
		c.WithdrawalOnly[d.Datasource]++
	}
}

// asks reports whether client asks any source about q: a checker that
// knows (advisorySources, with a private feed) says so, any other is OSV.
func asks(client advisoryChecker, q osv.Query) bool {
	if a, ok := client.(interface{ asks(osv.Query) bool }); ok {
		return a.asks(q)
	}
	return osv.Asks(q)
}
