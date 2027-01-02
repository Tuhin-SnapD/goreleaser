package cmd

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The archive format and the checksum algorithm are only fatal to the pipe
// that consumes them, so check rejects them while build and a release that
// skips archiving keep working. These tests pin that split.

func TestCheckConfigInvalidChecksumAlgorithm(t *testing.T) {
	cmd := newCheckCmd()
	cmd.cmd.SetArgs([]string{"-f", "testdata/bad_checksum_algorithm.yml"})
	require.Error(t, cmd.cmd.Execute())
	require.Equal(t, 1, cmd.checked)
}

func TestCheckConfigInvalidArchiveFormat(t *testing.T) {
	cmd := newCheckCmd()
	cmd.cmd.SetArgs([]string{"-f", "testdata/bad_archive_format.yml"})
	require.Error(t, cmd.cmd.Execute())
	require.Equal(t, 1, cmd.checked)
}

func TestBuildWithInvalidChecksumAlgorithm(t *testing.T) {
	setup(t)
	createFile(t, "goreleaser.yml", `builds:
- binary: fake
  goos:
    - linux
  goarch:
    - amd64
archives:
- formats: [tar]
checksum:
  algorithm: sha2569
release:
  github:
    owner: goreleaser
    name: fake
`)
	cmd := newBuildCmd()
	cmd.cmd.SetArgs([]string{"--snapshot", "--timeout=1m", "--parallelism=2", "--deprecated"})
	require.NoError(t, cmd.cmd.Execute())
}

func TestReleaseSkipsInvalidArchiveFormat(t *testing.T) {
	setup(t)
	createFile(t, "goreleaser.yml", `builds:
- binary: fake
  goos:
    - linux
  goarch:
    - amd64
archives:
- formats: [tar.bogus]
release:
  github:
    owner: goreleaser
    name: fake
`)
	cmd := newReleaseCmd()
	cmd.cmd.SetArgs([]string{"--snapshot", "--skip=publish,archive", "--timeout=1m", "--parallelism=2", "--deprecated"})
	require.NoError(t, cmd.cmd.Execute())
}
