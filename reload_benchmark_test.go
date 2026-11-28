// Copyright IBM Corp. 2022, 2026
// SPDX-License-Identifier: MPL-2.0

package set

import (
	"cmp"
	"encoding/json"
	"testing"
)

// BenchmarkTreeSet_Reload measures a configuration reload: deserialize a
// payload of the same size into an already populated TreeSet. Nodes from the
// previous tree are reused, so no per-element allocation should occur.
func BenchmarkTreeSet_Reload(b *testing.B) {
	payload, err := json.Marshal(TreeSetFrom(make([]int, 100_000), cmp.Compare[int]))
	if err != nil {
		b.Fatal(err)
	}
	s := TreeSetFrom(make([]int, 100_000), cmp.Compare[int])

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := json.Unmarshal(payload, s); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkHashSet_Reload is the map-backed reference point; clearing retains
// the map's bucket capacity.
func BenchmarkHashSet_Reload(b *testing.B) {
	payload, err := json.Marshal(HashSetFrom[hashint, int](make([]hashint, 100_000)))
	if err != nil {
		b.Fatal(err)
	}
	s := HashSetFrom[hashint, int](make([]hashint, 100_000))

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := json.Unmarshal(payload, s); err != nil {
			b.Fatal(err)
		}
	}
}
