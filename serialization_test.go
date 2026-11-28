// Copyright IBM Corp. 2022, 2025
// SPDX-License-Identifier: MPL-2.0

package set

import (
	"cmp"
	"encoding/json"
	"testing"

	"github.com/shoenig/test/must"
)

func TestSerialization(t *testing.T) {
	t.Run("Set", func(t *testing.T) {
		set := New[int](3)
		set.InsertSlice([]int{1, 2, 3})
		bs, err := json.Marshal(set)
		must.NoError(t, err)
		must.StrContains(t, string(bs), "1")
		must.StrContains(t, string(bs), "2")
		must.StrContains(t, string(bs), "3")

		dstSet := New[int](3)
		err = json.Unmarshal(bs, dstSet)
		must.NoError(t, err)
		must.MapEq(t, dstSet.items, set.items)
	})

	t.Run("HashSet", func(t *testing.T) {
		set := NewHashSet[*company, string](10)
		set.InsertSlice([]*company{c1, c2, c3})
		bs, err := json.Marshal(set)
		must.NoError(t, err)
		must.StrContains(t, string(bs), `"street":1`)
		must.StrContains(t, string(bs), `"street":2`)
		must.StrContains(t, string(bs), `"street":3`)

		dstSet := NewHashSet[*company, string](10)
		err = json.Unmarshal(bs, dstSet)
		must.NoError(t, err)
		must.MapEqual(t, dstSet.items, set.items)
	})

	t.Run("TreeSet", func(t *testing.T) {
		set := NewTreeSet[int](cmp.Compare[int])
		set.InsertSlice([]int{10, 3, 13})
		bs, err := json.Marshal(set)
		must.NoError(t, err)
		must.StrContains(t, string(bs), "10")
		must.StrContains(t, string(bs), "3")
		must.StrContains(t, string(bs), "13")

		dstSet := NewTreeSet[int](cmp.Compare[int])
		err = json.Unmarshal(bs, dstSet)
		must.NoError(t, err)
		must.Eq(t, set.Slice(), dstSet.Slice())
	})
}

// TestUnmarshal_Replace ensures deserialization replaces the existing contents
// rather than merging into them, so elements removed from the payload do not
// linger after a configuration reload.
func TestUnmarshal_Replace(t *testing.T) {
	t.Run("Set", func(t *testing.T) {
		s := From([]int{1, 2, 3, 4})
		err := json.Unmarshal([]byte(`[5,6]`), s)
		must.NoError(t, err)
		must.MapEq(t, map[int]nothing{5: sentinel, 6: sentinel}, s.items)
	})

	t.Run("HashSet", func(t *testing.T) {
		s := HashSetFrom[hashint, int]([]hashint{1, 2, 3, 4})
		err := json.Unmarshal([]byte(`[5,6]`), s)
		must.NoError(t, err)
		must.Eq(t, 2, s.Size())
		must.True(t, s.Contains(hashint(5)))
		must.True(t, s.Contains(hashint(6)))
		must.True(t, !s.Contains(hashint(1)))
	})

	t.Run("TreeSet", func(t *testing.T) {
		s := TreeSetFrom([]int{1, 2, 3, 4}, cmp.Compare[int])
		err := json.Unmarshal([]byte(`[5,6]`), s)
		must.NoError(t, err)
		must.Eq(t, []int{5, 6}, s.Slice())
	})

	t.Run("repeated reload", func(t *testing.T) {
		s := TreeSetFrom([]int{1, 2, 3}, cmp.Compare[int])
		payloads := []string{`[1,2]`, `[2]`, `[3,4,5]`, `[]`}
		expected := [][]int{{1, 2}, {2}, {3, 4, 5}, {}}
		for i, payload := range payloads {
			err := json.Unmarshal([]byte(payload), s)
			must.NoError(t, err)
			must.Eq(t, expected[i], s.Slice())
		}
	})
}

// TestUnmarshal_EmptyPayload verifies that an empty array clears the set.
func TestUnmarshal_EmptyPayload(t *testing.T) {
	t.Run("Set", func(t *testing.T) {
		s := From([]int{1, 2, 3})
		must.NoError(t, json.Unmarshal([]byte(`[]`), s))
		must.True(t, s.Empty())
	})

	t.Run("HashSet", func(t *testing.T) {
		s := HashSetFrom[hashint, int]([]hashint{1, 2, 3})
		must.NoError(t, json.Unmarshal([]byte(`[]`), s))
		must.True(t, s.Empty())
	})

	t.Run("TreeSet", func(t *testing.T) {
		s := TreeSetFrom([]int{1, 2, 3}, cmp.Compare[int])
		must.NoError(t, json.Unmarshal([]byte(`[]`), s))
		must.True(t, s.Empty())
	})
}

// TestUnmarshal_ZeroValue verifies that sets which require a
// constructor-provided function return an error instead of panicking when
// deserialized into their zero value.
func TestUnmarshal_ZeroValue(t *testing.T) {
	t.Run("Set zero value self initializes", func(t *testing.T) {
		var s Set[int]
		must.NoError(t, json.Unmarshal([]byte(`[1,2]`), &s))
		must.Eq(t, 2, s.Size())
		must.True(t, s.Contains(1))
	})

	t.Run("HashSet zero value", func(t *testing.T) {
		var s HashSet[int, int]
		err := json.Unmarshal([]byte(`[1,2]`), &s)
		must.ErrorIs(t, err, errZeroValue)
		must.True(t, s.Empty())
	})

	t.Run("TreeSet zero value", func(t *testing.T) {
		var s TreeSet[int]
		err := json.Unmarshal([]byte(`[1,2]`), &s)
		must.ErrorIs(t, err, errZeroValue)
		must.True(t, s.Empty())
	})
}

// TestUnmarshal_InvalidPayload ensures a payload that fails to decode leaves
// the previously loaded set untouched.
func TestUnmarshal_InvalidPayload(t *testing.T) {
	t.Run("Set", func(t *testing.T) {
		s := From([]int{1, 2, 3})
		err := json.Unmarshal([]byte(`not-json`), s)
		must.Error(t, err)
		must.Eq(t, 3, s.Size())
	})

	t.Run("HashSet", func(t *testing.T) {
		s := HashSetFrom[hashint, int]([]hashint{1, 2, 3})
		err := json.Unmarshal([]byte(`not-json`), s)
		must.Error(t, err)
		must.Eq(t, 3, s.Size())
	})

	t.Run("TreeSet", func(t *testing.T) {
		s := TreeSetFrom([]int{1, 2, 3}, cmp.Compare[int])
		err := json.Unmarshal([]byte(`not-json`), s)
		must.Error(t, err)
		must.Eq(t, []int{1, 2, 3}, s.Slice())
	})
}

// TestTreeSet_UnmarshalReusesNodes verifies that reloading a TreeSet recycles
// its existing nodes rather than freeing and reallocating the whole tree.
func TestTreeSet_UnmarshalReusesNodes(t *testing.T) {
	s := TreeSetFrom([]int{1, 2, 3, 4, 5}, cmp.Compare[int])
	originalNodes := len(s.pool)
	must.Eq(t, 0, originalNodes)

	// After clearing, every removed node must be available in the pool.
	must.NoError(t, s.resetForUnmarshal())
	must.Eq(t, 5, len(s.pool))
	must.Eq(t, 0, s.Size())

	// Reload with fewer elements: the rebuilt nodes come from the pool.
	must.NoError(t, json.Unmarshal([]byte(`[6,7]`), s))
	must.Eq(t, []int{6, 7}, s.Slice())
	must.Eq(t, 3, len(s.pool))

	// A subsequent reload growing beyond the current tree still works and
	// allocates only the additional nodes beyond the pool capacity.
	must.NoError(t, json.Unmarshal([]byte(`[1,2,3,4,5,6]`), s))
	must.Eq(t, []int{1, 2, 3, 4, 5, 6}, s.Slice())
	must.Eq(t, 0, len(s.pool))
	must.Eq(t, 6, s.Size())
}

// TestMarshal_FormatUnchanged locks in the JSON array wire format so existing
// configuration files stay readable.
func TestMarshal_FormatUnchanged(t *testing.T) {
	t.Run("Set", func(t *testing.T) {
		bs, err := json.Marshal(From([]int{1, 2, 3}))
		must.NoError(t, err)
		var decoded []int
		must.NoError(t, json.Unmarshal(bs, &decoded))
		must.MapEq(t, map[int]nothing{1: sentinel, 2: sentinel, 3: sentinel}, From(decoded).items)
	})

	t.Run("TreeSet", func(t *testing.T) {
		bs, err := json.Marshal(TreeSetFrom([]int{3, 1, 2}, cmp.Compare[int]))
		must.NoError(t, err)
		must.Eq(t, `[1,2,3]`, string(bs))
	})
}
