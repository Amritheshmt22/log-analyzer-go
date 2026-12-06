package analyzer

import (
	"bufio"
	"io"
	"sort"
)

// Stats holds the totals for a whole log.
type Stats struct {
	Lines     int
	Bad       int
	Bytes     int64
	ByStatus  map[int]int
	ByPath    map[string]int
	ByIP      map[string]int
	ByMethod  map[string]int
	ByHour    map[int]int
	Errors5xx int
}

// Count is a name with a number, used for top lists.
type Count struct {
	Name  string
	Count int
}

// Analyze reads every line from r and collects statistics.
// Bad lines are counted and skipped, never fatal.
func Analyze(r io.Reader) (*Stats, error) {
	s := &Stats{
		ByStatus: map[int]int{}, ByPath: map[string]int{}, ByIP: map[string]int{},
		ByMethod: map[string]int{}, ByHour: map[int]int{},
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		if len(sc.Bytes()) == 0 {
			continue
		}
		s.Lines++
		e, err := ParseLine(sc.Text())
		if err != nil {
			s.Bad++
			continue
		}
		s.Bytes += e.Bytes
		s.ByStatus[e.Status]++
		s.ByPath[e.Path]++
		s.ByIP[e.IP]++
		s.ByMethod[e.Method]++
		s.ByHour[e.Time.Hour()]++
		if e.Status >= 500 {
			s.Errors5xx++
		}
	}
	return s, sc.Err()
}

// Top returns the n biggest entries of a map, ties broken by name.
func Top(m map[string]int, n int) []Count {
	out := make([]Count, 0, len(m))
	for k, v := range m {
		out = append(out, Count{k, v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// ErrorRate is the share of requests that returned 5xx, from 0 to 1.
func (s *Stats) ErrorRate() float64 {
	good := s.Lines - s.Bad
	if good == 0 {
		return 0
	}
	return float64(s.Errors5xx) / float64(good)
}
