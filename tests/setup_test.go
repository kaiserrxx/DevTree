package tests

import (
	"os"
	"testing"
)

// Сайт ищет шаблоны и стили относительно корня репозитория.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
