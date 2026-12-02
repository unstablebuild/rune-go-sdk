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

package workspaceapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileURIWindows(t *testing.T) {
	for _, tc := range []struct {
		local, uri, path, localPath, name, dir string
	}{
		{
			local: `C:\Users\me\x.go`, uri: "file:///C:/Users/me/x.go",
			path: "/C:/Users/me/x.go", localPath: "C:/Users/me/x.go",
			name: "x.go", dir: "file:///C:/Users/me",
		},
		{
			local: "D:/work", uri: "file:///D:/work",
			path: "/D:/work", localPath: "D:/work",
			name: "work", dir: "file:///D:/",
		},
		{
			local: `C:\a\..\b`, uri: "file:///C:/b",
			path: "/C:/b", localPath: "C:/b",
			name: "b", dir: "file:///C:/",
		},
		{
			local: `c:\work`, uri: "file:///C:/work",
			path: "/C:/work", localPath: "C:/work",
			name: "work", dir: "file:///C:/",
		},
	} {
		t.Run(tc.local, func(t *testing.T) {
			u, err := FileURI(tc.local)
			require.NoError(t, err)
			assert.Equal(t, tc.uri, u.String())
			assert.Equal(t, tc.path, u.Path())
			assert.Equal(t, tc.localPath, u.LocalPath())
			assert.Equal(t, tc.name, u.Name())
			assert.Equal(t, tc.dir, Dir(u).String())
		})
	}
}

func TestLocalPathWindows(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{in: "/C:/Users/me", want: "C:/Users/me"},
		{in: `\C:\Users\me`, want: `C:\Users\me`},
		{in: "C:/Users/me", want: "C:/Users/me"},
		{in: "~/.rune/debug.log", want: "~/.rune/debug.log"},
		{in: "relative/path", want: "relative/path"},
		{in: "/", want: "/"},
	} {
		t.Run(tc.in, func(t *testing.T) {
			assert.Equal(t, tc.want, LocalPath(tc.in))
		})
	}
}

func TestRelPathWindows(t *testing.T) {
	for _, tc := range []struct {
		base, target, want string
	}{
		{base: `C:\work`, target: `C:\work`, want: "."},
		{base: `C:\work`, target: `C:\work\file.go`, want: "file.go"},
		{base: `C:\work`, target: `C:\work\dir\file.go`, want: "dir/file.go"},
		{base: `C:\work`, target: `D:\other\file.go`, want: "/D:/other/file.go"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			base, err := FileURI(tc.base)
			require.NoError(t, err)
			target, err := FileURI(tc.target)
			require.NoError(t, err)
			assert.Equal(t, tc.want, RelPath(base, target))
		})
	}
}

func TestExpandPathWithURIWindows(t *testing.T) {
	root, err := FileURI(`C:\work`)
	require.NoError(t, err)
	for _, tc := range []struct {
		in, want string
	}{
		{in: "file.go", want: `C:\work\file.go`},
		{in: "/C:/work/file.go", want: "C:/work/file.go"},
		{in: `\C:\work\file.go`, want: `C:\work\file.go`},
		{in: `D:\other\file.go`, want: `D:\other\file.go`},
		{in: "~/file.go", want: `C:\work\file.go`},
	} {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ExpandPathWithURI(tc.in, root)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
