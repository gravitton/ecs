package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
)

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
}
