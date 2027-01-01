package main

import (
	"testing"
	"time"
)

func TestTurnAfterGrowth(t *testing.T) {
	original := []Segment{{Dir: 1}}
	grown := append(original, Segment{Dir: 1})
	turns := make(chan int)
	tick := make(chan time.Time)
	done := make(chan bool)
	go func() {
		done <- waitForMove(grown, turns, tick)
	}()
	turns <- 0
	turns <- 3 // Can't reverse the previous move before the next tick.
	tick <- time.Now()
	if !<-done || grown[0].Dir != 0 || original[0].Dir != 1 {
		t.Fatal("turn should affect only the current snake")
	}
	close(turns)
	if waitForMove(grown, turns, tick) {
		t.Fatal("movement should stop when input closes")
	}
}
