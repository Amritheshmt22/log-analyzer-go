// Package analyzer reads web server access logs (Common Log Format)
// and produces simple statistics.
package analyzer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Entry is one parsed log line.
type Entry struct {
	IP     string
	Time   time.Time
	Method string
	Path   string
	Status int
	Bytes  int64
}

var lineRe = regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "(\S+) (\S+)[^"]*" (\d{3}) (\d+|-)`)

// ParseLine parses one Common Log Format line.
func ParseLine(line string) (Entry, error) {
	m := lineRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return Entry{}, fmt.Errorf("line does not match log format")
	}
	t, err := time.Parse("02/Jan/2006:15:04:05 -0700", m[2])
	if err != nil {
		return Entry{}, fmt.Errorf("bad time %q", m[2])
	}
	status, _ := strconv.Atoi(m[5])
	var size int64
	if m[6] != "-" {
		size, _ = strconv.ParseInt(m[6], 10, 64)
	}
	path := m[4]
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	return Entry{IP: m[1], Time: t, Method: m[3], Path: path, Status: status, Bytes: size}, nil
}
