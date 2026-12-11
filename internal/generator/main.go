// Command generator writes the queries and the mappers of ecs, of one to twelve components, and
// their tests, into the directory of ecs. It runs through go generate in ecs alone, refusing to
// write anywhere else.
package main

import (
	"bytes"
	"embed"
	"go/format"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"text/template"
)

// maxArity is the most components of a query or a mapper.
const maxArity = 12

// sources is the templates of the files written, each named for its file with ".tmpl" after.
//
//go:embed *.go.tmpl
var sources embed.FS

// templates is the templates of the files written, parsed.
var templates = template.Must(template.New("").
	Funcs(template.FuncMap{"lower": strings.ToLower}).
	ParseFS(sources, "*.go.tmpl"))

func main() {
	if pkg := os.Getenv("GOPACKAGE"); pkg != "ecs" {
		slog.Error("generate: run through go generate in ecs", "package", pkg)
		os.Exit(1)
	}

	for _, file := range files() {
		source, err := render(file)
		if err == nil {
			err = os.WriteFile(file, source, 0o644)
		}
		if err != nil {
			slog.Error("generate", "file", file, "err", err)
			os.Exit(1)
		}
	}
}

// files returns the names of the files written, in the order written.
func files() []string {
	return []string{"query.go", "query_test.go", "mapper.go", "mapper_test.go"}
}

// render returns the source of the file, formatted, its template executed with every arity.
func render(file string) ([]byte, error) {
	var source bytes.Buffer
	if err := templates.ExecuteTemplate(&source, file+".tmpl", generationOf(maxArity)); err != nil {
		return nil, err
	}

	return format.Source(source.Bytes())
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
