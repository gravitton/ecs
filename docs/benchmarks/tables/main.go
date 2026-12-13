// Command tables writes the table of the results of the benchmarks, the median of the runs read
// from the standard input, into the README of the benchmarks and the README of the package,
// between their benchmarks markers.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	startMarker = "<!-- benchmarks -->"
	endMarker   = "<!-- /benchmarks -->"
	gravitton   = "gravitton/ecs"
	ark         = "mlange-42/ark"
)

func main() {
	results, err := parseResults(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	var table strings.Builder
	results.writeTable(&table)

	for _, path := range pages() {
		if err := write(path, table.String()); err != nil {
			log.Fatal(err)
		}
	}
}

// pages returns the paths of the READMEs the table is written into.
func pages() []string {
	return []string{"README.md", "../../README.md"}
}

// write replaces what lies between the markers of the page with the table.
func write(path, table string) error {
	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	before, rest, found := strings.Cut(string(text), startMarker)
	if !found {
		return fmt.Errorf("tables: %s has no %s", path, startMarker)
	}
	_, after, found := strings.Cut(rest, endMarker)
	if !found {
		return fmt.Errorf("tables: %s has no %s", path, endMarker)
	}

	return os.WriteFile(path, []byte(before+startMarker+"\n\n"+table+"\n"+endMarker+after), 0o644)
}

// row is a row of the table: a benchmark and the form of each library it compares, empty for the
// plain one.
type row struct {
	benchmark string
	form      string
	arkForm   string
}

// rows returns the rows of the table, in the order of the benchmarks, each at every size.
func rows() []row {
	return []row{
		{"Get", "", ""},
		{"Get", "world", ""},
		{"Set", "", ""},
		{"Set", "world", ""},
		{"Query", "", ""},
		{"Query", "columns", "columns"},
		{"QueryFragmented", "", ""},
		{"QueryFragmented", "columns", "columns"},
		{"NewDelete", "", ""},
		{"NewDelete", "batch", "batch"},
		{"AddRemove", "", ""},
		{"AddRemove", "batch", "batch"},
		{"AddRemove", "world", ""},
		{"AddRemove2", "", ""},
		{"AddRemove2", "batch", "batch"},
		{"DeleteInQuery", "", ""},
		{"DeleteInQuery", "collected", ""},
	}
}

// sizes returns the numbers of entities of the worlds measured.
func sizes() []int {
	return []int{1000, 100000}
}

// label returns the name of the row in the table.
func (r row) label() string {
	if r.form == "" {
		return r.benchmark
	}

	return r.benchmark + ", " + r.form
}

// key returns the name of the benchmark of the library in the form, at the size, as go test
// prints it without the suffix of the processors.
func (r row) key(library, form string, size int) string {
	if form != "" {
		library += "_" + form
	}

	return r.benchmark + "/" + library + "/" + strconv.Itoa(size)
}

// results is the times of the runs of each benchmark, in nanoseconds, by its name.
type results map[string][]float64

// parseResults reads the output of go test -bench.
func parseResults(input io.Reader) (results, error) {
	r := results{}
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 || !strings.HasPrefix(fields[0], "Benchmark") || fields[3] != "ns/op" {
			continue
		}

		name := strings.TrimPrefix(fields[0], "Benchmark")
		if dash := strings.LastIndex(name, "-"); dash >= 0 {
			name = name[:dash]
		}
		value, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			return nil, fmt.Errorf("tables: %s: %w", fields[0], err)
		}
		r[name] = append(r[name], value)
	}

	return r, scanner.Err()
}

// median returns the median time of the benchmark, and false where it has no runs.
func (r results) median(name string) (float64, bool) {
	times := slices.Sorted(slices.Values(r[name]))
	if len(times) == 0 {
		return 0, false
	}

	middle := len(times) / 2
	if len(times)%2 == 1 {
		return times[middle], true
	}

	return (times[middle-1] + times[middle]) / 2, true
}

// writeTable writes the table of every row at every size, the fastest time of each in bold.
func (r results) writeTable(w io.Writer) {
	fmt.Fprintln(w, "| Benchmark                | Entities | gravitton/ecs | vs fastest | mlange-42/ark |")
	fmt.Fprintln(w, "|--------------------------|---------:|--------------:|-----------:|--------------:|")
	for _, benchmark := range benchmarksOf(rows()) {
		for _, size := range sizes() {
			for _, row := range rows() {
				if row.benchmark == benchmark {
					r.writeRow(w, row, size)
				}
			}
		}
	}
}

// writeRow writes the row at the size, the time an entity of each library, and nothing where either
// library has no runs of it, so the output of some of the benchmarks writes their rows alone.
func (r results) writeRow(w io.Writer, row row, size int) {
	own, found := r.median(row.key(gravitton, row.form, size))
	if !found {
		return
	}
	other, found := r.median(row.key(ark, row.arkForm, size))
	if !found {
		return
	}

	ownTime, otherTime := perEntity(own, size), perEntity(other, size)
	if own <= other {
		ownTime = "**" + ownTime + "**"
	} else {
		otherTime = "**" + otherTime + "**"
	}

	fmt.Fprintf(w, "| %-24s | %8s | %13s | %10s | %13s |\n", row.label(), entities(size), ownTime, difference(own, other), otherTime)
}

// benchmarksOf returns the benchmarks of the rows, each once, in the order of the rows.
func benchmarksOf(rows []row) []string {
	var benchmarks []string
	for _, row := range rows {
		if !slices.Contains(benchmarks, row.benchmark) {
			benchmarks = append(benchmarks, row.benchmark)
		}
	}

	return benchmarks
}

// perEntity returns the time of the whole work divided by the entities, in nanoseconds, with two
// decimals below ten.
func perEntity(nanoseconds float64, size int) string {
	each := nanoseconds / float64(size)
	if each < 10 {
		return fmt.Sprintf("%.2f ns", each)
	}

	return fmt.Sprintf("%.1f ns", each)
}

// difference returns how much longer the own time is than the other, in percent, signed.
func difference(own, other float64) string {
	percent := fmt.Sprintf("%+.0f%%", (own/other-1)*100)
	if percent == "+0%" || percent == "-0%" {
		return "±0%"
	}

	return percent
}

// entities returns the number of entities with a comma between the thousands.
func entities(size int) string {
	digits := strconv.Itoa(size)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}

	return digits
}
