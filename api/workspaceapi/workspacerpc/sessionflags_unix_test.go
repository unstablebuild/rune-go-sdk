// Copyright 2026 Unstable Build, LLC.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !windows

package workspacerpc

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSessionFlags(t *testing.T) {
	for _, tc := range []struct {
		name            string
		attr            *syscall.SysProcAttr
		setsid, setctty bool
	}{
		{name: "nil attr"},
		{name: "neither", attr: &syscall.SysProcAttr{}},
		{name: "setsid", attr: &syscall.SysProcAttr{Setsid: true}, setsid: true},
		{
			name:   "setsid and setctty",
			attr:   &syscall.SysProcAttr{Setsid: true, Setctty: true},
			setsid: true, setctty: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setsid, setctty := sessionFlags(tc.attr)
			assert.Equal(t, tc.setsid, setsid)
			assert.Equal(t, tc.setctty, setctty)
		})
	}
}
