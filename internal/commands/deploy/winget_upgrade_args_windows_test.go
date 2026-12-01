//go:build windows

package deploy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWinGetUpgradeArgs(t *testing.T) {
	// The upgrade of a community package searches every source, as before
	assert.Equal(t, []string{"upgrade", "--id", "7zip.7zip", "--exact", "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity", "--scope", "machine"},
		wingetUpgradeArgs("7zip.7zip", "machine", ""))

	// The upgrade of a package of the console's private winget repository is
	// pinned to it, without searching the other sources
	assert.Equal(t, []string{"upgrade", "--id", "OpenUEM.AgentFork", "--exact", "--source", "OpenUEM", "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity", "--scope", "machine"},
		wingetUpgradeArgs("OpenUEM.AgentFork", "machine", "OpenUEM"))
}
