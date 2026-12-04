package tools

import (
	"slices"
	"strings"
	"testing"
)

func TestLines(t *testing.T) {
	cases := map[string][]string{
		"":             nil,
		"a\nb\n":       {"a", "b"},
		"a\r\nb\r\n\n": {"a", "b"},
		"a\n\nb":       {"a", "", "b"},
	}
	for raw, want := range cases {
		if got := Lines(raw); !slices.Equal(got, want) {
			t.Errorf("Lines(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestChars(t *testing.T) {
	got := Chars("ab c\nd\r\n")
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(got, want) {
		t.Errorf("Chars = %q, want %q", got, want)
	}
}

func TestMapFilterReduce(t *testing.T) {
	upper := Map(Chars("abc"), strings.ToUpper)
	if want := []string{"A", "B", "C"}; !slices.Equal(upper, want) {
		t.Errorf("Map = %q, want %q", upper, want)
	}

	notB := Filter(upper, func(s string) bool { return s != "B" })
	if want := []string{"A", "C"}; !slices.Equal(notB, want) {
		t.Errorf("Filter = %q, want %q", notB, want)
	}

	sum := Reduce([]int{1, 2, 3}, 10, func(acc, x int) int { return acc + x })
	if sum != 16 {
		t.Errorf("Reduce = %d, want 16", sum)
	}
}

func TestInputFor(t *testing.T) {
	c := newConfig([]Option{WithInput("all"), WithPartInput(2, "second")})
	cases := []struct {
		part      int
		flagInput string
		example   bool
		want      string
	}{
		{1, "", false, "all"},
		{2, "", false, "second"},
		{2, "custom", false, "custom"},
		{1, "custom", true, "example.txt"},
	}
	for _, tc := range cases {
		if got := c.inputFor(tc.part, tc.flagInput, tc.example); got != tc.want {
			t.Errorf("inputFor(%d, %q, %v) = %q, want %q", tc.part, tc.flagInput, tc.example, got, tc.want)
		}
	}

	if got := newConfig(nil).inputFor(1, "", false); got != "input.txt" {
		t.Errorf("default input = %q, want input.txt", got)
	}
}

func TestFormatKV(t *testing.T) {
	cases := []struct {
		msg  string
		kv   []any
		want string
	}{
		{"step", nil, "step"},
		{"step", []any{"last", 3, "line", "R"}, "step last=3 line=R"},
		{"step", []any{"text", "a b", "empty", ""}, `step text="a b" empty=""`},
		{"step", []any{"nums", []int{1, 2}}, `step nums="[1 2]"`},
		{"step", []any{"orphan"}, "step orphan=<missing>"},
	}
	for _, tc := range cases {
		if got := formatKV(tc.msg, tc.kv); got != tc.want {
			t.Errorf("formatKV(%q, %v) = %q, want %q", tc.msg, tc.kv, got, tc.want)
		}
	}
}

func TestPick(t *testing.T) {
	if got, _ := pick(2, "one", "two"); got != "two" {
		t.Errorf("pick(2) = %q, want two", got)
	}
	if _, err := pick(3, "one", "two"); err == nil {
		t.Error("pick(3) should fail")
	}
}
