package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/Amritheshmt22/log-analyzer-go/analyzer"
)

func main() {
	top := flag.Int("top", 5, "how many top paths and IPs to show")
	flag.Parse()

	var in io.Reader = os.Stdin
	if flag.NArg() > 0 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}
	s, err := analyzer.Analyze(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("lines: %d (unreadable: %d)\n", s.Lines, s.Bad)
	fmt.Printf("bytes sent: %d\n", s.Bytes)
	fmt.Printf("5xx error rate: %.1f%%\n", s.ErrorRate()*100)

	codes := make([]int, 0, len(s.ByStatus))
	for c := range s.ByStatus {
		codes = append(codes, c)
	}
	sort.Ints(codes)
	fmt.Println("\nstatus codes:")
	for _, c := range codes {
		fmt.Printf("  %d  %d\n", c, s.ByStatus[c])
	}
	fmt.Println("\ntop paths:")
	for _, c := range analyzer.Top(s.ByPath, *top) {
		fmt.Printf("  %-20s %d\n", c.Name, c.Count)
	}
	fmt.Println("\ntop IPs:")
	for _, c := range analyzer.Top(s.ByIP, *top) {
		fmt.Printf("  %-20s %d\n", c.Name, c.Count)
	}
}
