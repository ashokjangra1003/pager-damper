package main

import (
	"fmt"
)

type Change struct {
	Index   int  `json:"index"`
	Healthy bool `json:"healthy"`
}

type Input struct {
	Healthy []bool `json:"healthy"`
	Fail    int    `json:"fail"`
	Recover int    `json:"recover"`
}

// Transitions suppresses one-off failures and announce only confirmed service state changes.
func Transitions(in Input) ([]Change, error) {
	var zero []Change
	if in.Fail < 1 || in.Recover < 1 {
		return zero, fmt.Errorf("positive thresholds required")
	}
	up := true
	run := 0
	changes := []Change{}
	for i, ok := range in.Healthy {
		if ok == up {
			run = 0
			continue
		}
		run++
		target := in.Fail
		if ok {
			target = in.Recover
		}
		if run >= target {
			up = ok
			run = 0
			changes = append(changes, Change{i, up})
		}
	}
	return changes, nil
}
