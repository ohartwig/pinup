// SPDX-FileCopyrightText: 2027 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/fake/platformfake"
	"github.com/ohartwig/pinup/git"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

// A project with merge requests off, or with nothing in its repository,
// is skipped as a whole: a `skipped <project>: <reason>` line, the run's
// count, a report that says so - and not a failure. Any other error on the
// project, a 403 included, still fails it. Measured 2027-01-01: a new
// mirror project with merge requests off failed the devops partition on
// every attempt ("counting open merge requests: ... (status 403)").
func TestAProjectWithoutMergeRequestsOrContentIsSkipped(t *testing.T) {
	if err := git.Available(); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	dirs := map[string]string{}
	for _, name := range []string{"mirror", "fresh", "both", "forbidden"} {
		dir := filepath.Join(root, name)
		cmd := exec.Command("git", "init", "--quiet", "--initial-branch=main", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git init: %v: %s", err, out)
		}
		dirs[name] = dir
	}
	// A project with both is named empty: that is the more basic fact.
	pf := &platformfake.Platform{}
	pf.ProjectInfo = map[string]publish.Project{
		"mirror": {Path: "devops/mirror", DefaultBranch: "main", MergeRequestsDisabled: true},
		"fresh":  {Path: "devops/fresh", DefaultBranch: "main", EmptyRepository: true},
		"both":   {Path: "devops/both", DefaultBranch: "main", EmptyRepository: true, MergeRequestsDisabled: true},
	}
	pf.ProjectErr = map[string]error{"forbidden": errors.New(`gitlab: the token cannot access project "devops/forbidden" (status 403)`)}
	reports := filepath.Join(root, "reports")
	if err := os.Mkdir(reports, 0o755); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(reports, "%s.json")
	run := func(o *runOptions, names ...string) (int, string, string) {
		var out, errw strings.Builder
		failed := forEach(names, 2, func(name string, pout, perr io.Writer) error {
			return runProject(context.Background(), o, "", dirs[name], strings.Replace(reportPath, "%s", name, 1), pout, perr)
		}, &out, &errw)
		reportSkipped(o, len(names), &out)
		return failed, out.String(), errw.String()
	}

	o := &runOptions{platform: pf, now: time.Date(2027, 1, 1, 16, 0, 0, 0, time.UTC)}
	failed, out, errw := run(o, "mirror", "fresh", "both")
	if failed != 0 {
		t.Fatalf("failed = %d, want 0: skipped projects are not failures\n%s", failed, errw)
	}
	for _, want := range []string{
		"skipped devops/mirror: mergeRequestsDisabled\n",
		"skipped devops/fresh: emptyRepository\n",
		"skipped devops/both: emptyRepository\n",
		"run: 3 of 3 projects skipped (merge requests disabled or empty repository), not failed\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("summary lacks %q:\n%s", want, out)
		}
	}
	for name, want := range map[string]model.SkipReason{"mirror": model.SkipMergeRequestsDisabled, "fresh": model.SkipEmptyRepository} {
		f, err := os.Open(filepath.Join(reports, name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		plan, err := model.ReadPlan(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: the report does not read back: %v", name, err)
		}
		if plan.Skipped != want || plan.Stats.ProjectsSkipped != 1 || plan.Repo.Path != "devops/"+name || len(plan.Updates) != 0 {
			t.Errorf("%s: report %+v", name, plan)
		}
	}
	for _, c := range pf.Calls {
		if c != "Project" {
			t.Errorf("a skipped project made the call %q: only the project is read", c)
		}
	}

	// Any other error on the project is a failure, beside a skipped one.
	o = &runOptions{platform: pf, now: o.now}
	failed, out, errw = run(o, "mirror", "forbidden")
	if failed != 1 || !strings.Contains(errw, "forbidden: run: gitlab: the token cannot access project") {
		t.Errorf("failed = %d, want the 403 as the one failure:\n%s", failed, errw)
	}
	if !strings.Contains(out, "run: 1 of 2 projects skipped") {
		t.Errorf("the skipped project is not counted:\n%s", out)
	}

	// A run that skipped nothing prints no count.
	var quiet strings.Builder
	reportSkipped(&runOptions{}, 5, &quiet)
	if quiet.Len() != 0 {
		t.Errorf("a run that skipped nothing printed %q", quiet.String())
	}
}

func TestSkipReason(t *testing.T) {
	for _, tc := range []struct {
		proj publish.Project
		want model.SkipReason
	}{
		{publish.Project{Path: "a/b", DefaultBranch: "main"}, ""},
		{publish.Project{MergeRequestsDisabled: true}, model.SkipMergeRequestsDisabled},
		{publish.Project{EmptyRepository: true}, model.SkipEmptyRepository},
		{publish.Project{EmptyRepository: true, MergeRequestsDisabled: true}, model.SkipEmptyRepository},
	} {
		if got := skipReason(tc.proj); got != tc.want {
			t.Errorf("skipReason(%+v) = %q, want %q", tc.proj, got, tc.want)
		}
	}
}
