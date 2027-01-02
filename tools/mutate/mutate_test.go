// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

// Package mutate is the mutation suite (H.7): named, deterministic breakages
// of the code, one per gate, each of which the tests of its layer must catch
// - and one deliberately undetectable change, reported as exactly that, so
// the suite proves it can tell the two apart. The count is not written here:
// it said thirty-seven long after the table had passed seventy.
//
// A gate that has never been seen red is not known to gate
// (handbook, engineering/gates-that-did-not-gate.md). This is where
// every harness layer is seen red on purpose.
//
// The suite copies the tracked tree, applies one mutator, runs the tests
// it names, and expects them to fail. It is slow and runs only when
// PINUP_MUTATE=1 (CI's test:mutation job); the mutator table itself is
// checked on every run: ids contiguous, every layer at least twice, exactly
// one sentinel.
package mutate

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

type mutator struct {
	ID    int
	Layer string
	Name  string
	File  string
	Old   string
	New   string
	// Tests are the packages whose tests must go red.
	Tests []string
	// Sentinel marks the one change no test can see: a comment. The suite
	// must report it as not detected, or it cannot tell red from green.
	Sentinel bool
	// OS, when set, is the only system the gate can be seen red on - the
	// task sandbox exists on Linux alone. Elsewhere the mutator is reported
	// as not measurable, never as detected; CI's test:mutation runs Linux.
	OS string
}

var mutators = []mutator{
	// config: presets, rules, templates, globs, schedules
	{1, "config", "rules: negation ignored", "rules/pattern.go",
		"\tfor _, p := range l.negative {\n\t\tif p.matches(s) {\n\t\t\treturn false",
		"\tfor _, p := range l.negative {\n\t\tif p.matches(s) {\n\t\t\treturn true", []string{"./rules/"}, false, ""},
	{2, "config", "rules: the first rule wins instead of the last", "rules/rules.go",
		"\tfor _, r := range e.Rules {", "\tfor _, r := range slices.Backward(e.Rules) {", []string{"./rules/"}, false, ""},
	{3, "config", "packageRules replace instead of concatenating", "config/merge.go",
		"\t\"packageRules\": true,\n}", "}", []string{"./config/"}, false, ""},
	{4, "config", "globstar matches nothing", "glob/glob.go",
		"func (m *Matcher) Match(name string) bool {", "func (m *Matcher) Match(name string) bool {\n\tif strings.Contains(m.pattern, \"**\") {\n\t\treturn false\n\t}", []string{"./glob/"}, false, ""},
	{5, "config", "triple-stash escapes", "hbs/hbs.go",
		"\t\t\t\tsb.WriteString(html.EscapeString(v))", "\t\t\t\tsb.WriteString(v)", []string{"./hbs/"}, false, ""},
	{6, "config", "schedule window inverted", "sched/natural.go",
		"\treturn m >= n.afterMin && m < n.beforeMin\n}", "\treturn m < n.afterMin || m >= n.beforeMin\n}", []string{"./sched/"}, false, ""},
	// versioning: the captured tables
	{7, "versioning", "docker compatibility ignores the suffix", "versioning/docker/docker.go",
		"return len(tc.nums) == len(tr.nums) && tc.suffix == tr.suffix", "return len(tc.nums) == len(tr.nums)", []string{"./versioning/docker/"}, false, ""},
	{8, "versioning", "a partial satisfies nothing", "versioning/partial/partial.go",
		"func (s *Scheme) Satisfies(version, rng string) bool {", "func (s *Scheme) Satisfies(version, rng string) bool {\n\treturn false", []string{"./versioning/partial/"}, false, ""},
	// extract: managers against the corpus
	{9, "extract", "the pinup annotation prefix is not read", "manager/regexm/regexm.go",
		"\treturn strings.ReplaceAll(pattern, legacyPrefix, widenedGroup)", "\treturn pattern", []string{"./manager/regexm/"}, false, ""},
	{10, "extract", ".terraform-version loses its v", "manager/tfversion/tfversion.go",
		"\t\tCurrentValue:  src[start:end],", "\t\tCurrentValue:  strings.TrimPrefix(src[start:end], \"v\"),", []string{"./manager/tfversion/"}, false, ""},
	// lookup: cache and datasource contract
	{11, "lookup", "the cache is never fresh", "cache/cache.go",
		"\treturn payload, fresh, err\n}", "\treturn payload, false, err\n}", []string{"./cache/"}, false, ""},
	{12, "lookup", "a declined lookup warns", "lookup/lookup.go",
		"\t\tif !errors.As(err, &declined) {", "\t\tif true {", []string{"./lookup/"}, false, ""},
	// planner: selection, policy, naming
	{13, "planner", "majors join the minor bucket", "planner/planner.go",
		"\t\t\t\tc.majors = append(c.majors, cand)", "\t\t\t\tc.others = append(c.others, cand)", []string{"./planner/"}, false, ""},
	{14, "planner", "deprecated releases offered", "planner/planner.go",
		"\t\tif r.Deprecated {", "\t\tif r.Deprecated && false {", []string{"./planner/"}, false, ""},
	{15, "planner", "release age never holds", "planner/policy.go",
		"\tif age > 0 && !u.AgeWaived && u.Type != model.UpdateLockFileMaintenance && u.Type != model.UpdateDigest && u.Type != model.UpdatePinDigest {", "\tif age > 0 && false {", []string{"./planner/"}, false, ""},
	{16, "planner", "titles keep their case", "planner/branch.go",
		"\tlower := true\n", "\tlower := false\n", []string{"./planner/"}, false, ""},
	{17, "planner", "an unchanged value is still an update", "planner/planner.go",
		"\t\tif newValue == cur {\n\t\t\treturn model.Update{}, unchangedPrefix + target\n\t\t}", "", []string{"./cmd/pinup/"}, false, ""},
	// delivery: apply, tasks, runner, shadow
	{18, "delivery", "a new tag lands on the old digest", "extract/edit.go",
		"\tcase hasDigest && valueChanges && !digestKnown:", "\tcase hasDigest && valueChanges && !digestKnown && false:", []string{"./extract/", "./manager/gitlabci/"}, false, ""},
	{19, "delivery", "overlapping edits pass", "apply/apply.go",
		"\t\t\tif edits[i].Overlaps(edits[j]) {", "\t\t\tif false && edits[i].Overlaps(edits[j]) {", []string{"./apply/"}, false, ""},
	{20, "delivery", "every command is allowed", "plugin/plugin.go",
		"\treturn -1, fmt.Errorf(\"command %q is not on the allowedCommands list\", command)", "\treturn 0, nil", []string{"./plugin/"}, false, ""},
	{21, "delivery", "a task's result is committed whatever it touched", "runner/runner.go",
		"\tif err := apply.InScope(t, changed); err != nil {\n\t\treturn nil, err\n\t}", "", []string{"./runner/"}, false, ""},
	{22, "delivery", "a held branch Renovate opened is not a failure", "report/shadow.go",
		"\t\tc.r.HeldOpen++", "\t\tc.r.Held++", []string{"./report/"}, false, ""},
	// analyzer: what the effective label is read off. The layer had no
	// entry until 2026-09-22, which by this suite's own premise means it
	// was not known to gate at all.
	{23, "analyzer", "a chart's placed images are never found", "analyzer/helmchart/images.go",
		"\tif repo := str(m, \"repository\"); repo != \"\" {", "\tif repo := str(m, \"repository\"); false {", []string{"./analyzer/helmchart/"}, false, ""},
	{24, "analyzer", "a removed values key is not breaking", "analyzer/helmchart/helmchart.go",
		"\tif len(removed) > 0 {\n\t\trisk = model.RiskBreakingValues", "\tif false {\n\t\trisk = model.RiskBreakingValues", []string{"./analyzer/helmchart/"}, false, ""},
	{25, "planner", "a re-pushed release passes as an ordinary digest bump", "planner/planner.go",
		"\tif releasedTag(tag) {", "\tif false {", []string{"./planner/"}, false, ""},
	// delivery again: the value filter on a task's environment. Added
	// 2026-09-23 with the filter itself - the runner had handed the
	// platform token to every task under two names the name filter did
	// not know, and a filter nobody has seen red is not known to filter.
	{26, "delivery", "a platform credential crosses under another name", "plugin/plugin.go",
		"\tif err := r.carriesSecret(); err != nil {\n\t\treturn Result{}, err\n\t}\n", "", []string{"./plugin/"}, false, ""},
	// delivery: the task sandbox (2026-09-23). The shim that covers
	// nothing still starts, still execs the task, still exits 0 - only a
	// test that looks for the hidden paths from inside can tell. The
	// default that quietly runs unisolated is the other way to lose it.
	{27, "delivery", "the sandbox hides nothing", "sandbox/linux.go",
		"\t\t} else if _, err := os.Lstat(o.Path); err != nil {\n\t\t\tcontinue // already inside an earlier stand-in\n\t\t}",
		"\t\t} else {\n\t\t\tcontinue\n\t\t}", []string{"./sandbox/"}, false, "linux"},
	{28, "delivery", "tasks run unisolated by default", "cmd/pinup/env.go",
		"\tif getenv(\"PINUP_TASK_ISOLATION\") == \"off\" {", "\tif true {", []string{"./cmd/pinup/"}, false, ""},
	{29, "delivery", "a secret inside a kept checkout comes back into view", "sandbox/sandbox.go",
		"\t\tif d := strings.Count(a.Path, \"/\") - strings.Count(b.Path, \"/\"); d != 0 {\n\t\t\treturn d",
		"\t\tif d := strings.Count(a.Path, \"/\") - strings.Count(b.Path, \"/\"); d != 0 {\n\t\t\treturn -d", []string{"./sandbox/"}, false, ""},
	{30, "delivery", "the task keeps the shim's capabilities", "sandbox/linux.go",
		"\tif err := dropPrivileges(); err != nil {", "\tif err := error(nil); err != nil {", []string{"./sandbox/"}, false, "linux"},
	// the caches per repository (2026-09-23): one cache for every
	// repository again, and a wiring that forgets which variables are
	// caches. Either way the next repository's lock refresh reads what
	// the last one's task wrote.
	{31, "delivery", "a cache is shared between repositories again", "sandbox/sandbox.go",
		"\treturn filepath.Join(cache, \".pinup-repos\", hex.EncodeToString(sum[:8]))", "\treturn filepath.Join(cache, hex.EncodeToString(sum[:0]))", []string{"./sandbox/"}, false, ""},
	{32, "delivery", "the task runner forgets which variables are caches", "cmd/pinup/env.go",
		"\tsb := &sandbox.Sandbox{Self: self, Hide: taskHide(getenv, state), Caches: taskCaches}", "\tsb := &sandbox.Sandbox{Self: self, Hide: taskHide(getenv, state)}", []string{"./cmd/pinup/"}, false, ""},
	// planning and pruning (2026-09-23): a manifest bump pushed without the
	// pnpm lock that governs it, and a request the configuration retired
	// left open - both measured in the estate the same day.
	{33, "delivery", "a branch is pushed without the lock that governs it", "cmd/pinup/whatif.go",
		"\t\t\tif f := foreign[u.Dep.Manager+\"|\"+filepath.Dir(u.Dep.File)]; f != \"\" {",
		"\t\t\tif f := foreign[u.Dep.Manager+\"|\"+filepath.Dir(u.Dep.File)]; f != \"\" && false {", []string{"./cmd/pinup/"}, false, ""},
	{34, "delivery", "a request the configuration retired stays open", "runner/runner.go",
		"\t\tif b.SuppressedBy.Settled() {", "\t\tif false && b.SuppressedBy.Settled() {", []string{"./runner/"}, false, ""},
	// pnpm (2026-09-23): a pnpm-lock.yaml read as a yarn lock finds
	// nothing, and every member's versions go missing again.
	{35, "delivery", "a pnpm lock is read as a yarn lock", "manager/npmman/npmman.go",
		"\t\tif bytes.HasPrefix(trimmed, []byte(\"lockfileVersion:\")) {", "\t\tif false && bytes.HasPrefix(trimmed, []byte(\"lockfileVersion:\")) {", []string{"./manager/npmman/"}, false, ""},
	// the .npmrc release age (2026-09-24): ignored, pinup proposes what
	// npm refuses and the lock refresh loops for 45 minutes; exclusions
	// ignored, the estate's own packages wait a week for nothing.
	{36, "delivery", "a project's .npmrc release age is ignored", "cmd/pinup/whatif.go",
		"\tif floor != nil {\n\t\tfloor.raise(&policy)\n\t}", "\tif floor != nil && false {\n\t\tfloor.raise(&policy)\n\t}", []string{"./cmd/pinup/"}, false, ""},
	{37, "delivery", "an .npmrc exemption is not honoured", "cmd/pinup/releaseage.go",
		"\t\tif r.age.Age > best.age.Age && !r.age.Exempts(pkg, version, npmScheme.Satisfies) {", "\t\tif r.age.Age > best.age.Age {", []string{"./cmd/pinup/"}, false, ""},
	// pnpm's and yarn's release ages (2026-09-24): unread, pinup proposes a
	// version pnpm and yarn refuse and the lock refresh fails; the first
	// age found instead of the longest; an exemption narrowed to a range
	// exempting every version.
	{38, "delivery", "pnpm's and yarn's release ages are not read", "cmd/pinup/releaseage.go",
		"\t\tname, raw, ok := nearest(root, manifest, f.file)\n\t\tif !ok {", "\t\tname, raw, ok := nearest(root, manifest, f.file)\n\t\tif !ok || true {", []string{"./cmd/pinup/"}, false, ""},
	{39, "delivery", "the first of several release ages wins, not the longest", "cmd/pinup/releaseage.go",
		"\t\tif r.age.Age > best.age.Age && !r.age.Exempts(", "\t\tif best.age.Age == 0 && !r.age.Exempts(", []string{"./cmd/pinup/"}, false, ""},
	{40, "delivery", "an exemption narrowed to a range exempts every version", "manager/npmman/releaseage.go",
		"\t\tif e.Range == \"\" || (version != \"\" && satisfies(version, e.Range)) {", "\t\tif true {", []string{"./manager/npmman/", "./cmd/pinup/"}, false, ""},
	// the one change no test can see
	// the task bound (2026-09-25): without it eight repositories' lock
	// refreshes stack up on one worker; charged to the timeout, a task
	// queued behind others is killed as hung before it starts.
	{41, "delivery", "tasks run without taking a slot", "plugin/plugin.go",
		"\t\tcase r.Slots <- struct{}{}:\n\t\t\tdefer func() { <-r.Slots }()", "\t\tdefault:", []string{"./plugin/"}, false, ""},
	{42, "delivery", "waiting for a slot counts against the task's timeout", "plugin/plugin.go",
		"\tif r.Slots != nil {\n\t\tselect {", "\twait := r.Timeout\n\tif wait == 0 {\n\t\twait = 15 * time.Minute\n\t}\n\tctx, cancelWait := context.WithTimeout(ctx, wait)\n\tdefer cancelWait()\n\tif r.Slots != nil {\n\t\tselect {", []string{"./plugin/"}, false, ""},
	// allowedVersions under a scheme without a range form (2026-09-25):
	// without the npm fallback the PHP interpreters' line rule refused itself
	// and blocked every update; coerced wrongly, "v8.4.14" is never read.
	{43, "plan", "allowedVersions refuses an npm range under semver", "planner/planner.go",
		"\tif v.Name() != \"npm\" {\n\t\tif npm, err := reg.Get(\"npm\"); err == nil && npm.IsValid(constraint) {", "\tif false {\n\t\tif npm, err := reg.Get(\"npm\"); err == nil && npm.IsValid(constraint) {", []string{"./planner/"}, false, ""},
	{44, "plan", "coerce keeps the prefix before the first number", "planner/planner.go",
		"\ti := strings.IndexFunc(s, func(r rune) bool { return r >= '0' && r <= '9' })", "\ti := 0", []string{"./planner/"}, false, ""},
	// The coverage scan (2026-09-25) is only read if it stays quiet where a
	// pin is kept on purpose, and a lock that pins the ranges is no gap.
	{45, "coverage", "the ignore marker on the line above is not honoured", "advise/coverage.go",
		"strings.Contains(line, ignoreLine) || strings.Contains(above, ignoreLine) ||", "strings.Contains(line, ignoreLine) ||", []string{"./advise/"}, false, ""},
	{46, "coverage", "a manifest a lock pins is reported without a lock", "advise/coverage.go",
		"\t\t\tif locked[file] || warned[file] {", "\t\t\tif warned[file] {", []string{"./advise/"}, false, ""},
	// Coverage in the scheduled run (2026-09-25): the scan's answer reaches
	// the dashboard, and the switch is what turns it on.
	{47, "coverage", "the dashboard drops the unmanaged-pins section", "report/dashboard.go",
		"s.problems, s.exploited, s.unmanaged, s.pending,", "s.problems, s.exploited, s.pending,", []string{"./report/"}, false, ""},
	{48, "coverage", "whatif ignores --coverage", "cmd/pinup/whatif.go",
		"\tif o.Coverage {\n\t\tr.plan.Unmanaged =", "\tif false {\n\t\tr.plan.Unmanaged =", []string{"./cmd/pinup/"}, false, ""},
	// advise --init (2026-09-25): the proposal passes its own advice, and
	// an annotation already written is read under it.
	{49, "coverage", "--init prints a proposal advise warns about", "cmd/pinup/adviseinit.go",
		"\tif len(bad) > 0 {\n\t\treturn fmt.Errorf(\"the proposal fails", "\tif false {\n\t\treturn fmt.Errorf(\"the proposal fails", []string{"./cmd/pinup/"}, false, ""},
	{50, "coverage", "--init leaves annotated files to no manager", "cmd/pinup/adviseinit.go",
		"\tfor _, f := range p.Annotated {\n\t\tfiles[f] = true\n\t}", "\tfor range p.Annotated {\n\t}", []string{"./cmd/pinup/"}, false, ""},
	// A dependency allowedVersions holds back (2026-09-26) is named, not
	// read as up to date, and the rule that holds it travels with it.
	{51, "plan", "a dependency allowedVersions holds back reads as up to date", "planner/planner.go",
		"		if p.excluded > 0 {\n			return nil, p.heldBack(), nil", "		if false {\n			return nil, p.heldBack(), nil", []string{"./planner/"}, false, ""},
	{52, "plan", "allowedVersions loses the rule that set it", "cmd/pinup/whatif.go",
		"		d.AllowedVersionsBy = lastWriter(res, \"allowedVersions\")\n", "", []string{"./cmd/pinup/"}, false, ""},
	// ... and beside an update the rule admits, what it still keeps out.
	{53, "plan", "an update beside an allowedVersions exclusion hides what is kept out", "planner/planner.go",
		"\tif p.excluded > 0 && len(ups) > 0 && p.beyond(ups) {", "\tif false {", []string{"./planner/"}, false, ""},
	{54, "plan", "the dashboard drops what allowedVersions keeps out beside an update", "report/dashboard.go",
		"\t\tif d.HeldBack != \"\" {", "\t\tif false {", []string{"./report/"}, false, ""},
	// A rule moves where a dependency is looked up (2026-09-26): composer's
	// php follows the Wolfi package the images pin, not the upstream release.
	{55, "config", "overrideDatasource in a rule is ignored", "cmd/pinup/whatif.go",
		"\t\td.Datasource = ds\n", "", []string{"./cmd/pinup/"}, false, ""},
	{56, "config", "extractVersion in a rule is ignored", "cmd/pinup/whatif.go",
		"\t\td.ExtractVersion = ev\n", "", []string{"./cmd/pinup/"}, false, ""},
	// GitHub Actions pinned by commit (2026-09-26): the SHA and the version
	// in its comment move together, and the SHA is the commit's, not the
	// annotated tag object's.
	{57, "extract", "a SHA pin moves without its version comment", "manager/githubactions/githubactions.go",
		"New: up.NewDigest + between + up.NewValue", "New: up.NewDigest + between + d.CurrentValue", []string{"./manager/githubactions/"}, false, ""},
	{58, "lookup", "an annotated tag answers the tag object, not its commit", "datasource/githubds/digest.go",
		"\t\t\tobj = next.Object\n", "\t\t\treturn obj.SHA, nil\n", []string{"./datasource/githubds/"}, false, ""},
	// A narrowed run leaves the dashboard alone (2026-09-26): the fast lane
	// had replaced the repository's list with skip lines.
	{59, "delivery", "a fast-lane run overwrites the dashboard", "cmd/pinup/runcmd.go",
		"\tif o.pkg != \"\" || o.released != \"\" {\n\t\treturn nil\n\t}\n\tstates := map", "\tstates := map", []string{"./cmd/pinup/"}, false, ""},
	// A narrowed run holds group branches (2026-09-26): the fast lane for
	// php-runtime had rebuilt the sites' apk group with the runtime alone.
	{60, "delivery", "a fast-lane run rewrites a group branch from part of the group", "cmd/pinup/runcmd.go",
		"\t\tif b.GroupName == \"\" || b.SuppressedBy != \"\" || !open[b.Name] || whole[b.Name] {", "\t\tif true {", []string{"./cmd/pinup/"}, false, ""},
	// apk underscore suffixes (2026-09-27): Wolfi's python-3.13
	// 3.13.15_git20260912-r0 was rejected, so its CVE fix was never offered.
	{61, "lookup", "an apk version with an underscore suffix is rejected", "versioning/apk/apk.go",
		"\tif !hasSufs {\n\t\treturn v, true\n\t}", "\tif true {\n\t\treturn v, !hasSufs\n\t}", []string{"./versioning/apk/"}, false, ""},
	{62, "lookup", "apk suffixes compare by number, not by kind", "versioning/apk/apk.go",
		"cmp.Or(cmp.Compare(sa.rank, sb.rank), cmp.Compare(sa.n, sb.n))", "cmp.Compare(sa.n, sb.n)", []string{"./versioning/apk/"}, false, ""},
	// A bot token has no /user (2026-09-27): the dashboard is the issue a
	// bot wrote, never a human's, and two bots' issues are not guessed at.
	{63, "delivery", "a bot token adopts a human's dashboard issue", "platform/github/github.go",
		"\t\t\tif botOnly && is.User.Type != \"Bot\" {", "\t\t\tif false {", []string{"./platform/github/"}, false, ""},
	{64, "delivery", "a bot token guesses between two bot-authored dashboards", "platform/github/github.go",
		"\tcase 1:\n\t\treturn hit[0], true, nil", "\tcase 1, 2:\n\t\treturn hit[0], true, nil", []string{"./platform/github/"}, false, ""},
	// A fast-lane run writes a group branch that has no open request
	// (2026-09-27): holding every group branch delivered nothing for a
	// grouped package until the next wave.
	{65, "delivery", "a fast-lane run holds a group branch nothing is waiting on", "cmd/pinup/runcmd.go",
		"\t\tif b.GroupName == \"\" || b.SuppressedBy != \"\" || !open[b.Name] || whole[b.Name] {", "\t\tif b.GroupName == \"\" || b.SuppressedBy != \"\" || whole[b.Name] {", []string{"./cmd/pinup/"}, false, ""},
	// Withdrawn apk versions (2026-09-28): a repository's withdrawal list
	// takes a version out of the releases and moves a dependency off it
	// like an advisory, and every surface names it.
	{66, "lookup", "a withdrawn apk version stays a release", "datasource/apkds/apkds.go",
		"\t\tif !gone[v] {", "\t\tif true {", []string{"./datasource/apkds/"}, false, ""},
	{67, "lookup", "a withdrawn current version gets no fix bound", "cmd/pinup/withdrawn.go",
		"\t\t\td.VulnerabilityBound = bound\n", "\t\t\t_ = bound\n", []string{"./cmd/pinup/"}, false, ""},
	{68, "delivery", "the dashboard does not name a withdrawn version", "report/dashboard.go",
		"\tif note := d.WithdrawnNote(); note != \"\" {", "\tif note := d.WithdrawnNote(); false && note != \"\" {", []string{"./report/"}, false, ""},
	// Withdrawn image versions (2026-09-29): a withdrawn tag leaves the
	// docker releases, and the runner's list URL reaches the datasource.
	{69, "lookup", "a withdrawn image tag stays a release", "datasource/dockerds/dockerds.go",
		"return gone[r.Version] })", "return false && gone[r.Version] })", []string{"./datasource/dockerds/"}, false, ""},
	{70, "lookup", "PINUP_WITHDRAWN_IMAGES is read and dropped", "cmd/pinup/env.go",
		"\t\to.WithdrawnImages = u\n", "\t\t_ = u\n", []string{"./cmd/pinup/"}, false, ""},
	// Automerge that survives the base moving (2026-09-30): a busy branch is
	// not rebuilt for a moved base, and a push arms automerge again.
	{71, "delivery", "a busy branch is rebased for a moved base", "runner/runner.go",
		"\t\tkeep := hasMR && !mr.Conflict && (mr.PipelineBusy || o.RebaseWhen == \"conflicted\")\n", "\t\tkeep := false && hasMR && !mr.Conflict && (mr.PipelineBusy || o.RebaseWhen == \"conflicted\")\n", []string{"./runner/"}, false, ""},
	{72, "delivery", "a push leaves automerge disarmed", "runner/runner.go",
		"\t\t\tif pushed && req.Automerge && !mr.Automerge", "\t\t\tif false && pushed && req.Automerge && !mr.Automerge", []string{"./runner/"}, false, ""},
	// Own-host cache TTL (2026-09-30): lookups at the estate's own
	// registries age out after --cache-ttl-own, not after --cache-ttl.
	{73, "lookup", "own hosts keep the long cache TTL", "lookup/lookup.go",
		"\tif f.OwnTTL > 0 && (slices.ContainsFunc(f.OwnHosts, ref.servedBy) || f.builtURLOnOwnHost(ref)) {", "\tif false && f.OwnTTL > 0 && (slices.ContainsFunc(f.OwnHosts, ref.servedBy) || f.builtURLOnOwnHost(ref)) {", []string{"./lookup/"}, false, ""},
	{74, "lookup", "a registry URL does not make a host own", "lookup/lookup.go",
		"\t\tif parsed, err := url.Parse(u); err == nil && strings.EqualFold(parsed.Hostname(), host) {", "\t\tif parsed, err := url.Parse(u); false && err == nil && strings.EqualFold(parsed.Hostname(), host) {", []string{"./lookup/"}, false, ""},
	// A narrowed run widens to an open group (2026-10-03): the fast lane
	// for only-ole-site 3.7.5 held the group request of ole-hartwig-blog,
	// and nothing ran after it merged.
	{75, "delivery", "a fast-lane run holds an open group it could plan whole", "cmd/pinup/runcmd.go",
		"\t\tplan, whole = widenOpenGroups(ctx, opts, plan, open, errw)", "\t\t_ = opts", []string{"./cmd/pinup/"}, false, ""},
	{76, "delivery", "a widened run writes a group branch past a failed member lookup", "cmd/pinup/widen.go",
		"\tif len(w.widened.Failed) > 0 {", "\tif false {", []string{"./cmd/pinup/"}, false, ""},
	{77, "delivery", "a widened run opens a member's branch outside the open group", "cmd/pinup/whatif.go",
		"\t\t\tif _, member := o.Widen[n.Branch]; !member && !decided.Blocked() {", "\t\t\tif false {", []string{"./cmd/pinup/"}, false, ""},
	{78, "sentinel", "a comment changes", "model/model.go",
		"// NoCustomManager is the CustomManager value for a built-in manager.", "// NoCustomManager is the CustomManager value for a built-in manager (unchanged).", []string{"./model/"}, true, ""},
	// CISA KEV as a priority (I-237, 2026-10-04): an exploited CVE's fix is
	// marked, released from its soak, and planned first.
	{79, "kev", "an advisory CISA lists as exploited is not marked", "cmd/pinup/kev.go",
		"\t\t\t\ta.Exploited = &model.Exploited{", "\t\t\t\t_ = &model.Exploited{", []string{"./cmd/pinup/"}, false, ""},
	{80, "kev", "an exploited CVE's fix waits for the soak", "cmd/pinup/whatif.go",
		"\t\tpolicy.MinimumReleaseAge = \"\"\n", "\t\t_ = policy.MinimumReleaseAge\n", []string{"./cmd/pinup/"}, false, ""},
	{81, "kev", "an exploited CVE's fix sorts by name like any branch", "model/plan.go",
		"\t\tif fa, fb := fixes(a), fixes(b); fa != fb {", "\t\tif fa, fb := fixes(a), fixes(b); false && fa != fb {", []string{"./model/"}, false, ""},
	// Majors never automerge, security and KEV fixes included (I-055,
	// I-237, 2026-10-04): vulnerabilityAlerts.automerge alone cannot arm one.
	{82, "kev", "a major security fix is merged automatically", "cmd/pinup/whatif.go",
		"\tcfg[\"automerge\"] = false\n\tu.Evidence = append(u.Evidence, model.Evidence{Kind: \"automerge\", From: \"vulnerabilityAlerts.automerge\", To: \"off\",", "\tu.Evidence = append(u.Evidence, model.Evidence{Kind: \"automerge\", From: \"vulnerabilityAlerts.automerge\", To: \"off\",", []string{"./cmd/pinup/"}, false, ""},
	// A branch GitLab does not see yet is asked for again (2026-10-04): the
	// fast lane's bump in pinup-toolchain stalled on the first refusal.
	{83, "delivery", "a merge request whose branch GitLab does not see yet is given up at once", "platform/gitlab/gitlab.go",
		"\t\tif !branchNotVisibleYet(resp) || attempt == len(branchWaits) {", "\t\tif true || !branchNotVisibleYet(resp) || attempt == len(branchWaits) {", []string{"./platform/gitlab/"}, false, ""},
	// Packagist's advisories beside OSV's (2026-10-05): TYPO3-CORE-SA
	// reach Packagist in a day or two and OSV weeks later, if at all.
	{84, "advisories", "a Packagist advisory OSV does not know marks nothing", "cmd/pinup/packagistadvisories.go",
		"\tmergePackagist(findings, queries, byPkg, vs, s.releases)\n", "\t_ = byPkg\n", []string{"./cmd/pinup/"}, false, ""},
	{85, "advisories", "an advisory OSV already carries is listed twice", "cmd/pinup/packagistadvisories.go",
		"\t\t\tif dup {\n", "\t\t\tif false && dup {\n", []string{"./cmd/pinup/"}, false, ""},
	{86, "advisories", "an affected range's alternatives after the first are ignored", "packagistadv/packagistadv.go",
		"\tfor _, part := range strings.Split(strings.ReplaceAll(affected, \"||\", \"|\"), \"|\") {\n", "\tfor _, part := range []string{affected} {\n", []string{"./packagistadv/"}, false, ""},
	{87, "advisories", "the watch reads Packagist and reports nothing from it", "cmd/pinup/advisories.go",
		"\t\t\tmergePackagist(findings, queries, byPkg, vs, nil)\n", "\t\t\t_ = byPkg\n", []string{"./cmd/pinup/"}, false, ""},
	// Advisory coverage beyond the built-in ecosystems (2026-10-05): a
	// custom datasource asks the OSV ecosystem its configuration names, only
	// in that ecosystem's versioning, the watch asks the same through the
	// index, and what nobody asks is stated. Renumbered to 88-91
	// after the Packagist-advisory change (pinup!102) took 84-87.
	{88, "advisories", "a php platform entry is asked as a Wolfi package", "osv/osv.go",
		"\tif want, ok := ecosystemVersioning[q.Ecosystem]; ok && q.Versioning != want {", "\tif want, ok := ecosystemVersioning[q.Ecosystem]; false && ok && q.Versioning != want {", []string{"./osv/"}, false, ""},
	{89, "advisories", "customDatasources.<name>.osvEcosystem is ignored", "cmd/pinup/whatif.go",
		"\t\t\tout[\"custom.\"+name] = eco", "\t\t\t_ = eco", []string{"./cmd/pinup/"}, false, ""},
	{90, "advisories", "the consumer index drops the ecosystem the watch needs", "report/consumers.go",
		", OSVEcosystem: d.OSVEcosystem}", "}", []string{"./cmd/pinup/"}, false, ""},
	{91, "advisories", "the dashboard hides what advisories never looked up", "report/dashboard.go",
		"\t\tif line := NotCoveredLine(c.NotCovered); line != \"\" {", "\t\tif line := NotCoveredLine(c.NotCovered); false && line != \"\" {", []string{"./cmd/pinup/"}, false, ""},
	// pinup-only keys in a file Renovate reads (2026-10-06): Renovate refuses
	// the whole file for one, so the warning must fire there and only there.
	{92, "compat", "a pinup-only key in renovate.json goes unnamed", "advise/compat.go",
		"\tif !renovateFiles[name] {", "\tif true {", []string{"./advise/"}, false, ""},
	{93, "compat", "a pinup-only key in a rule of renovate.json goes unnamed", "advise/compat.go",
		"\t\t\tif PinupOnly.Rule[k] {", "\t\t\tif false {", []string{"./advise/"}, false, ""},
	// Three coverage states per dependency (2026-10-06): a withdrawal list
	// is not "no coverage", and a range nothing can be asked about is not
	// silently left out of the count.
	{94, "advisories", "a dependency only a withdrawal list speaks for stays counted as not covered", "cmd/pinup/whatif.go",
		"\t\td.AdvisoryCoverage.State = model.CoveredByWithdrawal\n", "\t\tcontinue\n", []string{"./cmd/pinup/"}, false, ""},
	{95, "advisories", "a range no version can be asked about vanishes from the coverage", "cmd/pinup/whatif.go",
		"\t\t\t\tnotAsked(&deps[i], model.ReasonNoVersion)\n", "\n", []string{"./cmd/pinup/"}, false, ""},
	{96, "advisories", "the watch counts what a withdrawal list covers as not covered", "cmd/pinup/advisories.go",
		"\t\t\t\tgap = &rep.WithdrawalOnly\n", "\n", []string{"./cmd/pinup/"}, false, ""},
	// The installation's own advisory feed (2026-10-06): OSV's path for a
	// first-party artefact, without listing an advisory twice.
	{97, "advisories", "a private advisory never reaches the dependency", "cmd/pinup/packagistadvisories.go",
		"\ts.checkPrivate(ctx, vs, queries, findings)\n", "\n", []string{"./cmd/pinup/"}, false, ""},
	{98, "advisories", "a private advisory OSV already carries is listed twice", "cmd/pinup/packagistadvisories.go",
		"\t\t\tif carried {\n", "\t\t\tif false && carried {\n", []string{"./cmd/pinup/"}, false, ""},
	// An explicit OSV mapping per rule (2026-10-06).
	{99, "advisories", "a rule's osvPackage never reaches the dependency", "cmd/pinup/whatif.go",
		"\t\t\td.OSVPackage = &model.OSVPackage{Ecosystem: eco, Name: name}\n", "\n", []string{"./cmd/pinup/"}, false, ""},
	{100, "advisories", "an explicit mapping loses to the datasource's ecosystem", "osv/osv.go",
		"\tif q.Explicit && q.Ecosystem != \"\" {\n", "\tif false {\n", []string{"./osv/"}, false, ""},
	// The Go toolchain as OSV's stdlib (2026-10-06).
	{101, "advisories", "the Go toolchain is asked under its own name, not stdlib", "osv/osv.go",
		"\t\treturn \"stdlib\"\n", "\t\treturn q.PackageName\n", []string{"./osv/"}, false, ""},
	{102, "advisories", "a go.mod language version is asked as a toolchain release", "osv/osv.go",
		"\t\tif q.Datasource == \"golang-version\" && !q.Explicit && !StdlibVersion(q.Version) {\n", "\t\tif false {\n", []string{"./osv/"}, false, ""},
	// The withdrawal scope (2026-10-06): an empty image list speaks for
	// the declared registries, so their images count as withdrawal-covered.
	{103, "coverage", "a declared withdrawal scope covers no image", "datasource/dockerds/dockerds.go",
		"\t\tif key == s || strings.HasPrefix(key, s+\"/\") {", "\t\tif false && (key == s || strings.HasPrefix(key, s+\"/\")) {", []string{"./datasource/dockerds/"}, false, ""},
	{104, "coverage", "PINUP_WITHDRAWN_IMAGES_SCOPE is not read", "cmd/pinup/env.go",
		"\t\t\t\to.WithdrawnImagesScope = append(o.WithdrawnImagesScope, s)\n", "\t\t\t\t_ = s\n", []string{"./cmd/pinup/"}, false, ""},
	// Lock-only packages (2026-10-07, ai-ready-platform/platform/commerce,
	// source-map-js 1.2.1): a security lock refresh is not held by a
	// sibling's window, and the transitive packages reach the watch.
	{105, "lockwatch", "a sibling's window holds the security lock refresh", "planner/branch.go",
		"if blk, level := branchLevelBlock(n.Update); level && blk.Reason == model.BlockSchedule && carriesSecurityFix(m.members) {", "if blk, level := branchLevelBlock(n.Update); false && level && blk.Reason == model.BlockSchedule && carriesSecurityFix(m.members) {", []string{"./cmd/pinup/"}, false, ""},
	{106, "lockwatch", "the run does not hand lock-only packages to the index", "cmd/pinup/whatif.go",
		"\t\t\tplan.LockedPackages = append(plan.LockedPackages, l.pkg)", "\t\t\t_ = l", []string{"./cmd/pinup/"}, false, ""},
	{107, "lockwatch", "the index drops lock-only packages", "report/consumers.go",
		"\tfor _, l := range plan.LockedPackages {", "\tfor _, l := range plan.LockedPackages[:0] {", []string{"./cmd/pinup/"}, false, ""},
	// The arm watch (2026-10-22, moselwal-websites!1119): it arms only what
	// the run marked, and leaves a request a person took over or answered.
	{108, "armwatch", "the arm watch arms a request whose head a person pushed", "runner/armwatch.go",
		"\t\tif !strings.EqualFold(a, o.AuthorEmail) {", "\t\tif false && !strings.EqualFold(a, o.AuthorEmail) {", []string{"./runner/"}, false, ""},
	{109, "armwatch", "a release note's look-alike marker arms a request", "runner/armwatch.go",
		"\tdescription = strings.ReplaceAll(description, markerPrefix, \"<!-- pinup-quoted:automerge\")\n", "", []string{"./runner/"}, false, ""},
	// The fast lane's cost (2026-10-23: 353 runs, 1,100 runner-minutes in
	// one night): floating-major consumers are not cloned, the released
	// package is looked up once per run, routine lock maintenance stays
	// with the scheduled run.
	{110, "fastlane", "a floating-major consumer is run anyway", "cmd/pinup/runcmd.go",
		"if m, ok := idx.FloatingMajor(c, path, version); ok {", "if m, ok := idx.FloatingMajor(c, path, version); false && ok {", []string{"./cmd/pinup/"}, false, ""},
	{111, "fastlane", "the fast lane asks the registry once per consumer", "lookup/lookup.go",
		"(!bypass || !cached.FetchedAt.Before(f.Now))", "!bypass", []string{"./lookup/"}, false, ""},
	{112, "fastlane", "a narrowed run plans routine lock maintenance", "cmd/pinup/whatif.go",
		"ok && !narrowed {", "ok {", []string{"./cmd/pinup/"}, false, ""},
	// A custom datasource's own URL makes a lookup own (2026-11-05): the koh
	// snapshot index on the estate's bucket was cached for five hours.
	{113, "lookup", "a URL the datasource builds does not make a host own", "lookup/lookup.go",
		"\treturn slices.ContainsFunc(f.OwnHosts, func(h string) bool { return h != \"\" && strings.EqualFold(parsed.Hostname(), h) })", "\treturn false", []string{"./lookup/"}, false, ""},
	// The dashboard within the platform's limit (2026-11-12): rpm-packages'
	// grew to 1.11 MiB, GitLab refused it for two weeks, and the refusal was
	// a warning line in a green job.
	{114, "delivery", "the dashboard ignores its size budget", "report/dashboard.go",
		"\tif budget.Bytes <= 0 || len(full) <= budget.Bytes {", "\tif true {", []string{"./report/", "./cmd/pinup/"}, false, ""},
	{115, "delivery", "a refused dashboard leaves the exit status alone", "cmd/pinup/runcmd.go",
		"\to.dashboardFailed.Add(1)\n", "", []string{"./cmd/pinup/"}, false, ""},
	// A repository file that does not extend the runner is layered over it
	// (2026-11-12): consent's two-line .pinup.yaml and every site package's
	// typo3-extension opt-in had run without the runner's 91 rules.
	{116, "config", "a repository file that does not extend the runner replaces it", "cmd/pinup/whatif.go",
		"if repoCfg != \"\" && !reachesRunner(r.Visited, runnerProject) {", "if false && !reachesRunner(r.Visited, runnerProject) {", []string{"./cmd/pinup/"}, false, ""},
	{117, "config", "a lane file answers its own alias in whatif", "cmd/pinup/runcmd.go",
		"; fileExists(def) {\n\t\t\t\trunnerDefault = def", "; false && fileExists(def) {\n\t\t\t\trunnerDefault = def", []string{"./cmd/pinup/"}, false, ""},
	// A security fix in a group (2026-11-12, devops/images/golang: Go
	// 1.27.4 on the snapshots branch with the Tumbleweed pin): a sibling's
	// window neither holds the branch nor its merge.
	{118, "security", "a sibling's window holds a grouped security fix", "planner/branch.go",
		"		if n.Update.SecurityFix && !n.Update.Blocked() {", "		if n.Update.SecurityFix && n.Update.Type == model.UpdateLockFileMaintenance && !n.Update.Blocked() {", []string{"./planner/"}, false, ""},
	{119, "security", "a sibling's merge window holds a grouped security fix", "planner/branch.go",
		"if !m.branch.Automerge || carriesSecurityFix(m.members) {", "if !m.branch.Automerge {", []string{"./planner/"}, false, ""},
	// A bump that moves a transitive package off an advisory (2026-11-12,
	// collab-rte: vitest 4.1.12 and @vitest/mocker): it is a security fix,
	// keeps its group, titles its branch, and is read back after the
	// refresh.
	{122, "transitive", "a bump that moves an advised package is no security fix", "cmd/pinup/transitivefix.go",
		"\t\tif len(u.TransitiveFixes) > 0 {\n\t\t\tu.SecurityFix = true", "\t\tif false {\n\t\t\tu.SecurityFix = true", []string{"./cmd/pinup/"}, false, ""},
	{123, "transitive", "a range that still admits the vulnerable version counts as a fix", "cmd/pinup/transitivefix.go",
		"\tif v.Satisfies(installed, rng) {\n\t\treturn false", "\tif false {\n\t\treturn false", []string{"./cmd/pinup/"}, false, ""},
	{124, "transitive", "a transitive fix leaves its group for the vulnerability branch", "cmd/pinup/whatif.go",
		"} else if u.SecurityFix && len(u.TransitiveFixes) > 0 {", "} else if false {", []string{"./cmd/pinup/"}, false, ""},
	{125, "transitive", "the refresh of a transitive fix is not read back", "cmd/pinup/whatif.go",
		"\t\t\t\tt.Lifts = liftsOf(r.moved)", "\t\t\t\t_ = r.moved", []string{"./cmd/pinup/"}, false, ""},
	{126, "transitive", "the first member titles a branch whatever fix it carries", "planner/branch.go",
		"if lead, ok := securityLead(m.members); ok {", "if lead, ok := securityLead(m.members); false && ok {", []string{"./planner/"}, false, ""},
	{127, "transitive", "a transitive bump keeps [security] when nothing moved", "runner/lift.go",
		"(len(b.Edits) > 0 && !b.SecurityByLifts)", "len(b.Edits) > 0", []string{"./runner/"}, false, ""},
	{128, "transitive", "npm requirements leave out dependencies", "datasource/npmds/npmds.go",
		"v.PeerDependencies, v.OptionalDependencies, v.Dependencies}", "v.PeerDependencies, v.OptionalDependencies}", []string{"./datasource/npmds/"}, false, ""},
	{129, "transitive", "requirements are asked again every time", "lookup/lookup.go",
		"if json.Unmarshal(payload, &out) == nil {", "if false && json.Unmarshal(payload, &out) == nil {", []string{"./lookup/"}, false, ""},
	// A withheld automerge held for one run, on a fingerprint every lock
	// file refresh shared (development/moselwal/collab-rte!248,
	// 2026-11-12), and the dashboard called an armed request plain open.
	{130, "delivery", "a lock file refresh is fingerprinted by its dependency name alone", "runner/runner.go",
		"\tif !slices.ContainsFunc(rows, func(r string) bool { return !strings.HasPrefix(r, \"dependency \") }) {", "\tif false {", []string{"./runner/"}, false, ""},
	{131, "delivery", "a withhold lasts one run", "runner/runner.go",
		"prior, ok = stillWithheld(mr.Description, b, plan.Updates)", "prior, ok = 0, false", []string{"./runner/"}, false, ""},
	{132, "delivery", "the dashboard does not mark an armed request", "report/dashboard.go",
		"\tif m.Automerge {\n\t\treturn \" — merges automatically when green\"", "\tif false {\n\t\treturn \" — merges automatically when green\"", []string{"./report/"}, false, ""},
	// A pushed branch GitLab showed only after more than a minute under
	// load failed its create (2026-11-16); a concurrent run's 409 failed
	// the job although the request was open.
	{133, "delivery", "the create does not wait for the pushed branch", "runner/runner.go",
		"\t\t\tif err == nil && (!ok || (head != \"\" && head != sha)) {", "\t\t\tif err == nil && false {", []string{"./runner/"}, false, ""},
	{134, "delivery", "a request a concurrent run opened fails the branch", "runner/runner.go",
		"\t\tif errors.Is(err, publish.ErrAlreadyOpen) {", "\t\tif false {", []string{"./runner/"}, false, ""},
	// vulnerabilityAlerts.automergeMajor (2026-12-10, caddy-inflight-limit!7
	// green for 27 days): the opt-in that lets a major security fix keep
	// the configured automerge.
	{135, "kev", "vulnerabilityAlerts.automergeMajor is not read", "cmd/pinup/whatif.go",
		"\t\tif on, _ := va[\"automergeMajor\"].(bool); on {", "\t\tif on, _ := va[\"automergeMajor\"].(bool); false && on {", []string{"./cmd/pinup/"}, false, ""},
	// A chart vendor's GitHub repository advisories (2026-12-10,
	// grafana-community/helm-charts GHSA-jmcf-mrh6-hp33): neither OSV nor
	// GitHub's global database has a Helm ecosystem.
	{136, "advisories", "a chart's repository advisory marks nothing", "cmd/pinup/chartadvisories.go",
		"\t\t\t\t\tif !vuln.Names(name) {", "\t\t\t\t\tif true || !vuln.Names(name) {", []string{"./cmd/pinup/"}, false, ""},
	{137, "advisories", "an oci:// chart is not the OCI package an advisory names", "repoadv/repoadv.go",
		"\tif _, rest, ok := strings.Cut(name, \"://\"); ok {", "\tif _, rest, ok := strings.Cut(name, \"://\"); false && ok {", []string{"./repoadv/"}, false, ""},
	{138, "advisories", "a vulnerable range's lower bound is ignored", "repoadv/repoadv.go",
		"\t\tcase \">=\":\n\t\t\tin = c >= 0", "\t\tcase \">=\":\n\t\t\tin = true", []string{"./repoadv/"}, false, ""},
	{139, "advisories", "a chart's index names only one source", "datasource/helmds/helmds.go",
		"\t\tSourceURLs: sourceURLsOf(versions[0]),", "\t\tSourceURLs: []string{sourceURLOf(versions[0])},", []string{"./datasource/helmds/"}, false, ""},
	// An .npmrc's scope registry (2026-12-31): ignored, a private scope is
	// asked at registry.npmjs.org and every lookup 404s; read over the
	// configuration, a manager's registryUrls stops counting.
	{140, "delivery", "an .npmrc scope registry is ignored", "cmd/pinup/whatif.go",
		"\t\t\td = scopeRegistry(scopes, d)\n", "\t\t\t_ = scopes\n", []string{"./cmd/pinup/"}, false, ""},
	{141, "delivery", "an .npmrc scope registry overrides the configuration's", "cmd/pinup/npmrc.go",
		"|| len(d.RegistryURLs) > 0 {", "{", []string{"./cmd/pinup/"}, false, ""},
	// extractVersion's major/minor/patch groups (2026-12-31): a tag like
	// VER-2-15-0 read without the dots, or a version group losing to them.
	{142, "planner", "major/minor/patch groups are not joined with dots", "planner/planner.go",
		"\t\treturn strings.Join(parts, \".\"), true\n\t}, nil", "\t\treturn strings.Join(parts, \"\"), true\n\t}, nil", []string{"./planner/"}, false, ""},
	{143, "planner", "a version group does not win over major", "planner/planner.go",
		"\tif names[\"version\"] {", "\tif names[\"version\"] && !names[\"major\"] {", []string{"./planner/"}, false, ""},
	// customDatasources format html (2026-12-31): a comment or a script
	// body read as links, or every link but the first dropped.
	{144, "datasource", "html comments are read as markup", "datasource/customds/html.go",
		"\t\tcase bytes.HasPrefix(doc[i:], []byte(\"!--\")):", "\t\tcase false && bytes.HasPrefix(doc[i:], []byte(\"!--\")):", []string{"./datasource/customds/"}, false, ""},
	{145, "datasource", "an html page yields only its first link", "datasource/customds/customds.go",
		"\t\t\treleases = append(releases, map[string]any{\"version\": h})\n\t\t}", "\t\t\treleases = append(releases, map[string]any{\"version\": h})\n\t\t\tbreak\n\t\t}", []string{"./datasource/customds/"}, false, ""},
	// Mergeable options combine across layers as Renovate combines them
	// (2026-11-12): a repository's partial vulnerabilityAlerts dropped the
	// runner's labels, schedule and automerge; golang!447 repeated them.
	{120, "config", "merge objects are replaced by a later layer", "config/preset/preset.go",
		"if subOK && existingOK && mergeKeys[k] {", "if false && subOK && existingOK && mergeKeys[k] {", []string{"./config/preset/", "./cmd/pinup/"}, false, ""},
	{121, "config", "only packageRules, customManagers and description concatenate", "config/preset/preset.go",
		"func isConcat(k string) bool { return concatKeys[k] }", "func isConcat(k string) bool {\n\treturn k == \"packageRules\" || k == \"customManagers\" || k == \"description\"\n}", []string{"./config/preset/"}, false, ""},
	// A failed security request behind the default branch (2027-01-01,
	// devops/rpm-packages: four security requests red for two days on a
	// base that predated the fix on main): rebuilt once per default-branch
	// commit, only when it failed, only when it is the bot's alone.
	{146, "redrebase", "a failed security request is rebuilt onto the same commit again", "runner/redrebase.go",
		"\tcase prior == main:\n", "\tcase false:\n", []string{"./runner/"}, false, ""},
	{147, "redrebase", "a security request that did not fail is rebuilt", "runner/redrebase.go",
		"\tcase st.PipelineStatus != \"failed\":", "\tcase false && st.PipelineStatus != \"failed\":", []string{"./runner/"}, false, ""},
	{148, "redrebase", "a request with a commit not signed by the bot is rebuilt", "runner/redrebase.go",
		"\tif why := notBotSigned(sigs, *r.bot); why != \"\" {", "\tif why := notBotSigned(sigs, *r.bot); false && why != \"\" {", []string{"./runner/"}, false, ""},
	// A rule's vulnerabilityAlerts merges into the inherited one
	// (devops/rpm-packages, php86 extensions: the security fixes lost the
	// security label when the rule's object replaced the runner's).
	{149, "config", "a rule's vulnerabilityAlerts replaces the inherited object", "rules/rules.go",
		"\t\t\t\t\t\tcase childMergedKeys[k]:", "\t\t\t\t\t\tcase false && childMergedKeys[k]:", []string{"./rules/"}, false, ""},
	{150, "config", "addLabels inside a rule's object replaces instead of appending", "config/preset/mergeable.go",
		"isList && existing != nil && concatKeys[k] {", "isList && existing != nil && concatKeys[k] && false {", []string{"./config/preset/"}, false, ""},
}

func TestMutatorTableIsWellFormed(t *testing.T) {
	ids := map[int]bool{}
	layers := map[string]int{}
	sentinels := 0
	for _, m := range mutators {
		if ids[m.ID] {
			t.Errorf("mutator %d listed twice", m.ID)
		}
		ids[m.ID] = true
		if m.Sentinel {
			sentinels++
			continue
		}
		layers[m.Layer]++
		if m.Old == "" || m.Old == m.New || len(m.Tests) == 0 {
			t.Errorf("mutator %d (%s) is not a change with tests", m.ID, m.Name)
		}
	}
	for i := 1; i <= len(mutators); i++ {
		if !ids[i] {
			t.Errorf("ids are not contiguous: %d missing", i)
		}
	}
	if sentinels != 1 {
		t.Errorf("%d sentinels, want exactly one", sentinels)
	}
	if len(mutators)-sentinels < 20 {
		t.Errorf("%d mutators, want at least 20", len(mutators)-sentinels)
	}
	for layer, n := range layers {
		if n < 2 {
			t.Errorf("layer %s has %d mutator(s); each layer is broken at least twice", layer, n)
		}
	}
	// Every mutator's Old must exist exactly once in the tree it targets,
	// or the mutator silently mutates nothing.
	root := repoRoot(t)
	for _, m := range mutators {
		src, err := os.ReadFile(filepath.Join(root, m.File))
		if err != nil {
			t.Errorf("mutator %d: %v", m.ID, err)
			continue
		}
		if n := strings.Count(string(src), m.Old); n != 1 {
			t.Errorf("mutator %d (%s): Old occurs %d times in %s, want exactly 1", m.ID, m.Name, n, m.File)
		}
	}
}

// TestEveryMutatorIsDetected copies the tree, breaks it one way at a time,
// and expects the named tests to go red - except the sentinel, which must
// stay green.
func TestEveryMutatorIsDetected(t *testing.T) {
	if os.Getenv("PINUP_MUTATE") == "" {
		t.Skip("set PINUP_MUTATE=1; the suite runs go test twenty-one times")
	}
	root := repoRoot(t)
	work := t.TempDir()
	copyTracked(t, root, work)
	var detected, missed []string
	elsewhere := 0
	for _, m := range mutators {
		if m.OS != "" && m.OS != runtime.GOOS {
			// Not measurable here, and not counted as seen: the gate is
			// untested on this machine, which is what the log says.
			t.Logf("mutator %d (%s) can be seen red on %s only; not measured here", m.ID, m.Name, m.OS)
			elsewhere++
			continue
		}
		path := filepath.Join(work, m.File)
		orig, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(orig), m.Old, m.New, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		args := append([]string{"test", "-count=1", "-v"}, m.Tests...)
		cmd := exec.Command("go", args...)
		cmd.Dir = work
		out, runErr := cmd.CombinedOutput()
		if err := os.WriteFile(path, orig, 0o644); err != nil {
			t.Fatal(err)
		}
		red := runErr != nil
		// Tests that skipped are tests that did not look: a package whose
		// every test skipped (no git on this machine, say) cannot have
		// seen the mutation, and saying "green" would be the lie this
		// suite exists to catch.
		blind := !red && !bytes.Contains(out, []byte("--- PASS")) && bytes.Contains(out, []byte("--- SKIP"))
		switch {
		case m.Sentinel && red:
			t.Errorf("sentinel %d (%s) was detected; the suite cannot tell red from green:\n%s", m.ID, m.Name, tail(out))
		case m.Sentinel:
			t.Logf("sentinel %d (%s): not detected, as it must be", m.ID, m.Name)
		case red:
			detected = append(detected, m.Name)
		case blind:
			missed = append(missed, m.Name)
			t.Errorf("mutator %d (%s, %s): the tests in %v all skipped on this machine, so nothing looked; the gate is untested here, not passed", m.ID, m.Name, m.Layer, m.Tests)
		default:
			missed = append(missed, m.Name)
			t.Errorf("mutator %d (%s, %s) was NOT detected by %v", m.ID, m.Name, m.Layer, m.Tests)
		}
	}
	sort.Strings(detected)
	t.Logf("detected %d/%d: %s", len(detected), len(mutators)-1-elsewhere, strings.Join(detected, "; "))
	if len(missed) > 0 {
		t.Logf("missed: %s", strings.Join(missed, "; "))
	}
}

// repoRoot is the module root: this package sits two levels below it. No
// git here - the CI image the suite runs on does not carry git.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root not found above %s: %v", wd, err)
	}
	return root
}

// copyTracked copies the source tree, leaving out what is never part of a
// build: the git directory, the module cache, caches and coverage output.
func copyTracked(t *testing.T, root, work string) {
	t.Helper()
	skip := map[string]bool{".git": true, ".go": true, ".pinup": true, "node_modules": true}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if skip[d.Name()] {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(work, rel), 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(work, rel), data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

func tail(b []byte) string {
	s := string(b)
	if len(s) > 1500 {
		return "…" + s[len(s)-1500:]
	}
	return s
}
