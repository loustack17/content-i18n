package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestDiffLines_ShowsWholeChange(t *testing.T) {
	old := "1\n2\n3\n4\n5\n6\n7\n8\n9\n"
	updated := "1\n2\n3\n4\na\nb\nc\nd\ne\n5\n6\n7\n8\n9\n"
	var got bytes.Buffer
	diffLines(&got, []byte(old), []byte(updated))
	want := "@@ -2,6 +2,11 @@\n 2\n 3\n 4\n+a\n+b\n+c\n+d\n+e\n 5\n 6\n 7\n"
	if got.String() != want {
		t.Fatalf("got:\n%swant:\n%s", &got, want)
	}
}

// Applying the diff to the old text must give the new text.
func TestDiffLines_RoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	random := func() []string {
		lines := make([]string, 1+rng.Intn(40))
		for i := range lines {
			lines[i] = string(rune('a' + rng.Intn(4)))
		}
		return lines
	}
	for range 5000 {
		a, b := random(), random()
		if rng.Intn(2) == 0 {
			at := rng.Intn(len(a))
			b = append(append(append([]string{}, a[:at]...), "new"), a[at:]...)
		}
		var diff bytes.Buffer
		diffLines(&diff, []byte(strings.Join(a, "\n")), []byte(strings.Join(b, "\n")))

		var got []string
		next := 0
		for _, line := range strings.Split(strings.TrimSuffix(diff.String(), "\n"), "\n") {
			if line == "" {
				continue
			}
			switch line[0] {
			case '@':
				var oldStart, oldCount, newStart, newCount int
				fmt.Sscanf(line, "@@ -%d,%d +%d,%d @@", &oldStart, &oldCount, &newStart, &newCount)
				got = append(got, a[next:oldStart-1]...)
				next = oldStart - 1
			case '+':
				got = append(got, line[1:])
			default:
				if a[next] != line[1:] {
					t.Fatalf("diff does not match the old text:\n%s", &diff)
				}
				if line[0] == ' ' {
					got = append(got, line[1:])
				}
				next++
			}
		}
		got = append(got, a[next:]...)
		if strings.Join(got, "\n") != strings.Join(b, "\n") {
			t.Fatalf("a=%v b=%v diff:\n%s", a, b, &diff)
		}
	}
}
