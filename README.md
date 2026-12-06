# log-analyzer-go

A command line tool written in Go that reads a web server access log and prints a short report: how many requests, which status codes, the busiest pages and IPs, and the share of server errors. Standard library only.

## What it does

- Reads logs in Common Log Format (the default for Apache and Nginx)
- Counts requests, bytes sent, status codes, methods and requests per hour
- Shows the top paths and top IP addresses (`-top N`)
- Reports the 5xx error rate
- Skips lines it cannot read and tells you how many there were

## How it works

1. `ParseLine` uses one regular expression to split a line into IP, time, method, path, status and bytes. Query strings (`?page=2`) are removed so the same page counts once.
2. `Analyze` reads the input line by line with a `bufio.Scanner`, so large files do not need to fit in memory. Bad lines are counted, never fatal.
3. `Top` sorts a map by count (ties by name) to build the top lists.
4. `cmd/loganalyzer/main.go` prints the report.

## Key files

| File | Purpose |
| --- | --- |
| `analyzer/parse.go` | parse one log line |
| `analyzer/stats.go` | collect statistics, top lists, error rate |
| `analyzer/analyzer_test.go` | 6 tests |
| `cmd/loganalyzer/main.go` | command line tool |
| `testdata/access.log` | small sample log |

## How to run

```bash
go test ./...
go run ./cmd/loganalyzer -top 3 testdata/access.log
cat testdata/access.log | go run ./cmd/loganalyzer
```

Sample output:

```
lines: 9 (unreadable: 1)
bytes sent: 48680
5xx error rate: 12.5%

status codes:
  200  5
  304  1
  404  1
  500  1
```

## What I learned

- Streaming with `bufio.Scanner` keeps memory use low for big files.
- Maps have random order in Go, so sort before printing to get stable output.
- Treating bad input as data to count, not a crash, makes tools friendlier.

## AI assistance

This project was planned, written and tested with an AI assistant working on behalf of the repository owner. The code was run with `go vet` and `go test` before upload (6 passing tests and a live run).
