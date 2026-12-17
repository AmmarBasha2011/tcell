// Copyright 2026 The TCell Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !js && !wasm
// +build !js,!wasm

package tcell

import (
	"testing"
	"time"
)

type timeoutKey struct {
	str string
	mod ModMask
}

// A sequence that never finishes must be reported as the keys it consists of:
// the introducer as Alt+<key>, then every parameter and intermediate byte in
// order. Before this, anything after the introducer cleared it and the whole
// sequence was dropped.
func TestInputPartialSequenceTimeout(t *testing.T) {
	cases := []struct {
		name string
		seq  string
		want []timeoutKey
	}{
		{"bare CSI introducer", "\x1b[", []timeoutKey{{"[", ModAlt}}},
		{"one parameter digit", "\x1b[1", []timeoutKey{{"[", ModAlt}, {"1", ModNone}}},
		{"two parameter digits", "\x1b[12", []timeoutKey{{"[", ModAlt}, {"1", ModNone}, {"2", ModNone}}},
		{"dangling separator", "\x1b[1;", []timeoutKey{{"[", ModAlt}, {"1", ModNone}, {";", ModNone}}},
		{"two parameters", "\x1b[1;2", []timeoutKey{{"[", ModAlt}, {"1", ModNone}, {";", ModNone}, {"2", ModNone}}},
		{"private marker", "\x1b[?", []timeoutKey{{"[", ModAlt}, {"?", ModNone}}},
		{"private marker and digit", "\x1b[?1", []timeoutKey{{"[", ModAlt}, {"?", ModNone}, {"1", ModNone}}},
		{"sgr mouse marker", "\x1b[<", []timeoutKey{{"[", ModAlt}, {"<", ModNone}}},
		{"intermediate space", "\x1b[ ", []timeoutKey{{"[", ModAlt}, {" ", ModNone}}},
		{"intermediate bang", "\x1b[!", []timeoutKey{{"[", ModAlt}, {"!", ModNone}}},
		{"long parameter list", "\x1b[1;2;3", []timeoutKey{{"[", ModAlt}, {"1", ModNone}, {";", ModNone}, {"2", ModNone}, {";", ModNone}, {"3", ModNone}}},
		{"bare SS3 introducer", "\x1bO", []timeoutKey{{"O", ModAlt}}},
		{"bare OSC introducer", "\x1b]", []timeoutKey{{"]", ModAlt}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			evch := make(chan Event, 64)
			ip := newInputParser(evch)
			ip.ScanUTF8([]byte(tc.seq))
			// Age the last byte past escapeSequenceTimeout, then flush the way
			// the screen's input loop does when WaitDuration expires. Backdating
			// keyTime keeps the test instant without changing the path taken.
			ip.keyTime = time.Now().Add(-2 * escapeSequenceTimeout)
			ip.Scan()

			var got []timeoutKey
			deadline := time.After(100 * time.Millisecond)
		loop:
			for {
				select {
				case ev := <-evch:
					if ke, ok := ev.(*EventKey); ok {
						got = append(got, timeoutKey{ke.Str(), ke.Modifiers()})
					}
				case <-deadline:
					break loop
				}
			}

			if len(got) != len(tc.want) {
				t.Fatalf("sequence %q reported %v, want %v", tc.seq, got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("sequence %q key %d = %v, want %v (all: %v)", tc.seq, i, got[i], tc.want[i], got)
				}
			}
		})
	}
}
