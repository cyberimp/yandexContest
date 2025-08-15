package main

import (
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type testCase struct {
	name string
}

func runTest(tt testCase, taskFunc func()) func(t *testing.T) {
	return func(t *testing.T) {
		taskName := strings.Split(runtime.FuncForPC(reflect.ValueOf(taskFunc).Pointer()).Name(), ".")[1]
		in, out := os.Stdin, os.Stdout

		defer func(in, out *os.File) {
			os.Stdin, os.Stdout = in, out
		}(in, out)

		os.Stdout, _ = os.Create("output.txt")
		os.Stdin, _ = os.Open(filepath.Join("examples", taskName, "input_"+tt.name+".txt"))

		taskFunc()

		byteOut, _ := os.ReadFile("output.txt")
		gotOut := strings.TrimSpace(string(byteOut))

		wantByteOut, _ := os.ReadFile(filepath.Join("examples", taskName, "output_"+tt.name+".txt"))
		wantOut := strings.TrimSpace(string(wantByteOut))

		assert.Equalf(t, wantOut, gotOut, "failed, see diff")
	}
}
