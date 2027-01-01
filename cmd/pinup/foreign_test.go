// SPDX-FileCopyrightText: 2027 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/runner"
)

// A branch left alone for somebody else's commits is a warning: the summary
// names it by project, branch, request and author and counts it; a run
// that left none prints neither.
func TestSummaryNamesTheBranchesLeftForForeignCommits(t *testing.T) {
	var out, errw bytes.Buffer
	summarise(&out, &errw, "devops/packages", &model.Plan{}, []runner.Outcome{
		{Branch: "pinup/syft-1.x", Action: "held", MRIID: 796, Message: "foreign commits: agent@example.invalid", Foreign: []string{"agent@example.invalid"}},
		{Branch: "pinup/other", Action: "created", MRIID: 800},
	}, nil)
	got := out.String()
	for _, want := range []string{
		"  held      pinup/syft-1.x !796  foreign commits: agent@example.invalid\n",
		"  foreign-commits kept devops/packages pinup/syft-1.x !796: agent@example.invalid\n",
		"  foreign commits: 1 branch(es) left to their authors, not failed\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "foreign-commits kept devops/packages pinup/other") {
		t.Errorf("a branch without foreign commits is listed:\n%s", got)
	}

	out.Reset()
	summarise(&out, &errw, "devops/packages", &model.Plan{}, []runner.Outcome{{Branch: "pinup/other", Action: "created", MRIID: 800}}, nil)
	if strings.Contains(out.String(), "foreign") {
		t.Errorf("a run that left nothing printed foreign commits:\n%s", out.String())
	}
}

// The exit status: a branch left for foreign commits fails neither a
// narrowed run nor a full one; a real failure beside it still fails the
// narrowed run, and names only the branch that failed.
func TestForeignCommitsDoNotFailTheProject(t *testing.T) {
	foreign := runner.Outcome{Branch: "pinup/syft-1.x", Action: "held", MRIID: 796, Message: "foreign commits: agent@example.invalid", Foreign: []string{"agent@example.invalid"}}
	failed := runner.Outcome{Branch: "pinup/grpc-1.x", Action: "failed", Message: "push: remote rejected"}
	for _, tc := range []struct {
		name     string
		o        *runOptions
		outcomes []runner.Outcome
		wantErr  bool
	}{
		{"full run, foreign commits only", &runOptions{}, []runner.Outcome{foreign}, false},
		{"fast lane, foreign commits only", &runOptions{released: "a/b"}, []runner.Outcome{foreign}, false},
		{"--package, foreign commits only", &runOptions{pkg: "go|google.golang.org/grpc"}, []runner.Outcome{foreign}, false},
		{"fast lane, foreign commits and a failed push", &runOptions{released: "a/b"}, []runner.Outcome{foreign, failed}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := narrowedRunFailure(tc.o, "devops/packages", tc.outcomes)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, want error %v", err, tc.wantErr)
			}
			if err != nil && (!strings.Contains(err.Error(), "pinup/grpc-1.x") || strings.Contains(err.Error(), "pinup/syft-1.x")) {
				t.Errorf("error %q must name the failed branch and not the foreign one", err)
			}
		})
	}

	// Across projects: one project that only left a branch to its author
	// is not a failed project; one that really failed still is, and only
	// that one is counted - the run's exit status follows the count.
	var out, errw strings.Builder
	n := forEach([]string{"devops/packages", "devops/broken"}, 2, func(p string, pout, _ io.Writer) error {
		if p == "devops/broken" {
			return errors.New("runner: counting open merge requests: status 403")
		}
		summarise(pout, io.Discard, p, &model.Plan{}, []runner.Outcome{foreign}, nil)
		return narrowedRunFailure(&runOptions{}, p, []runner.Outcome{foreign})
	}, &out, &errw)
	if n != 1 {
		t.Errorf("failed projects = %d, want 1 (the 403 only)", n)
	}
	if !strings.Contains(out.String(), "foreign-commits kept devops/packages pinup/syft-1.x !796") {
		t.Errorf("the summary of the passing project is missing:\n%s", out.String())
	}
	n = forEach([]string{"devops/packages"}, 1, func(p string, pout, _ io.Writer) error {
		return narrowedRunFailure(&runOptions{}, p, []runner.Outcome{foreign})
	}, &out, &errw)
	if n != 0 {
		t.Errorf("failed projects = %d, want 0: foreign commits alone keep the exit status", n)
	}
}
