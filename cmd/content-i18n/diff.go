package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

const diffContext = 3

type diffLine struct {
	kind byte // ' ', '-' or '+'
	text string
}

// diffLines compares a and b line by line at the same position. It does not
// search for moved lines.
func diffLines(w io.Writer, a, b []byte) {
	linesA := strings.Split(strings.TrimSuffix(string(a), "\n"), "\n")
	linesB := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")

	var lines []diffLine
	for i, j := 0, 0; i < len(linesA) || j < len(linesB); {
		if i < len(linesA) && j < len(linesB) && linesA[i] == linesB[j] {
			lines = append(lines, diffLine{' ', linesA[i]})
			i, j = i+1, j+1
			continue
		}
		if j < len(linesB) {
			lines = append(lines, diffLine{'+', linesB[j]})
			j++
		}
		if i < len(linesA) {
			lines = append(lines, diffLine{'-', linesA[i]})
			i++
		}
	}

	changed := func(l diffLine) bool { return l.kind != ' ' }
	for i := 0; i < len(lines); i++ {
		if !changed(lines[i]) {
			continue
		}
		start, end := max(0, i-diffContext), len(lines)
		for j := i + 1; j < len(lines); j++ {
			after := lines[j+1 : min(j+1+diffContext, len(lines))]
			if !changed(lines[j]) && j-i >= 2*diffContext && !slices.ContainsFunc(after, changed) {
				// A closed hunk keeps only its first lines after the context.
				end = i + diffContext
				i = j
				break
			}
		}
		if end == len(lines) {
			i = end
		}
		printHunk(w, lines[:start], lines[start:end])
	}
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
