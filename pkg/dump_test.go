package pkg

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/grdl/git-get/pkg/git/test"
	"github.com/grdl/git-get/pkg/run"
	"github.com/stretchr/testify/assert"
)

func TestParsingRefs(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name       string
		line       string
		wantBranch string
		wantErr    error
	}{
		{
			name:       "url without branch",
			line:       "https://github.com/grdl/git-get",
			wantBranch: "",
			wantErr:    nil,
		},
		{
			name:       "url with branch",
			line:       "https://github.com/grdl/git-get master",
			wantBranch: "master",
			wantErr:    nil,
		},
		{
			name:       "url with multiple branches",
			line:       "https://github.com/grdl/git-get master branch",
			wantBranch: "",
			wantErr:    errInvalidNumberOfElements,
		},
		{
			name:       "url without path",
			line:       "https://github.com",
			wantBranch: "",
			wantErr:    errEmptyURLPath,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseLine(test.line)
			if err != nil && test.wantErr == nil {
				t.Fatalf("got error %q", err)
			}

			// TODO: this should check if we actually got the error we expected
			if err != nil && test.wantErr != nil {
				return
			}

			if got.branch != test.wantBranch {
				t.Errorf("expected %q; got %q", test.wantBranch, got.branch)
			}
		})
	}
}

func TestCloneDumpFileWithDepth(t *testing.T) {
	src := test.RepoWithBranchAhead(t)
	targetRoot := test.TempDir(t, "")

	dumpContent := fmt.Sprintf("file://%s feature/branch\n", src.Path())
	dumpFile := filepath.Join(test.TempDir(t, ""), "dump.txt")
	err := os.WriteFile(dumpFile, []byte(dumpContent), 0600)
	assert.NoError(t, err)

	conf := &GetCfg{
		Dump:     dumpFile,
		Root:     targetRoot,
		Depth:    1,
		SkipHost: true,
	}

	err = Get(conf)
	assert.NoError(t, err)

	parsedURL, err := ParseURL(fmt.Sprintf("file://%s", src.Path()), "", "")
	assert.NoError(t, err)

	clonedPath := filepath.Join(targetRoot, URLToPath(*parsedURL, true))
	countStr, err := run.Git("rev-list", "--count", "HEAD").OnRepo(clonedPath).AndCaptureLine()
	assert.NoError(t, err)
	assert.Equal(t, "1", countStr)
}
