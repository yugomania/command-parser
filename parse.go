package main

import (
	"strings"
)

func parseLine(line string) string {
	word := strings.Split(line, "=")
	key := strings.TrimSpace(word[0])
	value := strings.TrimSpace(word[1])

	capitalizedkey := strings.ToUpper(key[:1]) + key[1:]

	return capitalizedkey + ":" + value

}
