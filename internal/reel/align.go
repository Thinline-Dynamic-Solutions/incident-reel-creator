package reel

import (
	"math"
	"strings"
	"unicode"
)

// align times the cleaned-up caption text with Whisper's word timings. Words that
// match keep Whisper's times; the rest are spread over the gaps between them, and
// with no Whisper words at all the caption is spread over the whole clip.
func align(text string, heard []Word, clipLen float64) []Word {
	shown := strings.Fields(text)
	out := make([]Word, len(shown))
	for i, s := range shown {
		out[i].Text = s
	}
	if len(shown) == 0 {
		return out
	}

	a := make([]string, len(shown))
	for i, s := range shown {
		a[i] = norm(s)
	}
	b := make([]string, len(heard))
	for i, h := range heard {
		b[i] = norm(h.Text)
	}
	// Longest common subsequence of the normalized words.
	dp := make([][]int, len(a)+1)
	for i := range dp {
		dp[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] != "" && a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else {
				dp[i][j] = max(dp[i+1][j], dp[i][j+1])
			}
		}
	}
	timed := make([]bool, len(a))
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] != "" && a[i] == b[j]:
			out[i].Start, out[i].End, timed[i] = heard[j].Start, heard[j].End, true
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			i++
		default:
			j++
		}
	}

	start, end := 0.0, clipLen
	if len(heard) > 0 {
		start, end = heard[0].Start, math.Max(heard[len(heard)-1].End, heard[0].Start+0.1)
	}
	for i := 0; i < len(out); {
		if timed[i] {
			i++
			continue
		}
		j := i
		for j < len(out) && !timed[j] {
			j++
		}
		from, to := start, end
		if i > 0 {
			from = out[i-1].End
		}
		if j < len(out) {
			to = out[j].Start
		}
		if to < from {
			to = from
		}
		step := (to - from) / float64(j-i)
		for k := i; k < j; k++ {
			out[k].Start = from + step*float64(k-i)
			out[k].End = from + step*float64(k-i+1)
		}
		i = j
	}
	for i := range out {
		out[i].Start = math.Round(out[i].Start*100) / 100
		out[i].End = math.Round(out[i].End*100) / 100
	}
	return out
}

func norm(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
