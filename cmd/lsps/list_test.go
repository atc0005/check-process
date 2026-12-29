// https://github.com/atc0005/check-process
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package main

import (
	"strings"
	"testing"

	"github.com/atc0005/check-process/internal/process"
)

func TestListOtherProcessesTotal(t *testing.T) {
	t.Parallel()

	idle := process.Process{Pid: 1, State: process.KernelCurrentProcessStateIdle}
	sleeping := process.Process{Pid: 2, State: process.KernelAnyProcessStateSleeping}
	zombie := process.Process{Pid: 3, State: process.KernelAnyProcessStateZombie}

	for _, tc := range []struct {
		name string
		all  process.Processes
		want string
	}{
		{
			name: "no problematic processes",
			all:  process.Processes{idle, sleeping},
			want: "\nSUMMARY:\n\n  - I (idle) [1]\n  - S (sleeping) [1]\n\nAll processes: 2\n",
		},
		{
			name: "total includes separately reported processes",
			all:  process.Processes{sleeping, zombie},
			want: "\nSUMMARY:\n\n  - S (sleeping) [1]\n\nAll processes: 2\n",
		},
		{
			name: "only problematic processes",
			all:  process.Processes{zombie},
			want: "\nAll processes: 1\n",
		},
		{
			name: "empty collection",
			want: "\nAll processes: 0\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			problematic := tc.all.States(process.KnownProblemProcessStates())
			listOtherProcesses(&out, problematic, tc.all, false)
			if got := out.String(); got != tc.want {
				t.Errorf("want %q, got %q", tc.want, got)
			}
		})
	}
}

func TestListOtherProcessesTotalBeforeDetails(t *testing.T) {
	t.Parallel()

	all := process.Processes{{Pid: 1, State: process.KernelAnyProcessStateSleeping}}
	var out strings.Builder
	listOtherProcesses(&out, nil, all, true)

	summary, _, found := strings.Cut(out.String(), strings.Repeat("-", 50))
	if !found || !strings.HasSuffix(summary, "\nAll processes: 1\n\n") {
		t.Errorf("expected the total before the details separator, got %q", out.String())
	}
}
