package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every path in the "Where to look" table of the README exists: a file that was renamed or removed while the
// README still points at it fails here, so the table stays a map you can trust.
func TestReadmeWhereToLook(t *testing.T) {
	b, err := os.ReadFile("README.md")
	require.NoError(t, err)
	_, section, ok := strings.Cut(string(b), "## Where to look")
	require.True(t, ok, "README has the section")
	section, _, _ = strings.Cut(section, "\n## ")
	cell := regexp.MustCompile("(?m)^\\| `([^`]+)` \\|")
	paths := cell.FindAllStringSubmatch(section, -1)
	require.Greater(t, len(paths), 10)
	for _, m := range paths {
		_, err := os.Stat(m[1])
		assert.NoError(t, err, "README names %s", m[1])
	}
}
