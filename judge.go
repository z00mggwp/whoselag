package main

import (
	"math"
	"sort"
)

// lost marks a ping without an answer.
const lost = -1

// spike is how many milliseconds above its usual time a ping has to be to be felt.
const spike = 30

// Stats describes the pings to one place.
type Stats struct {
	Count  int     `json:"count"`
	Lost   int     `json:"lost"`
	Spikes int     `json:"spikes"`
	Median float64 `json:"median_ms"`
	Worst  float64 `json:"worst_ms"`
}

func (s Stats) bad() float64 {
	if s.Count == 0 {
		return 0
	}
	return float64(s.Lost+s.Spikes) / float64(s.Count)
}

func (s Stats) answers() bool { return s.Count > s.Lost }

func measure(times []float64) Stats {
	s := Stats{Count: len(times)}
	var good []float64
	for _, t := range times {
		if t == lost {
			s.Lost++
		} else {
			good = append(good, t)
		}
	}
	if len(good) == 0 {
		return s
	}
	sort.Float64s(good)
	s.Median = good[len(good)/2]
	s.Worst = good[len(good)-1]
	for _, t := range good {
		if t > s.Median+spike {
			s.Spikes++
		}
	}
	return s
}

// Blame is the part of the way where the trouble begins.
type Blame string

const (
	Fine      Blame = "fine"
	Home      Blame = "home"      // between this computer and the router
	Line      Blame = "line"      // router, modem, cable, first station of the provider
	Beyond    Blame = "beyond"    // further away than that
	Outside   Blame = "outside"   // line or beyond, the provider does not answer pings
	Unknown   Blame = "unknown"   // the router does not answer pings
	NoRouter  Blame = "no-router" // nothing answers
	NoAnswer  Blame = "no-answer" // the router answers, nothing behind it does
	SlowHome  Blame = "slow-home" // no trouble that comes and goes, but always slow
	SlowLine  Blame = "slow-line"
	SlowFar   Blame = "slow-far"
	TooLittle Blame = "too-little"
)

// judge compares how often each place was in trouble.
//
// Every ping to the internet passes the router and the provider. So trouble at
// home shows in all three places, trouble on the line in the last two. Only what
// a place adds to the one before is its own. A router that is slow to answer
// while the internet is fine is no trouble: it has better things to do.
func judge(router, provider, internet Stats) Blame {
	if internet.Count < 10 {
		return TooLittle
	}
	if !internet.answers() {
		if router.answers() {
			return NoAnswer
		}
		return NoRouter
	}
	total := internet.bad()
	if internet.Lost+internet.Spikes < 2 || total < 0.01 {
		return slow(router, provider, internet)
	}
	if !router.answers() {
		return Unknown
	}
	home := math.Min(router.bad(), total)
	if !provider.answers() {
		if home >= total-home {
			return Home
		}
		return Outside
	}
	line := math.Max(0, math.Min(provider.bad(), total)-home)
	beyond := math.Max(0, total-home-line)
	switch {
	case home >= line && home >= beyond:
		return Home
	case line >= beyond:
		return Line
	default:
		return Beyond
	}
}

func slow(router, provider, internet Stats) Blame {
	switch {
	case router.answers() && router.Median > 25 && internet.Median > 25:
		return SlowHome
	case provider.answers() && provider.Median-router.Median > 60 && internet.Median > 60:
		return SlowLine
	case internet.Median > 120:
		return SlowFar
	}
	return Fine
}
