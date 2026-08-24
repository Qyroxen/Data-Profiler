package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: data-profiler <data-file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	cols := map[int][]string{}
	rown := 0
	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), ",")
		for i, p := range parts {
			cols[i] = append(cols[i], strings.TrimSpace(p))
		}
		rown++
	}
	fmt.Println("Data Profiler")
	fmt.Println("=============")
	fmt.Printf("Rows: %d\n", len(cols[0]))
	fmt.Printf("Columns: %d\n\n", len(cols))
	for i, vals := range cols {
		numCount := 0
		for _, v := range vals {
			if _, err := strconv.ParseFloat(v, 64); err == nil {
				numCount++
			}
		}
		dtype := "string"
		if float64(numCount) > float64(len(vals))*0.8 {
			dtype = "numeric"
		}
		fmt.Printf("  Col %d: %s (unique: %d, type: %s)\n", i, vals[0], len(vals), dtype)
	}
}