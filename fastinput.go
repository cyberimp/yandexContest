package main

import (
	"bufio"
	"os"
	"strconv"
)

type conIO struct {
	s *bufio.Scanner
}

func openStdin() conIO {
	scanner := bufio.NewScanner(os.Stdin)
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 1024*1024)
	scanner.Split(bufio.ScanWords)
	return conIO{scanner}
}

func (s *conIO) readInt() int {
	s.s.Scan()
	result, err := strconv.Atoi(s.s.Text())
	if err != nil {
		panic(err)
	}
	return result
}

func (s *conIO) readString() string {
	s.s.Scan()
	return s.s.Text()
}
