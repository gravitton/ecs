package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
)

func Test_main(t *testing.T) {
	t.Run("writes every file as render returns it", func(t *testing.T) {
		t.Chdir(t.TempDir())
		t.Setenv("GOPACKAGE", "ecs")

		main()

		for _, file := range files() {
			written, err := os.ReadFile(file)
			assert.NoError(t, err)

			rendered, err := render(file)
			assert.NoError(t, err)
			assert.Equal(t, string(written), string(rendered), file+": ")
		}
	})
	t.Run("panics and writes nothing outside ecs", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("GOPACKAGE", "other")

		assert.Panics(t, main)

		written, err := os.ReadDir(dir)
		assert.NoError(t, err)
		assert.Empty(t, written)
	})
	t.Run("panics where a file cannot be written", func(t *testing.T) {
		t.Chdir(t.TempDir())
		t.Setenv("GOPACKAGE", "ecs")
		assert.NoError(t, os.Mkdir(files()[0], 0o755))

		assert.Panics(t, main)
	})
}

func TestRender(t *testing.T) {
	for _, file := range files() {
		t.Run("writes "+file+" as committed", func(t *testing.T) {
			committed, err := os.ReadFile(filepath.Join("..", "..", file))
			assert.NoError(t, err)

			rendered, err := render(file)
			assert.NoError(t, err)
			assert.Equal(t, string(rendered), string(committed), "run go generate in ecs: ")
		})
	}
	t.Run("fails for a file of no template", func(t *testing.T) {
		_, err := render("missing.go")

		assert.Error(t, err)
	})
}

func TestFormatted(t *testing.T) {
	_, err := formatted([]byte("package main\n\nfunc {"))

	assert.Error(t, err)
}
