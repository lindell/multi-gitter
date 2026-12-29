package cmd

import (
	"testing"

	"github.com/lindell/multi-gitter/internal/scm/github"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateGerritClientValidation(t *testing.T) {
	tests := []struct {
		name        string
		setupFlags  func() *pflag.FlagSet
		verifyFlags bool
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config with repo search",
			setupFlags: func() *pflag.FlagSet {
				fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
				fs.String("username", "testuser", "")
				fs.String("base-url", "https://gerrit.example.com", "")
				fs.StringSlice("repo", []string{}, "")
				fs.String("repo-search", "myrepo", "")
				fs.String("token", "testtoken", "")
				return fs
			},
			verifyFlags: true,
			expectError: false,
		},
		{
			name: "valid config with specific repositories",
			setupFlags: func() *pflag.FlagSet {
				fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
				fs.String("username", "testuser", "")
				fs.String("base-url", "https://gerrit.example.com", "")
				fs.StringSlice("repo", []string{"repo1", "repo2"}, "")
				fs.String("repo-search", "", "")
				fs.String("token", "testtoken", "")
				return fs
			},
			verifyFlags: true,
			expectError: false,
		},
		{
			name: "both repo and repo-search defined - should error",
			setupFlags: func() *pflag.FlagSet {
				fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
				fs.String("username", "testuser", "")
				fs.String("base-url", "https://gerrit.example.com", "")
				fs.StringSlice("repo", []string{"repo1"}, "")
				fs.String("repo-search", "myrepo", "")
				fs.String("token", "testtoken", "")
				return fs
			},
			verifyFlags: true,
			expectError: true,
			errorMsg:    "repo and repoSearch can't be defined both",
		},
		{
			name: "both repo and repo-search defined but verifyFlags false - should not error",
			setupFlags: func() *pflag.FlagSet {
				fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
				fs.String("username", "testuser", "")
				fs.String("base-url", "https://gerrit.example.com", "")
				fs.StringSlice("repo", []string{"repo1"}, "")
				fs.String("repo-search", "myrepo", "")
				fs.String("token", "testtoken", "")
				return fs
			},
			verifyFlags: false,
			expectError: false,
		},
		{
			name: "missing username",
			setupFlags: func() *pflag.FlagSet {
				fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
				fs.String("username", "", "")
				fs.String("base-url", "https://gerrit.example.com", "")
				fs.StringSlice("repo", []string{}, "")
				fs.String("repo-search", "", "")
				fs.String("token", "testtoken", "")
				return fs
			},
			verifyFlags: true,
			expectError: true,
			errorMsg:    "no username set",
		},
		{
			name: "missing base-url",
			setupFlags: func() *pflag.FlagSet {
				fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
				fs.String("username", "testuser", "")
				fs.String("base-url", "", "")
				fs.StringSlice("repo", []string{}, "")
				fs.String("repo-search", "", "")
				fs.String("token", "testtoken", "")
				return fs
			},
			verifyFlags: true,
			expectError: true,
			errorMsg:    "no base-url set",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := tt.setupFlags()
			vc, err := createGerritClient(fs, tt.verifyFlags)

			if tt.expectError {
				require.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
				assert.Nil(t, vc)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, vc)
			}
		})
	}
}

const repoPropertyFlag = "--repo-property"

func TestRepositoryPropertyFlags(t *testing.T) {
	flags := PrintCmd().Flags()
	require.NoError(t, flags.Parse([]string{
		"--org", "example", "--token", "test",
		repoPropertyFlag, "environment=production",
		repoPropertyFlag, "label=a,b=c",
	}))
	vc, err := getVersionController(flags, true, true)
	require.NoError(t, err)
	assert.Equal(t, []github.PropertyFilter{
		{Name: "environment", Value: "production"},
		{Name: "label", Value: "a,b=c"},
	}, vc.(*github.Github).Properties)
}

func TestInvalidRepositoryPropertyFlags(t *testing.T) {
	for _, args := range [][]string{
		{repoPropertyFlag, "environment"},
		{repoPropertyFlag, "=production"},
		{repoPropertyFlag, "environment="},
		{repoPropertyFlag, ""},
		{repoPropertyFlag, "environment=production", "--platform", "gitlab"},
	} {
		flags := PrintCmd().Flags()
		require.NoError(t, flags.Parse(args))
		_, err := getVersionController(flags, true, true)
		require.ErrorContains(t, err, repoPropertyFlag)
	}
}
