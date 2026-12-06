package lix_test

import (
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/norniastar/lix"
)

func TestMapChangesValueTypeLazily(t *testing.T) {
	calls := 0
	sequence := lix.FromSlice([]int{1, 2, 3}).Map(func(value int) string {
		calls++
		return strconv.Itoa(value)
	})

	if calls != 0 {
		t.Fatalf("Map evaluated eagerly: calls = %d", calls)
	}

	want := []string{"1", "2", "3"}
	if result := sequence.Collect(); !slices.Equal(result, want) {
		t.Fatalf("Collect() = %v, want %v", result, want)
	}
	if calls != len(want) {
		t.Fatalf("mapper calls = %d, want %d", calls, len(want))
	}
}

func TestFilterFlatMapDropAndTake(t *testing.T) {
	result := lix.RangeWithSteps(1, 8, 1).
		Filter(func(value int) bool {
			return value%2 != 0
		}).
		FlatMap(func(value int) lix.Seq[int] {
			return lix.Of(value, -value)
		}).
		Drop(1).
		Take(4).
		Collect()

	want := []int{-1, 3, -3, 5}
	if !slices.Equal(result, want) {
		t.Fatalf("pipeline result = %v, want %v", result, want)
	}
}

func TestRejectEnumerateKeyByAndAssociate(t *testing.T) {
	type user struct {
		ID   int
		Name string
	}

	users := lix.Of(
		user{ID: 1, Name: "one"},
		user{ID: 2, Name: "two"},
		user{ID: 3, Name: "three"},
	)

	indexed := users.
		Reject(func(value user) bool { return value.ID == 2 }).
		KeyBy(func(value user) int { return value.ID }).
		MapValues(func(_ int, value user) string { return value.Name }).
		Collect()
	if !maps.Equal(indexed, map[int]string{1: "one", 3: "three"}) {
		t.Fatalf("indexed result = %v", indexed)
	}

	enumerated := users.Enumerate().Collect()
	if !maps.Equal(enumerated, map[int]user{0: {ID: 1, Name: "one"}, 1: {ID: 2, Name: "two"}, 2: {ID: 3, Name: "three"}}) {
		t.Fatalf("Enumerate() = %v", enumerated)
	}

	associated := users.Associate(func(value user) (string, int) {
		return value.Name, value.ID * 10
	}).Collect()
	if !maps.Equal(associated, map[string]int{"one": 10, "two": 20, "three": 30}) {
		t.Fatalf("Associate() = %v", associated)
	}
}

func TestFlatMap2PreservesMappedKeys(t *testing.T) {
	sequence := lix.Of("a", "b").
		FlatMap2(func(value string) lix.Seq2[int, string] {
			return lix.FromPairs([]lix.Pair[int, string]{
				{Key: 0, Value: value + "0"},
				{Key: 1, Value: value + "1"},
			})
		})
	result := lix.Pairs(sequence).Collect()

	want := []lix.Pair[int, string]{
		{Key: 0, Value: "a0"},
		{Key: 1, Value: "a1"},
		{Key: 0, Value: "b0"},
		{Key: 1, Value: "b1"},
	}
	if !slices.Equal(result, want) {
		t.Fatalf("FlatMap2() = %v, want %v", result, want)
	}
}

func TestTakeStopsSourceEarly(t *testing.T) {
	produced := 0
	source := lix.FromSeq(func(yield func(int) bool) {
		for value := range 100 {
			produced++
			if !yield(value) {
				return
			}
		}
	})

	result := source.Take(3).Collect()
	if !slices.Equal(result, []int{0, 1, 2}) {
		t.Fatalf("Take(3) = %v, want [0 1 2]", result)
	}
	if produced != 3 {
		t.Fatalf("source produced %d values, want early stop after 3", produced)
	}
}

func TestSeq2Transformations(t *testing.T) {
	result := lix.FromMap(map[string]int{"a": 1, "b": 2, "c": 3}).
		Filter(func(_ string, value int) bool {
			return value%2 != 0
		}).
		MapValues(func(key string, value int) string {
			return key + strconv.Itoa(value)
		}).
		MapKeys(func(key string, _ string) string {
			return "key-" + key
		}).
		Collect()

	want := map[string]string{"key-a": "a1", "key-c": "c3"}
	if !maps.Equal(result, want) {
		t.Fatalf("Seq2 pipeline = %v, want %v", result, want)
	}
}

func TestSeq2RejectUniqByAndFlatMap2(t *testing.T) {
	sequence := lix.FromPairs([]lix.Pair[string, int]{
		{Key: "a", Value: 1},
		{Key: "b", Value: 2},
		{Key: "c", Value: 3},
		{Key: "d", Value: 4},
	})

	result := sequence.
		Reject(func(_ string, value int) bool { return value == 2 }).
		UniqBy(func(_ string, value int) int { return value % 2 }).
		FlatMap2(func(key string, value int) lix.Seq2[string, int] {
			return lix.FromPairs([]lix.Pair[string, int]{{Key: "mapped-" + key, Value: value * 10}})
		})

	want := []lix.Pair[string, int]{{Key: "mapped-a", Value: 10}, {Key: "mapped-d", Value: 40}}
	if collected := lix.Pairs(result).Collect(); !slices.Equal(collected, want) {
		t.Fatalf("Seq2 transformations = %v, want %v", collected, want)
	}
}

func TestSeq2FlatMapDropAndTake(t *testing.T) {
	result := lix.FromPairs([]lix.Pair[string, int]{
		{Key: "one", Value: 1},
		{Key: "two", Value: 2},
		{Key: "three", Value: 3},
	}).
		Drop(1).
		Take(1).
		FlatMap(func(key string, value int) lix.Seq[string] {
			return lix.Of(key, strconv.Itoa(value))
		}).
		Collect()

	if !slices.Equal(result, []string{"two", "2"}) {
		t.Fatalf("Seq2 FlatMap/Drop/Take = %v", result)
	}
}

func TestTakeWhileAndDropWhile(t *testing.T) {
	takeCalls := 0
	taken := lix.Of(1, 2, 3, 1).TakeWhile(func(value int) bool {
		takeCalls++
		return value < 3
	}).Collect()
	if want := []int{1, 2}; !slices.Equal(taken, want) {
		t.Fatalf("TakeWhile() = %v, want %v", taken, want)
	}
	if takeCalls != 3 {
		t.Fatalf("TakeWhile predicate calls = %d, want 3", takeCalls)
	}

	dropCalls := 0
	dropped := lix.Of(1, 2, 3, 1).DropWhile(func(value int) bool {
		dropCalls++
		return value < 3
	}).Collect()
	if want := []int{3, 1}; !slices.Equal(dropped, want) {
		t.Fatalf("DropWhile() = %v, want %v", dropped, want)
	}
	if dropCalls != 3 {
		t.Fatalf("DropWhile predicate calls = %d, want 3", dropCalls)
	}

	if result := lix.Of(1, 2).TakeWhile(func(int) bool { return true }).Collect(); !slices.Equal(result, []int{1, 2}) {
		t.Fatalf("TakeWhile(always) = %v, want [1 2]", result)
	}
	if result := lix.Of(1, 2).DropWhile(func(int) bool { return true }).Collect(); len(result) != 0 {
		t.Fatalf("DropWhile(always) = %v, want []", result)
	}
}

func TestSeq2TakeWhileAndDropWhile(t *testing.T) {
	source := []lix.Pair[string, int]{
		{Key: "one", Value: 1},
		{Key: "three", Value: 3},
		{Key: "two", Value: 2},
	}
	belowThree := func(_ string, value int) bool { return value < 3 }

	taken := lix.Pairs(lix.FromPairs(source).TakeWhile(belowThree)).Collect()
	if want := source[:1]; !slices.Equal(taken, want) {
		t.Fatalf("Seq2.TakeWhile() = %v, want %v", taken, want)
	}

	calls := 0
	dropped := lix.Pairs(lix.FromPairs(source).DropWhile(func(key string, value int) bool {
		calls++
		return belowThree(key, value)
	})).Collect()
	if want := source[1:]; !slices.Equal(dropped, want) {
		t.Fatalf("Seq2.DropWhile() = %v, want %v", dropped, want)
	}
	if calls != 2 {
		t.Fatalf("Seq2.DropWhile predicate calls = %d, want 2", calls)
	}
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		size   int
		want   [][]int
	}{
		{name: "partial last chunk", values: []int{1, 2, 3, 4, 5}, size: 2, want: [][]int{{1, 2}, {3, 4}, {5}}},
		{name: "exact multiple", values: []int{1, 2, 3, 4}, size: 2, want: [][]int{{1, 2}, {3, 4}}},
		{name: "size larger than source", values: []int{1, 2}, size: 8, want: [][]int{{1, 2}}},
		{name: "size one", values: []int{1, 2}, size: 1, want: [][]int{{1}, {2}}},
		{name: "empty", values: []int{}, size: 3, want: [][]int{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := lix.Chunk(lix.FromSlice(test.values), test.size).Collect()
			if !slices.EqualFunc(result, test.want, slices.Equal) {
				t.Fatalf("Chunk(%v, %d) = %v, want %v", test.values, test.size, result, test.want)
			}
		})
	}
}

func TestChunkReturnsIndependentSlices(t *testing.T) {
	chunks := lix.Chunk(lix.Of(1, 2, 3, 4), 2).Collect()
	chunks[0][0] = 100
	chunks[0] = append(chunks[0], 200)
	if !slices.Equal(chunks[1], []int{3, 4}) {
		t.Fatalf("second chunk = %v, want [3 4]", chunks[1])
	}
}

func TestChunkPanicsOnNonPositiveSizeAtConstruction(t *testing.T) {
	for _, size := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("Chunk(size=%d) did not panic", size)
				}
			}()
			lix.Chunk(lix.Of(1), size)
		}()
	}
}

func TestChunkPropagatesStop(t *testing.T) {
	produced := 0
	source := lix.FromSeq(func(yield func(int) bool) {
		for value := range 10 {
			produced++
			if !yield(value) {
				return
			}
		}
	})

	if count := lix.Chunk(source, 3).Take(1).Length(); count != 1 {
		t.Fatalf("downstream count = %d, want 1", count)
	}
	if produced != 3 {
		t.Fatalf("source produced %d values, want 3", produced)
	}
}

func TestConcat(t *testing.T) {
	if result := lix.Of(1, 2).Concat(lix.Of[int](), lix.Of(3), lix.Of(4, 5)).Collect(); !slices.Equal(result, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("Concat() = %v, want [1 2 3 4 5]", result)
	}
	if result := lix.Of(1, 2).Concat().Collect(); !slices.Equal(result, []int{1, 2}) {
		t.Fatalf("Concat() without others = %v, want [1 2]", result)
	}

	others := []lix.Seq[int]{lix.Of(2)}
	concatenated := lix.Of(1).Concat(others...)
	others[0] = lix.Of(99)
	if result := concatenated.Collect(); !slices.Equal(result, []int{1, 2}) {
		t.Fatalf("Concat() after caller mutation = %v, want [1 2]", result)
	}
}

func TestSeq2Concat(t *testing.T) {
	first := lix.FromPairs([]lix.Pair[string, int]{{Key: "a", Value: 1}})
	second := lix.FromPairs([]lix.Pair[string, int]{{Key: "a", Value: 2}, {Key: "b", Value: 3}})

	result := lix.Pairs(first.Concat(second)).Collect()
	want := []lix.Pair[string, int]{{Key: "a", Value: 1}, {Key: "a", Value: 2}, {Key: "b", Value: 3}}
	if !slices.Equal(result, want) {
		t.Fatalf("Seq2.Concat() = %v, want %v", result, want)
	}

	others := []lix.Seq2[string, int]{second}
	concatenated := first.Concat(others...)
	others[0] = first
	if result := lix.Pairs(concatenated).Collect(); !slices.Equal(result, want) {
		t.Fatalf("Seq2.Concat() after caller mutation = %v, want %v", result, want)
	}
}
