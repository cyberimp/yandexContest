package main

import "testing"

func Test_taskB(t *testing.T) {
	tests := []testCase{
		{"aDaDa"},
		{"long"},
	}
	for _, tt := range tests {
		t.Run(tt.name, runTest(tt, taskB))
	}
}
