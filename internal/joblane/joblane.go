// Package joblane is the loop every queue of file jobs shares (ADR 0057,
// 0059): fill the queue now and then, wait for workers to dial in, then run
// jobs in as many loops as there are machines that may work at once.
package joblane

import (
	"context"
	"sync"
	"time"
)

const (
	idle = 15 * time.Second
	// StartDelay lets workers dial in before the first claim, so the server
	// does not read files its workers would have taken.
	StartDelay = time.Minute
	fillEvery  = 5 * time.Minute
)

// Lane is one queue.
type Lane struct {
	// Fill adds jobs for new titles. It runs at start and every five minutes.
	Fill func(ctx context.Context)
	// Next runs one job. It returns false when there was nothing to do or no
	// machine took the file.
	Next func(ctx context.Context) bool
	// Delay overrides StartDelay; tests set it short.
	Delay time.Duration
}

// Run works until ctx ends.
func (l Lane) Run(ctx context.Context, loops int) {
	go l.fill(ctx)
	delay := l.Delay
	if delay == 0 {
		delay = StartDelay
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(delay):
	}
	var wg sync.WaitGroup
	for range max(loops, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				if l.Next(ctx) {
					continue
				}
				select {
				case <-ctx.Done():
				case <-time.After(idle):
				}
			}
		}()
	}
	wg.Wait()
}

func (l Lane) fill(ctx context.Context) {
	tick := time.NewTicker(fillEvery)
	defer tick.Stop()
	for {
		l.Fill(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
