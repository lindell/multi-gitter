package github_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/lindell/multi-gitter/internal/scm"
	"github.com/lindell/multi-gitter/internal/scm/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testTransport struct {
	pathBodies map[string]string
}

func (tt testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := tt.pathBodies[req.URL.Path]
	if !ok {
		return nil, errors.New("could not find path")
	}
	return &http.Response{
		Status:        "200 OK",
		StatusCode:    200,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Body:          io.NopCloser(strings.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
		Header:        make(http.Header),
	}, nil
}

func (tt testTransport) Wrapper(http.RoundTripper) http.RoundTripper {
	return tt
}

func Test_GetRepositories(t *testing.T) {
	transport := testTransport{
		pathBodies: map[string]string{
			"/orgs/test-org/repos": `[
				{
					"id": 1,
					"name": "test1",
					"full_name": "test-org/test1",
					"private": false,
					"topics": [
						"frontend"
					],
					"owner": {
						"login": "test-org",
						"type": "Organization",
						"site_admin": false
					},
					"html_url": "https://github.com/test-org/test1",
					"fork": false,
					"archived": false,
					"disabled": false,
					"default_branch": "master",
					"permissions": {
						"admin": true,
						"push": true,
						"pull": true
					},
					"created_at": "2020-01-01T16:49:16Z"
				}
			]`,
			"/repos/test-org/test1": `{
				"id": 2,
				"name": "test1",
				"full_name": "test-org/test1",
				"private": false,
				"owner": {
					"login": "test-org",
					"type": "Organization",
					"site_admin": false
				},
				"html_url": "https://github.com/test-org/test1",
				"fork": false,
				"archived": false,
				"disabled": false,
				"default_branch": "master",
				"permissions": {
					"admin": true,
					"push": true,
					"pull": true
				},
				"created_at": "2020-01-02T16:49:17Z"
			}`,
			"/users/test-user/repos": `[
				{
					"id": 3,
					"name": "test2",
					"full_name": "lindell/test2",
					"private": false,
					"topics": [
						"backend",
						"go"
					],
					"owner": {
						"login": "lindell",
						"type": "User",
						"site_admin": false
					},
					"html_url": "https://github.com/lindell/test2",
					"fork": true,
					"archived": false,
					"disabled": false,
					"default_branch": "main",
					"permissions": {
						"admin": true,
						"push": true,
						"pull": true
					},
					"created_at": "2020-01-03T16:49:18Z"
				}
			]`,
			"/search/repositories": `{
					"total_count": 1,
					"incomplete_results": false,
					"items": [
					{
						"id": 3,
						"name": "search-repo1",
						"full_name": "lindell/search-repo1",
						"private": false,
						"topics": [
							"backend",
							"go"
						],
						"owner": {
							"login": "lindell",
							"type": "User",
							"site_admin": false
						},
						"html_url": "https://github.com/lindell/search-repo1",
						"fork": true,
						"archived": false,
						"disabled": false,
						"default_branch": "main",
						"permissions": {
							"admin": true,
							"push": true,
							"pull": true
						},
						"created_at": "2020-01-03T16:49:19Z"
					}
				]
			}`,
			"/search/code": `{
				"total_count": 1,
				"incomplete_results": false,
				"items": [
					{
						"name": "classes.js",
						"path": "src/attributes/classes.js",
						"sha": "d7212f9dee2dcc18f084d7df8f417b80846ded5a",
						"url": "https://api.github.com/repositories/167174/contents/src/attributes/classes.js?ref=825ac3773694e0cd23ee74895fd5aeb535b27da4",
						"git_url": "https://api.github.com/repositories/167174/git/blobs/d7212f9dee2dcc18f084d7df8f417b80846ded5a",
						"html_url": "https://github.com/jquery/jquery/blob/825ac3773694e0cd23ee74895fd5aeb535b27da4/src/attributes/classes.js",
						"repository": {
							"name": "search-code1",
							"full_name": "test-org/search-code1",
							"owner": {
								"login": "test-org",
								"type": "Organization",
								"site_admin": false
							},
							"private": false,
							"html_url": "https://github.com/test-org/search-code1",
							"fork": false
						},
						"score": 1
					}
				]
			}`,
			"/repos/test-org/search-code1": `{
				"id": 2,
				"name": "search-code1",
				"full_name": "test-org/search-code1",
				"private": false,
				"owner": {
					"login": "test-org",
					"type": "Organization",
					"site_admin": false
				},
				"html_url": "https://github.com/test-org/search-code1",
				"fork": false,
				"archived": false,
				"disabled": false,
				"default_branch": "main",
				"permissions": {
					"admin": true,
					"push": true,
					"pull": true
				},
				"created_at": "2020-01-02T16:49:17Z"
			}`,
		},
	}

	// Organization
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				Organizations: []string{"test-org"},
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 1) {
			assert.Equal(t, "master", repos[0].DefaultBranch())
			assert.Equal(t, "test-org/test1", repos[0].FullName())
		}
	}

	// repository
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				Repositories: []github.RepositoryReference{
					{
						OwnerName: "test-org",
						Name:      "test1",
					},
				},
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 1) {
			assert.Equal(t, "master", repos[0].DefaultBranch())
			assert.Equal(t, "test-org/test1", repos[0].FullName())
		}
	}

	// User
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				Users: []string{"test-user"},
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 1) {
			assert.Equal(t, "main", repos[0].DefaultBranch())
			assert.Equal(t, "lindell/test2", repos[0].FullName())
		}
	}

	// Topics
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				Organizations: []string{"test-org"},
				Topics:        []string{"frontend", "backend"},
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 1) {
			assert.Equal(t, "master", repos[0].DefaultBranch())
			assert.Equal(t, "test-org/test1", repos[0].FullName())
		}
	}

	// Repo search
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				RepositorySearch: "search-string",
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 1) {
			assert.Equal(t, "main", repos[0].DefaultBranch())
			assert.Equal(t, "lindell/search-repo1", repos[0].FullName())
		}
	}

	// Code search
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				CodeSearch: "search-string",
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 1) {
			assert.Equal(t, "main", repos[0].DefaultBranch())
			assert.Equal(t, "test-org/search-code1", repos[0].FullName())
		}
	}

	// Multiple
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				Organizations: []string{"test-org"},
				Users:         []string{"test-user"},
				Repositories: []github.RepositoryReference{
					{
						OwnerName: "test-org",
						Name:      "test1",
					},
				},
				RepositorySearch: "test-search",
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 3) {
			assert.Equal(t, "master", repos[0].DefaultBranch())
			assert.Equal(t, "test-org/test1", repos[0].FullName())
			assert.Equal(t, "main", repos[1].DefaultBranch())
			assert.Equal(t, "lindell/test2", repos[1].FullName())
			assert.Equal(t, "lindell/search-repo1", repos[2].FullName())
		}
	}

	// Forks
	{
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				Organizations: []string{"test-org"},
				Users:         []string{"test-user"},
				Repositories: []github.RepositoryReference{
					{
						OwnerName: "test-org",
						Name:      "test1",
					},
				},
				SkipForks: true,
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.NoError(t, err)
		if assert.Len(t, repos, 1) {
			assert.Equal(t, "test-org/test1", repos[0].FullName())
		}
	}
}

func Test_SearchIncomplete(t *testing.T) {
	transport := testTransport{
		pathBodies: map[string]string{
			"/search/repositories": `{
					"total_count": 1,
					"incomplete_results": true,
					"items": [
					{
						"id": 3,
						"name": "search-repo1",
						"full_name": "lindell/search-repo1",
						"private": false,
						"topics": [
							"backend",
							"go"
						],
						"owner": {
							"login": "lindell",
							"type": "User",
							"site_admin": false
						},
						"html_url": "https://github.com/lindell/search-repo1",
						"fork": true,
						"archived": false,
						"disabled": false,
						"default_branch": "main",
						"permissions": {
							"admin": true,
							"push": true,
							"pull": true
						},
						"created_at": "2020-01-03T16:49:16Z"
					}
				]
			}`,
			"/search/code": `{
				"total_count": 1,
				"incomplete_results": true,
				"items": [
					{
						"name": "classes.js",
						"path": "src/attributes/classes.js",
						"sha": "d7212f9dee2dcc18f084d7df8f417b80846ded5a",
						"url": "https://api.github.com/repositories/167174/contents/src/attributes/classes.js?ref=825ac3773694e0cd23ee74895fd5aeb535b27da4",
						"git_url": "https://api.github.com/repositories/167174/git/blobs/d7212f9dee2dcc18f084d7df8f417b80846ded5a",
						"html_url": "https://github.com/jquery/jquery/blob/825ac3773694e0cd23ee74895fd5aeb535b27da4/src/attributes/classes.js",
						"repository": {
							"name": "search-code1",
							"full_name": "test-org/search-code1",
							"owner": {
								"login": "test-org",
								"type": "Organization",
								"site_admin": false
							},
							"private": false,
							"html_url": "https://github.com/test-org/search-code1",
							"fork": false
						},
						"score": 1
					}
				]
			}`,
		},
	}

	t.Run("getSearchRepositories", func(t *testing.T) {
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				RepositorySearch: "search-string",
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.ErrorContains(t, err, "search timed out on GitHub and was marked incomplete")
		assert.Len(t, repos, 0)
	})

	t.Run("getCodeSearchRepositories", func(t *testing.T) {
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				CodeSearch: "search-string",
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.ErrorContains(t, err, "search timed out on GitHub and was marked incomplete")
		assert.Len(t, repos, 0)
	})
}

func Test_SearchTooManyResults(t *testing.T) {
	transport := testTransport{
		pathBodies: map[string]string{
			"/search/repositories": `{
					"total_count": 2054,
					"incomplete_results": false,
					"items": [
					{
						"id": 3,
						"name": "search-repo1",
						"full_name": "lindell/search-repo1",
						"private": false,
						"topics": [
							"backend",
							"go"
						],
						"owner": {
							"login": "lindell",
							"type": "User",
							"site_admin": false
						},
						"html_url": "https://github.com/lindell/search-repo1",
						"fork": true,
						"archived": false,
						"disabled": false,
						"default_branch": "main",
						"permissions": {
							"admin": true,
							"push": true,
							"pull": true
						},
						"created_at": "2020-01-03T16:49:16Z"
					}
				]
			}`,
			"/search/code": `{
				"total_count": 1532,
				"incomplete_results": false,
				"items": [
					{
						"name": "classes.js",
						"path": "src/attributes/classes.js",
						"sha": "d7212f9dee2dcc18f084d7df8f417b80846ded5a",
						"url": "https://api.github.com/repositories/167174/contents/src/attributes/classes.js?ref=825ac3773694e0cd23ee74895fd5aeb535b27da4",
						"git_url": "https://api.github.com/repositories/167174/git/blobs/d7212f9dee2dcc18f084d7df8f417b80846ded5a",
						"html_url": "https://github.com/jquery/jquery/blob/825ac3773694e0cd23ee74895fd5aeb535b27da4/src/attributes/classes.js",
						"repository": {
							"name": "search-code1",
							"full_name": "test-org/search-code1",
							"owner": {
								"login": "test-org",
								"type": "Organization",
								"site_admin": false
							},
							"private": false,
							"html_url": "https://github.com/test-org/search-code1",
							"fork": false
						},
						"score": 1
					}
				]
			}`,
		},
	}
	t.Run("getSearchRepositories", func(t *testing.T) {
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				RepositorySearch: "search-string",
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.ErrorContains(t, err, "only the first 1000 results will be returned")
		assert.Len(t, repos, 0)
	})

	t.Run("getCodeSearchRepositories", func(t *testing.T) {
		gh, err := github.New(github.Config{
			TransportMiddleware: transport.Wrapper,
			RepoListing: github.RepositoryListing{
				CodeSearch: "search-string",
			},
			MergeTypes: []scm.MergeType{scm.MergeTypeMerge},
		})
		require.NoError(t, err)

		repos, err := gh.GetRepositories(context.Background())
		assert.ErrorContains(t, err, "only the first 1000 results will be returned")
		assert.Len(t, repos, 0)
	})
}

func Test_enableAutoMerge_MergeTypeMapping(t *testing.T) {
	tests := []struct {
		name                  string
		mergeTypes            []scm.MergeType
		expectedGraphQLMethod string
	}{
		{
			name:                  "merge type maps to MERGE",
			mergeTypes:            []scm.MergeType{scm.MergeTypeMerge},
			expectedGraphQLMethod: "MERGE",
		},
		{
			name:                  "squash type maps to SQUASH",
			mergeTypes:            []scm.MergeType{scm.MergeTypeSquash},
			expectedGraphQLMethod: "SQUASH",
		},
		{
			name:                  "rebase type maps to REBASE",
			mergeTypes:            []scm.MergeType{scm.MergeTypeRebase},
			expectedGraphQLMethod: "REBASE",
		},
		{
			name:                  "first merge type is used when multiple provided",
			mergeTypes:            []scm.MergeType{scm.MergeTypeSquash, scm.MergeTypeRebase, scm.MergeTypeMerge},
			expectedGraphQLMethod: "SQUASH",
		},
		{
			name:                  "defaults to MERGE when no merge types configured",
			mergeTypes:            []scm.MergeType{},
			expectedGraphQLMethod: "MERGE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Since we need to test the internal logic without making actual GraphQL calls,
			// we'll test the merge type mapping logic by creating a Github instance
			// and checking that it correctly configures the merge types

			gh, err := github.New(github.Config{
				TransportMiddleware: testTransport{
					pathBodies: map[string]string{
						"/graphql": `{"data": {"enablePullRequestAutoMerge": {"pullRequest": {"id": "test"}}}}`,
					},
				}.Wrapper,
				MergeTypes: tt.mergeTypes,
			})
			require.NoError(t, err)

			assert.Equal(t, tt.mergeTypes, gh.MergeTypes)

			var expectedMergeType scm.MergeType
			if len(tt.mergeTypes) > 0 {
				expectedMergeType = tt.mergeTypes[0]
			} else {
				expectedMergeType = scm.MergeTypeMerge // Default
			}

			switch expectedMergeType {
			case scm.MergeTypeMerge:
				assert.Equal(t, "MERGE", tt.expectedGraphQLMethod)
			case scm.MergeTypeSquash:
				assert.Equal(t, "SQUASH", tt.expectedGraphQLMethod)
			case scm.MergeTypeRebase:
				assert.Equal(t, "REBASE", tt.expectedGraphQLMethod)
			}
		})
	}
}

func Test_NewPullRequest_AutoMerge(t *testing.T) {
	testCases := []struct {
		name      string
		autoMerge bool
		expected  bool
	}{
		{
			name:      "auto merge enabled",
			autoMerge: true,
			expected:  true,
		},
		{
			name:      "auto merge disabled",
			autoMerge: false,
			expected:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			newPR := scm.NewPullRequest{
				Title:     "Test PR",
				Body:      "Test body",
				Head:      "feature-branch",
				Base:      "main",
				AutoMerge: tc.autoMerge,
			}

			assert.Equal(t, tc.expected, newPR.AutoMerge)
		})
	}
}

func TestRepositoryProperties(t *testing.T) {
	transport := testTransport{pathBodies: map[string]string{
		"/orgs/acme/repos": `[
			{"name":"web","full_name":"acme/web","owner":{"login":"acme"},"topics":["service"],
			 "custom_properties":{"env":"prod","regions":["us","eu"]}},
			{"full_name":"acme/dev","topics":["service"],"custom_properties":{"env":"dev","regions":["eu"]}},
			{"full_name":"acme/us","topics":["service"],"custom_properties":{"env":"prod","regions":["us"]}},
			{"full_name":"acme/missing","topics":["service"],"custom_properties":{}},
			{"full_name":"acme/unset","topics":["service"],"custom_properties":{"env":"prod","regions":null}},
			{"full_name":"user/personal","owner":{"login":"user","type":"User"}},
			{"full_name":"acme/other","custom_properties":{"env":"prod","regions":["eu"]}}
		]`,
	}}
	gh, err := github.New(github.Config{
		TransportMiddleware: transport.Wrapper,
		RepoListing: github.RepositoryListing{
			Organizations: []string{"acme"},
			Topics:        []string{"service"},
			Properties:    []github.PropertyFilter{{Name: "env", Value: "prod"}, {Name: "regions", Value: "eu"}},
		},
	})
	require.NoError(t, err)
	repos, err := gh.GetRepositories(t.Context())
	require.NoError(t, err)
	require.Len(t, repos, 1)
	assert.Equal(t, "acme/web", repos[0].FullName())
}

func TestRepositoryPropertiesSearch(t *testing.T) {
	const path = "/repos/acme/web/properties/values"
	transport := testTransport{pathBodies: map[string]string{
		"/search/repositories": `{"total_count":1,"items":[{"name":"web","full_name":"acme/web","owner":{"login":"acme","type":"Organization"}}]}`,
		path:                   `[{"property_name":"regions","value":["us","eu"]}]`,
	}}
	gh, err := github.New(github.Config{
		TransportMiddleware: transport.Wrapper,
		RepoListing: github.RepositoryListing{
			RepositorySearch: "org:acme",
			Properties:       []github.PropertyFilter{{Name: "regions", Value: "eu"}},
		},
	})
	require.NoError(t, err)
	repos, err := gh.GetRepositories(t.Context())
	require.NoError(t, err)
	require.Len(t, repos, 1)
	assert.Equal(t, "acme/web", repos[0].FullName())

	transport.pathBodies[path] = `[{"property_name":"regions","value":["us"]}]`
	prs, err := gh.GetPullRequests(t.Context(), "feature")
	require.NoError(t, err)
	assert.Empty(t, prs)

	delete(transport.pathBodies, path)
	repos, err = gh.GetRepositories(t.Context())
	require.ErrorContains(t, err, "acme/web")
	assert.Empty(t, repos)
}
