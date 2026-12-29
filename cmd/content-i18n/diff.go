package main

import (
	"fmt"
	"io"
	"strings"
)

const diffContext = 3

type diffLine struct {
	kind byte // ' ', '-' or '+'
	text string
}

// diffLines writes a unified diff of a and b.
func diffLines(w io.Writer, a, b []byte) {
	lines := compareLines(splitLines(a), splitLines(b))
	for i := 0; i < len(lines); i++ {
		if lines[i].kind == ' ' {
			continue
		}
		// Changes whose context would touch share a hunk.
		last := i
		for j := i; j < len(lines) && j <= last+2*diffContext+1; j++ {
			if lines[j].kind != ' ' {
				last = j
			}
		}
		start, end := max(0, i-diffContext), min(len(lines), last+diffContext+1)
		printHunk(w, lines[:start], lines[start:end])
		i = last
	}
}

func splitLines(text []byte) []string {
	return strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
}

// compareLines aligns a and b on their longest common subsequence.
func compareLines(a, b []string) []diffLine {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}

	var out []diffLine
	for _, line := range a[:prefix] {
		out = append(out, diffLine{' ', line})
	}

	x, y := a[prefix:len(a)-suffix], b[prefix:len(b)-suffix]
	// common[i][j] is the length of the longest common subsequence of x[i:] and y[j:].
	common := make([][]int32, len(x)+1)
	for i := range common {
		common[i] = make([]int32, len(y)+1)
	}
	for i := len(x) - 1; i >= 0; i-- {
		for j := len(y) - 1; j >= 0; j-- {
			if x[i] == y[j] {
				common[i][j] = common[i+1][j+1] + 1
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}
	for i, j := 0, 0; i < len(x) || j < len(y); {
		switch {
		case i < len(x) && j < len(y) && x[i] == y[j]:
			out = append(out, diffLine{' ', x[i]})
			i, j = i+1, j+1
		case j == len(y) || i < len(x) && common[i+1][j] >= common[i][j+1]:
			out = append(out, diffLine{'-', x[i]})
			i++
		default:
			out = append(out, diffLine{'+', y[j]})
			j++
		}
	}

	for _, line := range a[len(a)-suffix:] {
		out = append(out, diffLine{' ', line})
	}
	return out
}

func printHunk(w io.Writer, before, hunk []diffLine) {
	count := func(lines []diffLine, skip byte) (n int) {
		for _, l := range lines {
			if l.kind != skip {
				n++
			}
		}
		return n
	}
	fmt.Fprintf(w, "@@ -%d,%d +%d,%d @@\n",
		count(before, '+')+1, count(hunk, '+'), count(before, '-')+1, count(hunk, '-'))
	for _, l := range hunk {
		fmt.Fprintf(w, "%c%s\n", l.kind, l.text)
	}
}
