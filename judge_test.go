package main

import (
	"math/rand"
	"strings"
	"testing"
)

// pings makes n answers of about ms, of which the share bad is lost.
func pings(r *rand.Rand, n int, ms, bad float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = ms + r.Float64()*4
		if r.Float64() < bad {
			out[i] = lost
			if i%2 == 0 {
				out[i] = ms + 200
			}
		}
	}
	return out
}

func TestJudge(t *testing.T) {
	cases := []struct {
		name                       string
		router, provider, internet float64
		ms                         [3]float64
		want                       Blame
	}{
		{"all fine", 0, 0, 0, [3]float64{2, 9, 20}, Fine},
		{"bad Wi-Fi", .2, .2, .2, [3]float64{2, 9, 20}, Home},
		{"bad cable of the provider", 0, .2, .2, [3]float64{2, 9, 20}, Line},
		{"far away", 0, 0, .2, [3]float64{2, 9, 20}, Beyond},
		{"router that is slow to answer", .5, 0, 0, [3]float64{2, 9, 20}, Fine},
		{"provider that is slow to answer", 0, .5, 0, [3]float64{2, 9, 20}, Fine},
		{"provider that never answers", 0, 1, .2, [3]float64{2, 9, 20}, Outside},
		{"router that never answers", 1, .2, .2, [3]float64{2, 9, 20}, Unknown},
		{"always slow at home", 0, 0, 0, [3]float64{60, 65, 80}, SlowHome},
		{"always slow line", 0, 0, 0, [3]float64{2, 90, 100}, SlowLine},
		{"other side of the world", 0, 0, 0, [3]float64{2, 9, 210}, SlowFar},
	}
	for _, c := range cases {
		for seed := int64(0); seed < 50; seed++ {
			r := rand.New(rand.NewSource(seed))
			list := func(i int, bad float64) Stats {
				if bad == 1 {
					return Stats{Count: 120, Lost: 120}
				}
				return measure(pings(r, 120, c.ms[i], bad))
			}
			if got := judge(list(0, c.router), list(1, c.provider), list(2, c.internet)); got != c.want {
				t.Errorf("%s, seed %d: %s, want %s", c.name, seed, got, c.want)
			}
		}
	}
	dead, alive := Stats{Count: 60, Lost: 60}, Stats{Count: 60, Median: 2}
	if got := judge(alive, dead, dead); got != NoAnswer {
		t.Error(got)
	}
	if got := judge(dead, dead, dead); got != NoRouter {
		t.Error(got)
	}
	if got := judge(alive, alive, Stats{Count: 3}); got != TooLittle {
		t.Error(got)
	}
}

func TestMeasure(t *testing.T) {
	s := measure([]float64{10, 11, lost, 12, 90, 10})
	if s != (Stats{Count: 6, Lost: 1, Spikes: 1, Median: 11, Worst: 90}) {
		t.Error(s)
	}
	if s := measure(nil); s != (Stats{}) {
		t.Error(s)
	}
}

func TestWords(t *testing.T) {
	for _, lang := range []string{"en", "tr"} {
		for _, b := range []Blame{Fine, Home, Line, Beyond, Outside, Unknown, NoRouter, NoAnswer, SlowHome, SlowLine, SlowFar, TooLittle} {
			for _, wifi := range []string{"wifi", "cable", ""} {
				if v := words[lang].verdict(b, wifi); len(v) < 2 || strings.TrimSpace(v[0]) == "" {
					t.Errorf("%s %s %s: %q", lang, b, wifi, v)
				}
			}
		}
	}
}

func TestStrip(t *testing.T) {
	if got := strip([]float64{1, 1, 20, 60, 300, lost}, 10); got != "▁▁▂▄█x    " {
		t.Errorf("%q", got)
	}
	if got := strip([]float64{lost, 1, 1}, 2); got != "▁▁" {
		t.Errorf("%q", got)
	}
}
