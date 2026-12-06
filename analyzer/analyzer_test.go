package analyzer

import (
	"strings"
	"testing"
)

const sample = `1.1.1.1 - - [10/Oct/2026:13:55:36 +0000] "GET /index.html?x=1 HTTP/1.1" 200 1500
1.1.1.1 - - [10/Oct/2026:13:56:00 +0000] "GET /about HTTP/1.1" 404 -
2.2.2.2 - - [10/Oct/2026:14:01:10 +0000] "POST /api/login HTTP/1.1" 500 120
this line is garbage
2.2.2.2 - - [10/Oct/2026:14:02:10 +0000] "GET /index.html HTTP/1.1" 200 2500
`

func TestParseLine(t *testing.T) {
	e, err := ParseLine(`9.9.9.9 - - [10/Oct/2026:13:55:36 +0000] "GET /a/b?q=1 HTTP/1.1" 200 42`)
	if err != nil {
		t.Fatal(err)
	}
	if e.IP != "9.9.9.9" || e.Method != "GET" || e.Path != "/a/b" || e.Status != 200 || e.Bytes != 42 {
		t.Fatalf("unexpected entry: %+v", e)
	}
	if e.Time.Hour() != 13 {
		t.Fatalf("bad hour %d", e.Time.Hour())
	}
}

func TestParseLineDashBytes(t *testing.T) {
	e, err := ParseLine(`1.1.1.1 - - [10/Oct/2026:13:55:36 +0000] "GET / HTTP/1.1" 304 -`)
	if err != nil || e.Bytes != 0 {
		t.Fatalf("got %+v, %v", e, err)
	}
}

func TestParseLineErrors(t *testing.T) {
	for _, bad := range []string{"", "garbage", `1.1.1.1 - - [not a time] "GET / HTTP/1.1" 200 1`} {
		if _, err := ParseLine(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestAnalyze(t *testing.T) {
	s, err := Analyze(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if s.Lines != 5 || s.Bad != 1 {
		t.Fatalf("lines=%d bad=%d", s.Lines, s.Bad)
	}
	if s.Bytes != 4120 {
		t.Fatalf("bytes=%d", s.Bytes)
	}
	if s.ByStatus[200] != 2 || s.ByStatus[404] != 1 || s.ByStatus[500] != 1 {
		t.Fatalf("status map %v", s.ByStatus)
	}
	if s.ByHour[13] != 2 || s.ByHour[14] != 2 {
		t.Fatalf("hours %v", s.ByHour)
	}
	if got := s.ErrorRate(); got != 0.25 {
		t.Fatalf("error rate %v", got)
	}
}

func TestTop(t *testing.T) {
	top := Top(map[string]int{"a": 1, "b": 3, "c": 3, "d": 2}, 3)
	want := []string{"b", "c", "d"}
	for i, w := range want {
		if top[i].Name != w {
			t.Fatalf("position %d: got %s want %s", i, top[i].Name, w)
		}
	}
}

func TestErrorRateEmpty(t *testing.T) {
	s, _ := Analyze(strings.NewReader(""))
	if s.ErrorRate() != 0 {
		t.Fatal("expected 0")
	}
}
