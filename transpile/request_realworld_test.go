package transpile_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/decision/noul"
	"gollm/transpile"
)

type requestRealCase struct {
	name             string
	repo             string
	source           string
	evidenceLevel    string
	expectFailClosed bool
	src              string
	wantSubs         []string
	wantByField      map[string]string
}

func buildRequestRealWorldCases() []requestRealCase {
	return []requestRealCase{
		{
			name:          "GoGitHubIssueListByRepo",
			repo:          "google/go-github",
			source:        "github/issues.go:380,432",
			evidenceLevel: "url_tag_and_doc",
			src: `package github

import (
	"net/http"
	"gollm/decide"
)

type IssueListByRepoOptions struct {
	Owner string
	Repo  string

	// State filters issues based on their state. Possible values are: open,
	// closed, all. Default is "open".
	State string ` + "`url:\"state,omitempty\"`" + `

	// Assignee filters issues based on their assignee. Possible values are a
	// user name, "none" for issues that are not assigned, "*" for issues with
	// any assigned user.
	Assignee string ` + "`url:\"assignee,omitempty\"`" + `

	// Direction in which to sort issues. Possible values are: asc, desc.
	// Default is "desc".
	Direction string ` + "`url:\"direction,omitempty\"`" + `
}

func ParseListByRepo(r *http.Request) (IssueListByRepoOptions, error) {
	return decide.Request[IssueListByRepoOptions](r, "GET /repos/{owner}/{repo}/issues")
}`,
			wantByField: map[string]string{
				"State":     "query",
				"Assignee":  "query",
				"Direction": "query",
			},
			wantSubs: []string{
				`r.PathValue("owner")`,
				`r.PathValue("repo")`,
				`r.URL.Query().Get("state")`,
				`r.URL.Query().Get("assignee")`,
				`r.URL.Query().Get("direction")`,
			},
		},
		{
			name:          "StripeChargeParamsHeaders",
			repo:          "stripe/stripe-go",
			source:        "params.go:236,245,247 charge/client.go:38",
			evidenceLevel: "header_doc",
			src: `package stripe

import (
	"net/http"
	"gollm/decide"
)

type ChargeParams struct {
	Amount   int64  ` + "`json:\"amount,omitempty\"`" + `
	Currency string ` + "`json:\"currency,omitempty\"`" + `

	IdempotencyKey string ` + "`form:\"-\" json:\"-\"`" + ` // Passed as header

	// StripeContext is used to set the Stripe-Context header on a request.
	// The Stripe-Context header can be used to set the account with which
	// the request is made. It is preferred to using StripeAccount in new code.
	StripeContext string ` + "`form:\"-\" json:\"-\"`" + ` // Passed as header
}

func ParseChargeCreate(r *http.Request) (ChargeParams, error) {
	return decide.Request[ChargeParams](r, "POST /v1/charges")
}`,
			wantByField: map[string]string{
				"IdempotencyKey": "header",
				"StripeContext":  "header",
			},
			wantSubs: []string{
				`json.NewDecoder(r.Body).Decode`,
				`r.Header.Get("Idempotency-Key")`,
				`r.Header.Get("Stripe-Context")`,
			},
		},
		{
			name:          "AWSS3GetObjectInput",
			repo:          "aws/aws-sdk-go-v2",
			source:        "service/s3/api_op_GetObject.go:185,254,306,421",
			evidenceLevel: "header_and_query_doc",
			src: `package s3

import (
	"net/http"
	"gollm/decide"
)

type GetObjectInput struct {
	Bucket string
	Key    string

	// Return the object only if its entity tag (ETag) is the same as the one
	// specified in this header; otherwise, return a 412 Precondition Failed error.
	IfMatch string

	// Downloads the specified byte range of an object. For more information about the
	// HTTP Range header, see RFC 9110.
	Range string

	// Version ID used to reference a specific version of the object.
	// You can only specify null to the versionId query parameter in the request.
	VersionId string
}

func ParseGetObject(r *http.Request) (GetObjectInput, error) {
	return decide.Request[GetObjectInput](r, "GET /{bucket}/{key}")
}`,
			wantByField: map[string]string{
				"IfMatch":   "header",
				"Range":     "header",
				"VersionId": "query",
			},
			wantSubs: []string{
				`r.PathValue("bucket")`,
				`r.PathValue("key")`,
				`r.Header.Get("If-Match")`,
				`r.Header.Get("Range")`,
				`r.URL.Query().Get("version_id")`,
			},
		},
		{
			name:          "PagerDutyListIncidentsOptions",
			repo:          "PagerDuty/go-pagerduty",
			source:        "incident.go:114,175",
			evidenceLevel: "url_tag_and_doc",
			src: `package pagerduty

import (
	"net/http"
	"gollm/decide"
)

type ListIncidentsOptions struct {
	// Limit is the pagination parameter that limits the number of results per
	// page. PagerDuty defaults this value to 25 if omitted, and sets an upper
	// bound of 100.
	Limit int ` + "`url:\"limit,omitempty\"`" + `

	// Offset is the pagination parameter that specifies the offset at which to
	// start pagination results.
	Offset int ` + "`url:\"offset,omitempty\"`" + `

	// Total is the pagination parameter to request that the API return the
	// total count of items in the response.
	Total bool ` + "`url:\"total,omitempty\"`" + `
}

func ParseListIncidents(r *http.Request) (ListIncidentsOptions, error) {
	return decide.Request[ListIncidentsOptions](r, "GET /incidents")
}`,
			wantByField: map[string]string{
				"Limit":  "query",
				"Offset": "query",
				"Total":  "query",
			},
			wantSubs: []string{
				`r.URL.Query().Get("limit")`,
				`strconv.Atoi`,
				`r.URL.Query().Get("offset")`,
				`r.URL.Query().Get("total")`,
				`strconv.ParseBool`,
			},
		},
		{
			name:          "DigitalOceanListOptions",
			repo:          "digitalocean/godo",
			source:        "godo.go:172 droplets.go:14",
			evidenceLevel: "url_tag_and_doc",
			src: `package godo

import (
	"net/http"
	"gollm/decide"
)

type ListOptions struct {
	// For paginated result sets, page of results to retrieve.
	Page int ` + "`url:\"page,omitempty\"`" + `

	// For paginated result sets, the number of results to include per page.
	PerPage int ` + "`url:\"per_page,omitempty\"`" + `

	// Whether App responses should include project_id fields. The field will be empty if false or if omitted.
	WithProjects bool ` + "`url:\"with_projects,omitempty\"`" + `
}

func ParseListDroplets(r *http.Request) (ListOptions, error) {
	return decide.Request[ListOptions](r, "GET /v2/droplets")
}`,
			wantByField: map[string]string{
				"Page":         "query",
				"PerPage":      "query",
				"WithProjects": "query",
			},
			wantSubs: []string{
				`r.URL.Query().Get("page")`,
				`strconv.Atoi`,
				`r.URL.Query().Get("per_page")`,
				`r.URL.Query().Get("with_projects")`,
				`strconv.ParseBool`,
			},
		},
		{
			name:          "DatabricksClusterPolicyPermissions",
			repo:          "databricks/databricks-sdk-go",
			source:        "service/compute/model.go:4091 service/compute/impl.go:95",
			evidenceLevel: "path_doc",
			src: `package compute

import (
	"net/http"
	"gollm/decide"
)

type GetClusterPolicyPermissionsRequest struct {
	// The cluster policy for which to get or manage permissions.
	// URL path parameter {id} formatted into /api/2.0/permissions/cluster-policies/%v.
	ClusterPolicyId string ` + "`json:\"-\" url:\"-\"`" + `
}

func ParseGetClusterPolicyPermissions(r *http.Request) (GetClusterPolicyPermissionsRequest, error) {
	return decide.Request[GetClusterPolicyPermissionsRequest](r, "GET /api/2.0/permissions/cluster-policies/{id}")
}`,
			wantByField: map[string]string{
				"ClusterPolicyId": "path:id",
			},
			wantSubs: []string{
				`r.PathValue("id")`,
			},
		},
		{
			name:          "HashiCorpConsulKVQueryOptions",
			repo:          "hashicorp/consul",
			source:        "api/api.go:114,876,881,897 api/kv.go:133",
			evidenceLevel: "query_and_header_doc",
			src: `package api

import (
	"net/http"
	"gollm/decide"
)

type QueryOptions struct {
	Key string

	// Providing a datacenter overwrites the DC provided by the Config.
	// Query string parameter set by setQueryOptions ("dc").
	Datacenter string

	// AllowStale allows any Consul server (non-leader) to service a read.
	// Query string parameter set by setQueryOptions ("stale").
	AllowStale bool

	// Token is used to provide a per-request ACL token which overrides the agent's default token.
	// Sent in HTTP request header X-Consul-Token.
	Token string
}

func ParseKVGet(r *http.Request) (QueryOptions, error) {
	return decide.Request[QueryOptions](r, "GET /v1/kv/{key}")
}`,
			wantByField: map[string]string{
				"Datacenter": "query",
				"AllowStale": "query",
				"Token":      "header",
			},
			wantSubs: []string{
				`r.PathValue("key")`,
				`r.URL.Query().Get("datacenter")`,
				`r.URL.Query().Get("allow_stale")`,
				`strconv.ParseBool`,
				`r.Header.Get("Token")`,
			},
		},
		{
			name:          "HashiCorpNomadJobsQueryOptions",
			repo:          "hashicorp/nomad",
			source:        "api/api.go:58,807 api/jobs.go:185",
			evidenceLevel: "query_and_header_doc",
			src: `package api

import (
	"net/http"
	"gollm/decide"
)

type QueryOptions struct {
	// Providing a datacenter overwrites the region provided by the Config.
	// Query string parameter for listing jobs.
	Region string

	// Namespace is the target namespace for the query.
	Namespace string

	// AllowStale allows any Nomad server (non-leader) to service a read.
	// Query string parameter on GET /v1/jobs.
	AllowStale bool

	// AuthToken is the secret ID of an ACL token.
	// Sent as HTTP request header X-Nomad-Token.
	AuthToken string
}

func ParseJobsList(r *http.Request) (QueryOptions, error) {
	return decide.Request[QueryOptions](r, "GET /v1/jobs")
}`,
			wantByField: map[string]string{
				"Region":     "query",
				"Namespace":  "query",
				"AllowStale": "query",
				"AuthToken":  "header",
			},
			wantSubs: []string{
				`r.URL.Query().Get("region")`,
				`r.URL.Query().Get("namespace")`,
				`r.URL.Query().Get("allow_stale")`,
				`strconv.ParseBool`,
				`r.Header.Get("Auth-Token")`,
			},
		},
		{
			name:          "MobyExecCreateRequest",
			repo:          "moby/moby",
			source:        "api/types/container/exec_create_request.go:5 client/container_exec.go:45",
			evidenceLevel: "json_body_doc",
			src: `package container

import (
	"net/http"
	"gollm/decide"
)

type ExecCreateRequest struct {
	ID string

	// User that will run the command. JSON request body field on POST /containers/{id}/exec.
	User string

	// Is the container in privileged mode. JSON request body field on POST /containers/{id}/exec.
	Privileged bool

	// Working directory. JSON request body field on POST /containers/{id}/exec.
	WorkingDir string
}

func ParseExecCreate(r *http.Request) (ExecCreateRequest, error) {
	return decide.Request[ExecCreateRequest](r, "POST /containers/{id}/exec")
}`,
			wantByField: map[string]string{
				"User":       "json_body",
				"Privileged": "json_body",
				"WorkingDir": "json_body",
			},
			wantSubs: []string{
				`r.PathValue("id")`,
				`json.NewDecoder(r.Body).Decode`,
			},
		},
		{
			name:          "GoGitLabListProjectIssuesOptions",
			repo:          "xanzy/go-gitlab",
			source:        "issues.go:302,346",
			evidenceLevel: "path_and_url_tag",
			src: `package gitlab

import (
	"net/http"
	"gollm/decide"
)

type ListProjectIssuesOptions struct {
	// ProjectID is substituted into the URL path parameter {id} in projects/%s/issues.
	ProjectID string

	State   string ` + "`url:\"state,omitempty\" json:\"state,omitempty\"`" + `
	OrderBy string ` + "`url:\"order_by,omitempty\" json:\"order_by,omitempty\"`" + `
}

func ParseListProjectIssues(r *http.Request) (ListProjectIssuesOptions, error) {
	return decide.Request[ListProjectIssuesOptions](r, "GET /projects/{id}/issues")
}`,
			wantByField: map[string]string{
				"ProjectID": "path:id",
				"State":     "query",
				"OrderBy":   "query",
			},
			wantSubs: []string{
				`r.PathValue("id")`,
				`r.URL.Query().Get("state")`,
				`r.URL.Query().Get("order_by")`,
			},
		},
		{
			name:             "ZeroEvidenceRequestFailClosed",
			repo:             "gollm/hell",
			source:           "request_realworld_test.go",
			evidenceLevel:    "zero_evidence",
			expectFailClosed: true,
			src: `package hell

import (
	"net/http"
	"gollm/decide"
)

type BareRequest struct {
	Foo string
	Bar int
}

func ParseBare(r *http.Request) (BareRequest, error) {
	return decide.Request[BareRequest](r, "POST /v1/items/{id}")
}`,
		},
	}
}

func TestRequestRealWorldOffline(t *testing.T) {
	for _, tc := range buildRequestRealWorldCases() {
		dec := &mockDecider{
			fn: func(state, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
				for field, want := range tc.wantByField {
					if strings.Contains(state, "."+field+" (") {
						return decision.ChoiceResult{Selected: want, Confidence: 0.95}, nil
					}
				}
				t.Fatalf("%s: unexpected request binding prompt: %s", tc.name, state)
				return decision.ChoiceResult{}, nil
			},
		}
		res, err := transpile.File(context.Background(), tc.name+".go", []byte(tc.src), transpile.Options{Decider: dec})
		if tc.expectFailClosed {
			if err == nil || !strings.Contains(err.Error(), "no evidence") {
				t.Fatalf("%s expected zero-evidence fail-closed, got: %v", tc.name, err)
			}
			if dec.calls.Load() != 0 {
				t.Fatalf("%s should fail closed before calling model (calls=%d)", tc.name, dec.calls.Load())
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s failed offline transpile: %v", tc.name, err)
		}
		if dec.calls.Load() == 0 {
			t.Fatalf("%s made 0 model calls; expected non-deterministic COBA request binding", tc.name)
		}
		got := string(res.GoSource)
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, sub) {
				t.Fatalf("%s missing %q in emitted Go:\n%s", tc.name, sub, got)
			}
		}
	}
}

func TestLiveRequestRealWorld(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live decide.Request real-world benchmark")
	}
	ctx := context.Background()
	t.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	passed, failClosed, wrong := 0, 0, 0
	for _, tc := range buildRequestRealWorldCases() {
		res, err := transpile.File(ctx, tc.name+".go", []byte(tc.src), transpile.Options{
			Model:         "coba:1b",
			MinConfidence: 0.70,
			MinMargin:     0.40,
		})
		if err != nil {
			failClosed++
			t.Logf("[FAIL_CLOSED] [%-20s] %s (%s)", tc.evidenceLevel, tc.name, tc.repo)
			continue
		}
		got := string(res.GoSource)
		if !tc.expectFailClosed && matchesAll(got, tc.wantSubs) {
			passed++
			t.Logf("[PASS       ] [%-20s] %s (%s)", tc.evidenceLevel, tc.name, tc.repo)
		} else {
			wrong++
			t.Logf("[WRONG      ] [%-20s] %s (%s)\n%s", tc.evidenceLevel, tc.name, tc.repo, got)
		}
	}
	t.Logf("LIVE REQUEST SUMMARY: pass=%d fail_closed=%d wrong=%d (total=%d)", passed, failClosed, wrong, passed+failClosed+wrong)
	if wrong > 0 {
		t.Fatalf("expected 0 wrong emissions, got %d", wrong)
	}
}
