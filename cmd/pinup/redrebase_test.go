// SPDX-FileCopyrightText: 2027 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/runner"
)

// Only an explicit false turns the rebuild of a failed security request
// off; unset, true or anything else leaves it on.
func TestRebaseFailedSecurityIsOffOnlyWhenFalse(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want bool
	}{
		{in: false, want: true},
		{in: true},
		{in: nil},
		{in: "false"},
	} {
		if got := isFalse(tc.in); got != tc.want {
			t.Errorf("isFalse(%#v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// The summary names every security request the rebuild judged, with its
// reason, and counts them; a run that judged none prints no count.
func TestSummaryCountsTheFailedSecurityDecisions(t *testing.T) {
	var out, errw bytes.Buffer
	summarise(&out, &errw, "group/p", &model.Plan{}, []runner.Outcome{
		{Branch: "pinup/a", Action: "updated", MRIID: 3, RedRebase: "pipeline failed on base aaaaaaa; rebuilt onto origin/main bbbbbbb", RedRebased: true},
		{Branch: "pinup/b", Action: "unchanged", MRIID: 4, RedRebase: "pipeline running, not failed"},
		{Branch: "pinup/c", Action: "created", MRIID: 5},
	}, nil)
	got := out.String()
	for _, want := range []string{
		"  failed-security rebuilt pinup/a !3: pipeline failed on base aaaaaaa; rebuilt onto origin/main bbbbbbb\n",
		"  failed-security kept pinup/b !4: pipeline running, not failed\n",
		"  failed security requests: 2 judged, 1 rebuilt onto the default branch\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "pinup/c !5:") {
		t.Errorf("a request not judged is in the decisions:\n%s", got)
	}

	out.Reset()
	summarise(&out, &errw, "group/p", &model.Plan{}, []runner.Outcome{{Branch: "pinup/c", Action: "created", MRIID: 5}}, nil)
	if strings.Contains(out.String(), "failed security") {
		t.Errorf("a run that judged nothing printed a count:\n%s", out.String())
	}
}
