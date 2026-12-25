package cmdgit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return string(out)
}

func TestChangesSinceCommitSpecialFileNames(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "config", "core.quotepath", "true")

	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}

	write("README.md", "some readme content that is long enough to be detected as a rename\n")
	write("modified file.txt", "old\n")
	write("removed file.txt", "gone\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	base := gitIn(t, dir, "rev-parse", "HEAD")

	gitIn(t, dir, "mv", "README.md", "README2.md")
	write("modified file.txt", "new\n")
	gitIn(t, dir, "rm", "-q", "removed file.txt")
	write("räksmörgås.txt", "unicode\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "change")

	g := &Git{Directory: dir}
	changes, err := g.ChangesSinceCommit(base[:len(base)-1])
	require.NoError(t, err)
	require.Len(t, changes, 1)

	assert.Equal(t, map[string][]byte{
		"README2.md":        []byte("some readme content that is long enough to be detected as a rename\n"),
		"modified file.txt": []byte("new\n"),
		"räksmörgås.txt":    []byte("unicode\n"),
	}, changes[0].Additions)
	assert.ElementsMatch(t, []string{"README.md", "removed file.txt"}, changes[0].Deletions)
}
