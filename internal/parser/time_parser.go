package parser

import "time"

func Parse(input string) int64 {
	return time.Now().Add(time.Hour).Unix()
}