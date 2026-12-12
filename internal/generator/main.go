// Command generator writes the queries and the mappers of ecs, of one to twelve components, and
// their tests, into the directory of ecs. It runs through go generate in ecs alone, refusing to
// write anywhere else.
package main

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"os"
	"strconv"
	"strings"
	"text/template"
	"unicode/utf8"
)

const (
	// maxArity is the most components of a query or a mapper.
	maxArity = 12
	// width is the most columns of a line of a comment at the top level.
	width = 100
)

// sources is the templates of the files written, each named for its file with ".tmpl" after.
//
//go:embed *.go.tmpl
var sources embed.FS

// templates is the templates of the files written, parsed.
var templates = template.Must(template.New("").
	Funcs(template.FuncMap{"lower": strings.ToLower}).
	ParseFS(sources, "*.go.tmpl"))

// main writes every file into the working directory. It panics where it is not run through go
// generate in ecs, or where a file cannot be written.
func main() {
	if pkg := os.Getenv("GOPACKAGE"); pkg != "ecs" {
		panic(fmt.Errorf("generator: run through go generate in ecs, not in package %q", pkg))
	}

	for _, file := range files() {
		source, err := render(file)
		if err == nil {
			err = os.WriteFile(file, source, 0o644)
		}
		if err != nil {
			panic(fmt.Errorf("generator: %s: %w", file, err))
		}
	}
}

// files returns the names of the files written, in the order written.
func files() []string {
	return []string{"query.go", "query_test.go", "mapper.go", "mapper_test.go"}
}

// render returns the source of the file, formatted, its template executed with every arity, and an
// error for a file of no template.
func render(file string) ([]byte, error) {
	var source bytes.Buffer
	if err := templates.ExecuteTemplate(&source, file+".tmpl", generationOf(maxArity)); err != nil {
		return nil, err
	}

	return formatted(source.Bytes())
}

// formatted returns the source formatted, each paragraph of a comment at the top level wrapped anew
// at the width, since the names a template puts in a line set its length, and an error for a source
// that is no Go.
func formatted(source []byte) ([]byte, error) {
	source, err := format.Source(source)
	if err != nil {
		return nil, err
	}

	var lines []string
	var words paragraph
	for _, line := range strings.Split(string(source), "\n") {
		if text, ok := strings.CutPrefix(line, "// "); ok {
			words = append(words, strings.Fields(text)...)
			continue
		}

		lines = words.appendWrapped(lines)
		words = words[:0]
		lines = append(lines, line)
	}

	return []byte(strings.Join(lines, "\n")), nil
}

// generation is what the templates are executed with: the arities of one to the most components.
type generation struct {
	Arities []arity
}

// generationOf returns the generation of one to the most components.
func generationOf(most int) generation {
	g := generation{Arities: make([]arity, most)}
	for i := range g.Arities {
		g.Arities[i].Letters = make([]string, i+1)
		for j := range g.Arities[i].Letters {
			g.Arities[i].Letters[j] = string(rune('A' + j))
		}
	}

	return g
}

// Largest returns the arity of the most components.
func (g generation) Largest() arity {
	return g.Arities[len(g.Arities)-1]
}

// arity is the components of a query or a mapper of one size: their type parameters, from A.
type arity struct {
	// Letters is the type parameters, from A.
	Letters []string
}

// N returns the number of components.
func (a arity) N() string {
	return strconv.Itoa(len(a.Letters))
}

// Last returns the last type parameter.
func (a arity) Last() string {
	return a.Letters[len(a.Letters)-1]
}

// Leading returns the type parameters but the last.
func (a arity) Leading() []string {
	return a.Letters[:len(a.Letters)-1]
}

// Types returns the type parameters as a list of type arguments: "A, B".
func (a arity) Types() string {
	return strings.Join(a.Letters, ", ")
}

// Constraints returns the type parameters as a list of declarations: "A, B any".
func (a arity) Constraints() string {
	return a.Types() + " any"
}

// Parameters returns the values of the components as a list of parameters: "a A, b B".
func (a arity) Parameters() string {
	parameters := make([]string, len(a.Letters))
	for i, letter := range a.Letters {
		parameters[i] = strings.ToLower(letter) + " " + letter
	}

	return strings.Join(parameters, ", ")
}

// Values returns the values of the components as a list of names: "a, b".
func (a arity) Values() string {
	return strings.ToLower(a.Types())
}

// Prose returns the type parameters as a list in words: "A, B and C".
func (a arity) Prose() string {
	last := len(a.Letters) - 1
	if last == 0 {
		return a.Letters[0]
	}

	return strings.Join(a.Letters[:last], ", ") + " and " + a.Letters[last]
}

// Components returns the components named in words: "the component A", "the components A and B".
func (a arity) Components() string {
	if len(a.Letters) == 1 {
		return "the component " + a.Prose()
	}

	return "the components " + a.Prose()
}

// Tested returns the component types of the tests, one for each type parameter, as a list of
// type arguments: "componentA, componentB".
func (a arity) Tested() string {
	tested := make([]string, len(a.Letters))
	for i, letter := range a.Letters {
		tested[i] = "component" + letter
	}

	return strings.Join(tested, ", ")
}

// paragraph is the words of a paragraph of a comment at the top level, in their order.
type paragraph []string

// appendWrapped appends the lines of the paragraph to dst, each holding as many words as the width
// lets it, and returns the extended slice; an empty paragraph appends none.
func (p paragraph) appendWrapped(dst []string) []string {
	if len(p) == 0 {
		return dst
	}

	line := "//"
	for _, word := range p {
		if line != "//" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > width {
			dst = append(dst, line)
			line = "//"
		}
		line += " " + word
	}

	return append(dst, line)
}
