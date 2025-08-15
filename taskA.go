package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func taskA() {
	reader := bufio.NewReader(os.Stdin)
	w, _ := reader.ReadString('\n')

	maxLen, curLen := 0, 0
	for _, r := range w {
		if r >= 'a' && r <= 'z' {
			curLen++
			if curLen > maxLen {
				maxLen = curLen
			}
		} else {
			curLen = 0
		}
	}

	maxLen *= 3

	output := strings.Builder{}
	curLine := strings.Builder{}
	curWord := strings.Builder{}
	endWord := false
	for _, r := range w {
		if r >= 'a' && r <= 'z' {
			if endWord {
				if curLine.Len()+curWord.Len() < maxLen {
					if curLine.Len() > 0 {
						curLine.WriteRune(' ')
					}
					curLine.WriteString(curWord.String())
				} else {
					output.WriteString(curLine.String() + "\n")
					curLine.Reset()
					curLine.WriteString(curWord.String())
				}
				curWord.Reset()
				endWord = false
			}
			curWord.WriteRune(r)
		}
		if r == ',' {
			curWord.WriteRune(r)
		}

		if r == ',' || r == ' ' {
			endWord = true
		}
	}

	if curWord.Len() > 0 {
		if curLine.Len()+curWord.Len() < maxLen {
			curLine.WriteRune(' ')
			curLine.WriteString(curWord.String())
			curWord.Reset()
		}
		output.WriteString(curLine.String() + "\n")
		if curWord.Len() > 0 {
			output.WriteString(curWord.String() + "\n")
		}
	}

	fmt.Print(output.String())
}
