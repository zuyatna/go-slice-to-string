package main

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
)

func main() {
	println(intsToCSV([]int{1, 2, 3, 4, 5}))
	println(intsToCSV([]int{}))
	println(intsToCSV([]int{42}))
	
	println("---")

	s, err := stringsToCSV([]string{"apple", "1", "cherry"})
	if err != nil {
		panic(err)
	}
	println(s)

	s, err = stringsToCSV([]string{"hello, world", "foo\nbar", `she said "hi"`})
	if err != nil {
		panic(err)
	}
	println(s)
}

func intsToCSV(value []int) string {
	if len(value) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(value) * 3)
	for i, v := range value {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(v))
	}
	return b.String()
}

func stringsToCSV(value []string) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(value); err != nil {
		return "", err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}
