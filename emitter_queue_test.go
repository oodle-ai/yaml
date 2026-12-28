package yaml

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// checkQueue encodes v with one encoder, documents times. It fails if the
// event queue of the emitter grows past its initial capacity, and returns
// the output.
func checkQueue(t *testing.T, documents int, v interface{}) string {
	t.Helper()
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	for i := 0; i < documents; i++ {
		if err := enc.Encode(v); err != nil {
			t.Fatalf("Encode: %v", err)
		}
		if c := cap(enc.encoder.emitter.events); c > initial_queue_size {
			t.Fatalf("document %d: the event queue has capacity %d, want at most %d", i, c, initial_queue_size)
		}
	}
	if err := enc.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return buf.String()
}

func TestEmitterQueueLongSequence(t *testing.T) {
	var items []string
	var want strings.Builder
	for i := 0; i < 10000; i++ {
		items = append(items, fmt.Sprintf("item-%d", i))
		fmt.Fprintf(&want, "- item-%d\n", i)
	}
	if got := checkQueue(t, 1, items); got != want.String() {
		t.Error("the output of a long sequence is wrong")
	}
}

func TestEmitterQueueManyDocuments(t *testing.T) {
	const documents = 1000
	doc := queueDocument{A: "x", B: []int{1, 2}}
	one := "a: x\nb:\n    - 1\n    - 2\n"
	want := strings.TrimSuffix(strings.Repeat(one+"---\n", documents), "---\n")
	if got := checkQueue(t, documents, doc); got != want {
		t.Error("the output of many documents is wrong")
	}
}

// queueDocument has a fixed key order.
type queueDocument struct {
	A string
	B []int
}

// In a nested collection an event waits after each call, so the queue is
// never empty until the first scalar.
func TestEmitterQueueDeepNesting(t *testing.T) {
	const depth = 500
	var seq, m interface{} = "x", "x"
	for i := 0; i < depth; i++ {
		seq = []interface{}{seq}
		m = map[string]interface{}{"a": m}
	}
	if got, want := checkQueue(t, 1, seq), strings.Repeat("- ", depth)+"x\n"; got != want {
		t.Error("the output of nested sequences is wrong")
	}
	var back interface{}
	if err := Unmarshal([]byte(checkQueue(t, 1, m)), &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if fmt.Sprint(back) != fmt.Sprint(m) {
		t.Error("nested mappings change in a round trip")
	}
}

func TestEmitterQueueEmptyCollections(t *testing.T) {
	type pair struct {
		M map[string]string
		S []string
	}
	items := make([]pair, 1000)
	for i := range items {
		items[i] = pair{M: map[string]string{}, S: []string{}}
	}
	want := strings.Repeat("- m: {}\n  s: []\n", len(items))
	if got := checkQueue(t, 1, items); got != want {
		t.Error("the output of empty collections is wrong")
	}
}

func TestEmitterQueueComments(t *testing.T) {
	const in = "# head\na: 1 # line\nb:\n    # item\n    - x\n    - y # last\n# foot\n"
	var node Node
	if err := Unmarshal([]byte(in), &node); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got := checkQueue(t, 1, &node); got != in {
		t.Errorf("comments change in a round trip:\n%s", got)
	}
}

func BenchmarkMarshalLongSequence(b *testing.B) {
	items := make([]string, 100000)
	for i := range items {
		items[i] = "value"
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Marshal(items); err != nil {
			b.Fatal(err)
		}
	}
}
