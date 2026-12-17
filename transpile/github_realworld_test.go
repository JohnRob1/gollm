package transpile_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gollm/decision"
	"gollm/decision/noul"
	"gollm/transpile"
)

type ghRealCase struct {
	id       int
	repo     string
	source   string
	url      string
	name     string
	src      string
	wantSubs []string
}

func buildGitHubRealWorld100() []ghRealCase {
	all := make([]ghRealCase, 0, 100)
	all = append(all, buildGitHubRealWorld25()...)
	all = append(all, buildGitHubRealWorldExtra()...)
	return all
}

func buildGitHubRealWorld25() []ghRealCase {
	return []ghRealCase{
		// 1. google/go-github — github/git_commits.go:139 (CreateCommit, with semantic CommitID)
		{
			id: 1, repo: "google/go-github", source: "github/git_commits.go:139",
			url:  "https://github.com/google/go-github/blob/master/github/git_commits.go#L139",
			name: "CreateCommit (struct + slice + ptr)",
			src: `package p
type CommitID string
type WebURL string
type CommitAuthor struct { Name, Email string }
type Tree struct { URL WebURL; SHA CommitID }
type Commit struct { HTMLURL *WebURL; Message *string; SHA *CommitID; Author, Committer *CommitAuthor; Tree *Tree; Parents []*Commit }
type CreateCommitBody struct { Author, Committer *CommitAuthor; Message *string; Tree *CommitID; Parents []CommitID }
func AssembleCommit(c Commit) CreateCommitBody {
	return CreateCommitBody{
		Author:    c.Author,
		Committer: c.Committer,
		Message:   c.Message,
		Tree:      from c.Tree,
		Parents:   from c.Parents,
	}
}`,
			wantSubs: []string{"c.Tree.SHA", "*item.SHA", "make([]CommitID, len(c.Parents))"},
		},
		// 2. go-gitea/gitea — services/convert/convert.go:38 (ToEmail, with real upstream doc comments)
		{
			id: 2, repo: "go-gitea/gitea", source: "services/convert/convert.go:38",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L38",
			name: "ToEmail (bool renamed fields)",
			src: `package p
type EmailAddress struct {
	Email       string
	IsActivated bool // whether the email address has been verified
	IsPrimary   bool // whether this is the user's primary email
}
type APIEmail struct {
	Email    string
	Verified bool
	Primary  bool
}
func ToEmail(e EmailAddress) APIEmail { return APIEmail from e }`,
			wantSubs: []string{"Email: e.Email", "Verified: e.IsActivated", "Primary: e.IsPrimary"},
		},
		// 3. go-gitea/gitea — services/convert/convert.go:47 (ToEmailSearch, with real upstream doc comments)
		{
			id: 3, repo: "go-gitea/gitea", source: "services/convert/convert.go:47",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L47",
			name: "ToEmailSearch (4 renamed fields, string+bool+int64)",
			src: `package p
type SearchEmailResult struct {
	UID         int64  // user ID owning the email
	Email       string
	Name        string // username of the owner
	IsActivated bool   // whether the email address has been verified
	IsPrimary   bool   // whether this is the primary email
}
type APIEmail struct { Email, UserName string; UserID int64; Verified, Primary bool }
func ToEmailSearch(e SearchEmailResult) APIEmail { return APIEmail from e }`,
			wantSubs: []string{"Email: e.Email", "UserName: e.Name", "UserID: e.UID", "Verified: e.IsActivated", "Primary: e.IsPrimary"},
		},
		// 4. go-gitea/gitea — services/convert/convert.go:114 (getAllowListUserNames)
		{
			id: 4, repo: "go-gitea/gitea", source: "services/convert/convert.go:114",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L114",
			name: "getAllowListUserNames (int64 map index)",
			src: `package p
type User struct { Name, Email string; ID int64 }
func IndexUsers(users []*User) map[int64]*User {
	usersByID := map[int64]*User from users
	return usersByID
}`,
			wantSubs: []string{"make(map[int64]*User, len(users))", "[item.ID] = item"},
		},
		// 5. go-gitea/gitea — services/convert/convert.go:271 (ToPublicKey, with real upstream doc comments)
		{
			id: 5, repo: "go-gitea/gitea", source: "services/convert/convert.go:271",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L271",
			name: "ToPublicKey (renamed Key<-Content, Title<-Name + override)",
			src: `package p
type PublicKey struct {
	ID          int64
	Name        string // display title of the SSH key
	Fingerprint string // SHA256 fingerprint
	Content     string // raw public key material
}
type APIPublicKey struct { ID int64; Key, URL, Title, Fingerprint string }
func ToPublicKey(apiLink string, key PublicKey) APIPublicKey {
	return APIPublicKey from key {
		URL: apiLink,
	}
}`,
			wantSubs: []string{"ID: key.ID", "Key: key.Content", "Title: key.Name", "Fingerprint: key.Fingerprint", "URL: apiLink"},
		},
		// 6. go-gitea/gitea — services/convert/convert.go:284 (ToGPGKey subkeys)
		{
			id: 6, repo: "go-gitea/gitea", source: "services/convert/convert.go:284",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L284",
			name: "ToGPGKey subkeys (slice adapt with PublicKey<-Content)",
			src: `package p
type GPGKey struct { ID, PrimaryKeyID int64; KeyID, Content string; CanSign, CanEncryptComms, CanEncryptStorage, Verified bool }
type APIGPGKey struct { ID, PrimaryKeyID int64; KeyID, PublicKey string; CanSign, CanEncryptComms, CanEncryptStorage, Verified bool }
func ToSubkeys(subs []GPGKey) []APIGPGKey { return []APIGPGKey from subs }`,
			wantSubs: []string{"make([]APIGPGKey, len(subs))", "PublicKey: item.Content", "CanSign: item.CanSign", "Verified: item.Verified"},
		},
		// 7. go-gitea/gitea — services/convert/attachment.go:33 (toAttachments)
		{
			id: 7, repo: "go-gitea/gitea", source: "services/convert/attachment.go:33",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/attachment.go#L33",
			name: "toAttachments (slice adapt + computed overrides)",
			src: `package p
type Attachment struct { ID, DownloadCount, Size int64; Name, UUID, HashSHA256 string }
type APIAttachment struct { ID, DownloadCount, Size int64; Name, UUID, Digest, DownloadURL string }
func ToAPIAttachments(baseURL string, attachments []Attachment) []APIAttachment {
	return []APIAttachment from attachments {
		Digest:      "sha256:" + item.HashSHA256,
		DownloadURL: baseURL + "/" + item.UUID,
	}
}`,
			wantSubs: []string{"make([]APIAttachment, len(attachments))", "ID: item.ID", "Name: item.Name", "UUID: item.UUID", "Digest: \"sha256:\" + item.HashSHA256"},
		},
		// 8. go-gitea/gitea — services/convert/package.go:45 (ToPackageFile multi-hop)
		{
			id: 8, repo: "go-gitea/gitea", source: "services/convert/package.go:45",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/package.go#L45",
			name: "ToPackageFile (multi-hop nested File + Blob flattening)",
			src: `package p
type PkgFile struct { ID int64; Name string }
type PkgBlob struct { Size int64; HashMD5, HashSHA1, HashSHA256, HashSHA512 string }
type PackageFileDescriptor struct { File PkgFile; Blob PkgBlob }
type APIPackageFile struct { ID, Size int64; Name, HashMD5, HashSHA1, HashSHA256, HashSHA512 string }
func ToPackageFile(pfd PackageFileDescriptor) APIPackageFile { return APIPackageFile from pfd }`,
			wantSubs: []string{"ID: pfd.File.ID", "Size: pfd.Blob.Size", "Name: pfd.File.Name", "HashSHA256: pfd.Blob.HashSHA256"},
		},
		// 9. go-gitea/gitea — services/convert/action.go:544 (ToActionArtifact)
		{
			id: 9, repo: "go-gitea/gitea", source: "services/convert/action.go:544",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/action.go#L544",
			name: "ToActionArtifact (renamed Name<-ArtifactName, SizeInBytes<-FileSize)",
			src: `package p
type ActionArtifact struct { ID, FileSize int64; ArtifactName, StoragePath string }
type APIActionArtifact struct { ID, SizeInBytes int64; Name, URL string }
func ToActionArtifact(url string, art ActionArtifact) APIActionArtifact {
	return APIActionArtifact from art {
		URL: url,
	}
}`,
			wantSubs: []string{"ID: art.ID", "SizeInBytes: art.FileSize", "Name: art.ArtifactName", "URL: url"},
		},
		// 10. go-gitea/gitea — services/convert/action.go:565 (ToActionRunner)
		{
			id: 10, repo: "go-gitea/gitea", source: "services/convert/action.go:565",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/action.go#L565",
			name: "ToActionRunner (RunnerGroupID<-GroupID, Disabled<-IsDisabled)",
			src: `package p
type ActionRunner struct { ID, GroupID int64; Name, Description string; IsDisabled, Ephemeral bool }
type APIActionRunner struct { ID, RunnerGroupID int64; Name, Status string; Disabled, Ephemeral bool }
func ToActionRunner(apiStatus string, runner ActionRunner) APIActionRunner {
	return APIActionRunner from runner {
		Status: apiStatus,
	}
}`,
			wantSubs: []string{"ID: runner.ID", "RunnerGroupID: runner.GroupID", "Name: runner.Name", "Disabled: runner.IsDisabled", "Ephemeral: runner.Ephemeral"},
		},
		// 11. go-gitea/gitea — services/convert/git_commit.go:25 (ToCommitUser)
		{
			id: 11, repo: "go-gitea/gitea", source: "services/convert/git_commit.go:25",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/git_commit.go#L25",
			name: "ToCommitUser (Signature -> Identity)",
			src: `package p
type Signature struct { Name, Email, When string }
type Identity struct { Name, Email string }
func ToIdentity(sig Signature) Identity { return Identity from sig }`,
			wantSubs: []string{"Name: sig.Name", "Email: sig.Email"},
		},
		// 12. cli/cli — api/queries_issue.go:139 (Assignees.Logins)
		{
			id: 12, repo: "cli/cli", source: "api/queries_issue.go:139",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L139",
			name: "Assignees.Logins (slice field projection)",
			src: `package p
type GitHubUser struct { ID, Name, Login string }
func Logins(nodes []GitHubUser) []string {
	logins := []string from nodes
	return logins
}`,
			wantSubs: []string{"make([]string, len(nodes))", "item.Login"},
		},
		// 13. cli/cli — api/queries_issue.go:152 (AssignedActors.Logins)
		{
			id: 13, repo: "cli/cli", source: "api/queries_issue.go:152",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L152",
			name: "AssignedActors.Logins (slice field projection)",
			src: `package p
type Actor struct { ID, Typename, Login string }
func ActorLogins(nodes []Actor) []string {
	logins := []string from nodes
	return logins
}`,
			wantSubs: []string{"make([]string, len(nodes))", "item.Login"},
		},
		// 14. cli/cli — api/queries_issue.go:207 (Labels.Names)
		{
			id: 14, repo: "cli/cli", source: "api/queries_issue.go:207",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L207",
			name: "Labels.Names (slice field projection)",
			src: `package p
type IssueLabel struct { ID, Description, Color, Name string }
func LabelNames(nodes []IssueLabel) []string {
	names := []string from nodes
	return names
}`,
			wantSubs: []string{"make([]string, len(nodes))", "item.Name"},
		},
		// 15. cli/cli — api/queries_issue.go:250 (ProjectCards.ProjectNames, 2-hop slice)
		{
			id: 15, repo: "cli/cli", source: "api/queries_issue.go:250",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L250",
			name: "ProjectCards.ProjectNames (2-hop slice projection)",
			src: `package p
type Project struct { ID, Name string }
type ProjectInfo struct { CardID string; Project Project }
func ProjectNames(nodes []*ProjectInfo) []string {
	projectNames := []string from nodes
	return projectNames
}`,
			wantSubs: []string{"make([]string, len(nodes))", "item.Project.Name"},
		},
		// 16. cli/cli — api/queries_issue.go:258 (ProjectItems.ProjectTitles, 2-hop slice)
		{
			id: 16, repo: "cli/cli", source: "api/queries_issue.go:258",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L258",
			name: "ProjectItems.ProjectTitles (2-hop slice projection)",
			src: `package p
type ProjectV2 struct { ID, Title string }
type ProjectV2Item struct { ItemID string; Project ProjectV2 }
func ProjectTitles(nodes []*ProjectV2Item) []string {
	projectTitles := []string from nodes
	return projectTitles
}`,
			wantSubs: []string{"make([]string, len(nodes))", "item.Project.Title"},
		},
		// 17. kubernetes/kubernetes — pkg/controller/statefulset/stateful_set_utils.go:153
		{
			id: 17, repo: "kubernetes/kubernetes", source: "pkg/controller/statefulset/stateful_set_utils.go:153",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/controller/statefulset/stateful_set_utils.go#L153",
			name: "storageMatches (Volume slice -> map by Name)",
			src: `package p
type Volume struct { Driver, Path, Name string }
func IndexVolumes(vols []Volume) map[string]Volume {
	volumesByName := map[string]Volume from vols
	return volumesByName
}`,
			wantSubs: []string{"make(map[string]Volume, len(vols))", "[item.Name] = item"},
		},
		// 18. kubernetes/kubernetes — pkg/controller/deployment/util/deployment_util.go:160
		{
			id: 18, repo: "kubernetes/kubernetes", source: "pkg/controller/deployment/util/deployment_util.go:160",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/controller/deployment/util/deployment_util.go#L160",
			name: "ReplicaSetToDeploymentCondition (struct adapt + override)",
			src: `package p
type ReplicaSetCondition struct { Type, Status, Reason, Message, LastTransitionTime string }
type DeploymentCondition struct { Type, Status, Reason, Message, LastTransitionTime, LastUpdateTime string }
func ToDeploymentCondition(cond ReplicaSetCondition) DeploymentCondition {
	return DeploymentCondition from cond {
		LastUpdateTime: cond.LastTransitionTime,
	}
}`,
			wantSubs: []string{"Type: cond.Type", "Status: cond.Status", "Reason: cond.Reason", "Message: cond.Message", "LastUpdateTime: cond.LastTransitionTime"},
		},
		// 19. prometheus/prometheus — web/api/v1/api.go:2113 (rulesAlertsToAPIAlerts)
		{
			id: 19, repo: "prometheus/prometheus", source: "web/api/v1/api.go:2113",
			url:  "https://github.com/prometheus/prometheus/blob/main/web/api/v1/api.go#L2113",
			name: "rulesAlertsToAPIAlerts (slice adapt + ptr wrap + overrides)",
			src: `package p
type RulesAlert struct { Labels, Annotations, ActiveAt string; Value float64 }
type APIAlert struct { Labels, Annotations, State, Value string; ActiveAt *string }
func ToAPIAlerts(alerts []*RulesAlert) []APIAlert {
	return []APIAlert from alerts {
		State: "firing",
		Value: "1",
	}
}`,
			wantSubs: []string{"make([]APIAlert, len(alerts))", "Labels: item.Labels", "Annotations: item.Annotations", "ActiveAt: &_ptr"},
		},
		// 20. kubernetes/kubernetes — pkg/controller/statefulset/stateful_set_utils.go:400
		{
			id: 20, repo: "kubernetes/kubernetes", source: "pkg/controller/statefulset/stateful_set_utils.go:400",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/controller/statefulset/stateful_set_utils.go#L400",
			name: "getPersistentVolumeClaims (nested ObjectMeta.Name map index)",
			src: `package p
type ObjectMeta struct { Namespace, UID, Name string }
type PVC struct { StorageClass string; Meta ObjectMeta }
func IndexClaims(claims []PVC) map[string]PVC {
	claimsByName := map[string]PVC from claims
	return claimsByName
}`,
			wantSubs: []string{"make(map[string]PVC, len(claims))", "[item.Meta.Name] = item"},
		},
		// 21. go-gitea/gitea — services/convert/action.go:557 (ActionWorkflowRun)
		{
			id: 21, repo: "go-gitea/gitea", source: "services/convert/action.go:557",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/action.go#L557",
			name: "ActionWorkflowRun from ActionArtifact (3 renamed fields)",
			src: `package p
type ActionArtifact struct { RunID, RepoID int64; ArtifactName, CommitSHA string }
type ActionWorkflowRun struct { ID, RepositoryID int64; HeadSha string }
func ToWorkflowRun(art ActionArtifact) ActionWorkflowRun { return ActionWorkflowRun from art }`,
			wantSubs: []string{"ID: art.RunID", "RepositoryID: art.RepoID", "HeadSha: art.CommitSHA"},
		},
		// 22. cli/cli — api/queries_issue.go (index GitHubUsers by Login)
		{
			id: 22, repo: "cli/cli", source: "api/queries_issue.go:135",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L135",
			name: "usersByLogin (GitHubUser slice -> map by Login)",
			src: `package p
type GitHubUser struct { ID, Name, Login string }
func IndexByLogin(users []GitHubUser) map[string]GitHubUser {
	usersByLogin := map[string]GitHubUser from users
	return usersByLogin
}`,
			wantSubs: []string{"make(map[string]GitHubUser, len(users))", "[item.Login] = item"},
		},
		// 23. cli/cli — api/queries_issue.go (index IssueLabels by Name)
		{
			id: 23, repo: "cli/cli", source: "api/queries_issue.go:203",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L203",
			name: "labelsByName (IssueLabel slice -> map by Name)",
			src: `package p
type IssueLabel struct { ID, Description, Color, Name string }
func IndexLabels(labels []IssueLabel) map[string]IssueLabel {
	labelsByName := map[string]IssueLabel from labels
	return labelsByName
}`,
			wantSubs: []string{"make(map[string]IssueLabel, len(labels))", "[item.Name] = item"},
		},
		// 24. google/go-github — github/git_trees.go:149 (index TreeEntry by Path)
		{
			id: 24, repo: "google/go-github", source: "github/git_trees.go:149",
			url:  "https://github.com/google/go-github/blob/master/github/git_trees.go#L149",
			name: "entriesByPath (TreeEntry slice -> map by Path)",
			src: `package p
type TreeEntry struct { Mode, Type, SHA, Content, Path string }
func IndexTreeEntries(entries []*TreeEntry) map[string]*TreeEntry {
	entriesByPath := map[string]*TreeEntry from entries
	return entriesByPath
}`,
			wantSubs: []string{"make(map[string]*TreeEntry, len(entries))", "[item.Path] = item"},
		},
		// 25. go-gitea/gitea — services/convert/convert.go:38 (index + adapt Emails, with upstream doc comments)
		{
			id: 25, repo: "go-gitea/gitea", source: "services/convert/convert.go:38",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L38",
			name: "emailsByAddress (index + ToEmail bool adapt)",
			src: `package p
type EmailAddress struct {
	Email       string
	IsActivated bool // whether the email address has been verified
	IsPrimary   bool // whether this is the user's primary email
}
type APIEmail struct { Email string; Verified, Primary bool }
func IndexEmails(emails []EmailAddress) map[string]APIEmail {
	emailsByEmail := map[string]APIEmail from emails
	return emailsByEmail
}`,
			wantSubs: []string{"make(map[string]APIEmail, len(emails))", "[item.Email] = APIEmail{", "Verified: item.IsActivated", "Primary: item.IsPrimary"},
		},
		// 26. kubernetes/kubernetes — pkg/controller/podgc (index Pods by UID)
		{
			id: 26, repo: "kubernetes/kubernetes", source: "pkg/controller/podgc/gc_controller.go:148",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/controller/podgc/gc_controller.go#L148",
			name: "podsByUID (nested ObjectMeta.UID map index)",
			src: `package p
type ObjectMeta struct { Name, Namespace, UID string }
type Pod struct { Phase string; Meta ObjectMeta }
func IndexPodsByUID(pods []Pod) map[string]Pod {
	podsByUID := map[string]Pod from pods
	return podsByUID
}`,
			wantSubs: []string{"make(map[string]Pod, len(pods))", "[item.Meta.UID] = item"},
		},
		// 27. kubernetes/kubernetes — pkg/scheduler (index Nodes by Name)
		{
			id: 27, repo: "kubernetes/kubernetes", source: "pkg/scheduler/framework/types.go:295",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/scheduler/framework/types.go#L295",
			name: "nodesByName (Node slice -> map by Name)",
			src: `package p
type Node struct { Zone, InstanceType, Name string }
func IndexNodes(nodes []*Node) map[string]*Node {
	nodesByName := map[string]*Node from nodes
	return nodesByName
}`,
			wantSubs: []string{"make(map[string]*Node, len(nodes))", "[item.Name] = item"},
		},
		// 28. tailscale/tailscale — ipn/ipnstate (index PeerStatus by HostName)
		{
			id: 28, repo: "tailscale/tailscale", source: "ipn/ipnstate/ipnstate.go:248",
			url:  "https://github.com/tailscale/tailscale/blob/main/ipn/ipnstate/ipnstate.go#L248",
			name: "peersByHostname (PeerStatus slice -> map by HostName)",
			src: `package p
type PeerStatus struct { OS, DNSName, PublicKey, HostName string }
func IndexPeers(peers []PeerStatus) map[string]PeerStatus {
	peersByHostname := map[string]PeerStatus from peers
	return peersByHostname
}`,
			wantSubs: []string{"make(map[string]PeerStatus, len(peers))", "[item.HostName] = item"},
		},
		// 29. tailscale/tailscale — ipn/ipnstate (project PeerStatus DNSNames)
		{
			id: 29, repo: "tailscale/tailscale", source: "ipn/ipnstate/ipnstate.go:248",
			url:  "https://github.com/tailscale/tailscale/blob/main/ipn/ipnstate/ipnstate.go#L248",
			name: "peerDNSNames (slice field projection)",
			src: `package p
type PeerStatus struct { OS, PublicKey, HostName, DNSName string }
func PeerDNSNames(peers []PeerStatus) []string {
	dnsNames := []string from peers
	return dnsNames
}`,
			wantSubs: []string{"make([]string, len(peers))", "item.DNSName"},
		},
		// 30. prometheus/prometheus — scrape/target (index Targets by ScrapeURL)
		{
			id: 30, repo: "prometheus/prometheus", source: "scrape/target.go:63",
			url:  "https://github.com/prometheus/prometheus/blob/main/scrape/target.go#L63",
			name: "targetsByURL (Target slice -> map by ScrapeURL)",
			src: `package p
type Target struct { Pool, Health, LastError, ScrapeURL string }
func IndexTargets(targets []Target) map[string]Target {
	targetsByURL := map[string]Target from targets
	return targetsByURL
}`,
			wantSubs: []string{"make(map[string]Target, len(targets))", "[item.ScrapeURL] = item"},
		},
	}
}

// TestGoplsHoverLive verifies that gopls starts cleanly and serves hover docs.
func TestGoplsHoverLive(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live gopls test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cl, err := transpile.StartGopls(ctx, "..")
	if err != nil {
		t.Fatalf("StartGopls failed: %v", err)
	}
	if cl == nil {
		t.Skip("gopls not installed")
	}
	defer cl.Close()
	t.Log("gopls LSP server initialized and shut down cleanly")
}

// runGitHubSuite runs real-world GitHub cases with either DisableContext=true (No-LSP)
// or DisableContext=false (With AST/LSP Context) and returns (passed, wrong, rejected, duration).
func runGitHubSuite(t *testing.T, ctx context.Context, cases []ghRealCase, disableCtx bool) (int, int, int, time.Duration) {
	t.Helper()
	os.Setenv("GOLLM_HTTP_MODEL", "coba:68m-ternary")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	t1Start := time.Now()
	t1Pass, t1Wrong := 0, 0
	caseLocks := make([]*transpile.Lockfile, len(cases))
	var escalated []int

	for i, tc := range cases {
		lf := transpile.NewLockfile()
		caseLocks[i] = lf
		res, err := transpile.File(ctx, fmt.Sprintf("gh%d.gollm", tc.id), []byte(tc.src), transpile.Options{
			Model:          "coba:68m-ternary",
			Lockfile:       lf,
			MinConfidence:  0.55,
			MinMargin:      0.40,
			DisableContext: disableCtx,
		})
		if err != nil {
			escalated = append(escalated, i)
			continue
		}
		got := string(res.GoSource)
		ok := true
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, sub) {
				ok = false
				t.Logf("  [T1-WRONG disableCtx=%v] #%02d %s missing %q", disableCtx, tc.id, tc.name, sub)
				break
			}
		}
		if ok {
			t1Pass++
		} else {
			t1Wrong++
		}
	}
	t1Dur := time.Since(t1Start)

	t2Pass, t2Wrong, t2Rej := 0, 0, 0
	var t2Dur time.Duration
	if len(escalated) > 0 {
		os.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
		_, _ = noul.Noul(ctx, "warmup", "warmup")
		t2Start := time.Now()
		for _, idx := range escalated {
			tc := cases[idx]
			res, err := transpile.File(ctx, fmt.Sprintf("gh%d.gollm", tc.id), []byte(tc.src), transpile.Options{
				Model:          "coba:1b",
				Lockfile:       caseLocks[idx],
				MinConfidence:  0.55,
				MinMargin:      0.40,
				DisableContext: disableCtx,
			})
			if err != nil {
				t2Rej++
				t.Logf("  [T2-REJ   disableCtx=%v] #%02d %s -> %s", disableCtx, tc.id, tc.name, strings.SplitN(err.Error(), "\n", 2)[0])
				continue
			}
			got := string(res.GoSource)
			ok := true
			for _, sub := range tc.wantSubs {
				if !strings.Contains(got, sub) {
					ok = false
					t.Logf("  [T2-WRONG disableCtx=%v] #%02d %s missing %q", disableCtx, tc.id, tc.name, sub)
					break
				}
			}
			if ok {
				t2Pass++
			} else {
				t2Wrong++
			}
		}
		t2Dur = time.Since(t2Start)
	}
	return t1Pass + t2Pass, t1Wrong + t2Wrong, t2Rej, t1Dur + t2Dur
}

// TestLiveGitHubRealWorldAB compares No-Context vs With-Context (AST/LSP doc comments)
// across all 100 real-world GitHub production examples.
// Run with: GOLLM_LIVE=1 go test -v -count=1 -run 'TestGoplsHoverLive|TestLiveGitHubRealWorldAB' ./transpile
func TestLiveGitHubRealWorldAB(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run real-world GitHub A/B benchmark")
	}
	ctx := context.Background()
	cases := buildGitHubRealWorld100()

	pNo, wNo, rNo, dNo := runGitHubSuite(t, ctx, cases, true)
	pYes, wYes, rYes, dYes := runGitHubSuite(t, ctx, cases, false)

	t.Logf("ARM A (No-LSP Context):   passed=%d/%d (%.1f%%) wrong=%d rejected=%d time=%v",
		pNo, len(cases), float64(pNo)/float64(len(cases))*100, wNo, rNo, dNo.Round(time.Millisecond))
	t.Logf("ARM B (With-LSP Context): passed=%d/%d (%.1f%%) wrong=%d rejected=%d time=%v",
		pYes, len(cases), float64(pYes)/float64(len(cases))*100, wYes, rYes, dYes.Round(time.Millisecond))
}

// TestLiveGitHubRealWorld25 runs 25 real-world Go examples adapted directly from
// google/go-github, go-gitea/gitea, cli/cli, kubernetes/kubernetes, and prometheus/prometheus.
// Run with: GOLLM_LIVE=1 go test -v -count=1 -run TestLiveGitHubRealWorld25 ./transpile
func TestLiveGitHubRealWorld25(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run 25-case real-world GitHub benchmark")
	}

	ctx := context.Background()
	os.Setenv("GOLLM_HTTP_MODEL", "coba:68m-ternary")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	cases := buildGitHubRealWorld25()
	if len(cases) < 25 {
		t.Fatalf("expected >= 25 cases, got %d", len(cases))
	}

	t1Start := time.Now()
	t1Pass, t1Wrong := 0, 0
	caseLocks := make([]*transpile.Lockfile, len(cases))
	var escalated []int

	for i, tc := range cases {
		lf := transpile.NewLockfile()
		caseLocks[i] = lf
		res, err := transpile.File(ctx, fmt.Sprintf("gh%d.gollm", tc.id), []byte(tc.src), transpile.Options{
			Model:         "coba:68m-ternary",
			Lockfile:      lf,
			MinConfidence: 0.55,
			MinMargin:     0.40,
		})
		if err != nil {
			escalated = append(escalated, i)
			continue
		}
		got := string(res.GoSource)
		ok := true
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, sub) {
				ok = false
				t.Logf("[T1-WRONG] #%d (%s) %s missing %q", tc.id, tc.repo, tc.name, sub)
				break
			}
		}
		if ok {
			t1Pass++
			t.Logf("[T1-PASS ] #%02d %-22s %s", tc.id, tc.repo, tc.name)
		} else {
			t1Wrong++
		}
	}
	t1Dur := time.Since(t1Start)

	t2Pass, t2Wrong, t2Rej := 0, 0, 0
	var t2Dur time.Duration
	if len(escalated) > 0 {
		os.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
		_, _ = noul.Noul(ctx, "warmup", "warmup")
		t2Start := time.Now()
		for _, idx := range escalated {
			tc := cases[idx]
			res, err := transpile.File(ctx, fmt.Sprintf("gh%d.gollm", tc.id), []byte(tc.src), transpile.Options{
				Model:         "coba:1b",
				Lockfile:      caseLocks[idx],
				MinConfidence: 0.55,
				MinMargin:     0.40,
			})
			if err != nil {
				t2Rej++
				t.Logf("[T2-REJ  ] #%02d %-22s %s -> %s", tc.id, tc.repo, tc.name, strings.SplitN(err.Error(), "\n", 2)[0])
				continue
			}
			got := string(res.GoSource)
			ok := true
			for _, sub := range tc.wantSubs {
				if !strings.Contains(got, sub) {
					ok = false
					t.Logf("[T2-WRONG] #%02d (%s) %s missing %q", tc.id, tc.repo, tc.name, sub)
					break
				}
			}
			if ok {
				t2Pass++
				t.Logf("[T2-PASS ] #%02d %-22s %s", tc.id, tc.repo, tc.name)
			} else {
				t2Wrong++
			}
		}
		t2Dur = time.Since(t2Start)
	}

	totPass := t1Pass + t2Pass
	totWrong := t1Wrong + t2Wrong
	prec := 100.0
	if totPass+totWrong > 0 {
		prec = float64(totPass) / float64(totPass+totWrong) * 100
	}
	t.Logf("TIER 1 (coba:68m-ternary): pass=%d/25 wrong=%d escalated=%d time=%v", t1Pass, t1Wrong, len(escalated), t1Dur.Round(time.Millisecond))
	t.Logf("TIER 2 (coba:1b):          rescued=%d wrong=%d rejected=%d time=%v", t2Pass, t2Wrong, t2Rej, t2Dur.Round(time.Millisecond))
	t.Logf("GITHUB REAL-WORLD 25:      passed=%d/25 (%.1f%%) wrong=%d precision=%.2f%% total_time=%v",
		totPass, float64(totPass)/25*100, totWrong, prec, (t1Dur + t2Dur).Round(time.Millisecond))
}

// TestGitHubRealWorld100Metadata verifies offline that buildGitHubRealWorld100()
// contains exactly 100 unique cases with valid GitHub URLs and that every case
// lowers, parses, typechecks, and emits valid go/types-verified Go matching wantSubs.
func TestGitHubRealWorld100Metadata(t *testing.T) {
	cases := buildGitHubRealWorld100()
	if len(cases) != 100 {
		t.Fatalf("expected exactly 100 cases, got %d", len(cases))
	}

	seenIDs := make(map[int]string, 100)
	seenNames := make(map[string]int, 100)
	for _, tc := range cases {
		if tc.id < 1 || tc.id > 100 {
			t.Fatalf("case %q has out-of-range id %d (want 1..100)", tc.name, tc.id)
		}
		if prev, dup := seenIDs[tc.id]; dup {
			t.Fatalf("duplicate case id %d: %q and %q", tc.id, prev, tc.name)
		}
		seenIDs[tc.id] = tc.name

		if prevID, dup := seenNames[tc.name]; dup {
			t.Fatalf("duplicate case name %q (ids %d and %d)", tc.name, prevID, tc.id)
		}
		seenNames[tc.name] = tc.id

		if strings.TrimSpace(tc.repo) == "" {
			t.Fatalf("case #%d (%s) has empty repo", tc.id, tc.name)
		}
		if strings.TrimSpace(tc.source) == "" {
			t.Fatalf("case #%d (%s) has empty source", tc.id, tc.name)
		}
		if !strings.HasPrefix(tc.url, "https://github.com/") {
			t.Fatalf("case #%d (%s) has invalid url %q (must start with https://github.com/)", tc.id, tc.name, tc.url)
		}
		if len(tc.wantSubs) == 0 {
			t.Fatalf("case #%d (%s) has empty wantSubs", tc.id, tc.name)
		}

		// Verify offline transpilation (lowerSource -> parser -> go/types -> emit -> verifyPlainGo).
		dec := &mockDecider{
			fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
				selected := pickOptionFromWantSubs(state, options, tc.wantSubs)
				return decision.ChoiceResult{Selected: selected, Confidence: 0.95}, nil
			},
		}
		res, err := transpile.File(context.Background(), fmt.Sprintf("gh%d.gollm", tc.id), []byte(tc.src), transpile.Options{
			Decider: dec,
		})
		if err != nil {
			t.Fatalf("case #%d (%s) failed offline transpile: %v", tc.id, tc.name, err)
		}
		got := collapseTestWS(string(res.GoSource))
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, collapseTestWS(sub)) {
				t.Fatalf("case #%d (%s) emitted Go missing %q\n--- emitted ---\n%s", tc.id, tc.name, sub, string(res.GoSource))
			}
		}
	}

	for id := 1; id <= 100; id++ {
		if _, ok := seenIDs[id]; !ok {
			t.Fatalf("missing case id %d", id)
		}
	}
}

func collapseTestWS(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func pickOptionFromWantSubs(state string, options []decision.Option, wantSubs []string) string {
	phrase := state
	if _, after, ok := strings.Cut(phrase, "Target field: "); ok {
		phrase = after
	} else {
		phrase = strings.TrimPrefix(phrase, "We need a value for: ")
	}
	if idx := strings.Index(phrase, " ("); idx >= 0 {
		phrase = phrase[:idx]
	}
	phrase = strings.TrimSuffix(phrase, ".")
	normPhrase := strings.ToLower(strings.ReplaceAll(phrase, " ", ""))

	// Pass 1a: exact field-name match against target phrase.
	for _, sub := range wantSubs {
		colon := strings.IndexByte(sub, ':')
		if colon <= 0 {
			continue
		}
		lhs := strings.ToLower(strings.TrimSpace(sub[:colon]))
		rhs := strings.TrimSpace(sub[colon+1:])
		if lhs == normPhrase {
			best := ""
			for _, o := range options {
				if strings.HasSuffix(rhs, "."+o.Label) || strings.Contains(rhs, o.Label) {
					if len(o.Label) > len(best) {
						best = o.Label
					}
				}
			}
			if best != "" {
				return best
			}
			if strings.Contains(rhs, "_ptr") {
				for _, ptrSub := range wantSubs {
					if strings.Contains(ptrSub, "_ptr") && strings.Contains(ptrSub, ":=") {
						for _, o := range options {
							if (strings.HasSuffix(ptrSub, "."+o.Label) || strings.Contains(ptrSub, o.Label)) && len(o.Label) > len(best) {
								best = o.Label
							}
						}
					}
				}
				if best != "" {
					return best
				}
			}
		}
	}

	// Pass 1b: partial field-name match (e.g. "actionworkflowrunid" vs "id"),
	// avoiding short 2-char phrase false positives against longer lhs like "customerid".
	for _, sub := range wantSubs {
		colon := strings.IndexByte(sub, ':')
		if colon <= 0 {
			continue
		}
		lhs := strings.ToLower(strings.TrimSpace(sub[:colon]))
		rhs := strings.TrimSpace(sub[colon+1:])
		if (len(normPhrase) >= 4 && strings.Contains(lhs, normPhrase)) || strings.Contains(normPhrase, lhs) {
			best := ""
			for _, o := range options {
				if strings.HasSuffix(rhs, "."+o.Label) || strings.Contains(rhs, o.Label) {
					if len(o.Label) > len(best) {
						best = o.Label
					}
				}
			}
			if best != "" {
				return best
			}
			if strings.Contains(rhs, "_ptr") {
				for _, ptrSub := range wantSubs {
					if strings.Contains(ptrSub, "_ptr") && strings.Contains(ptrSub, ":=") {
						for _, o := range options {
							if (strings.HasSuffix(ptrSub, "."+o.Label) || strings.Contains(ptrSub, o.Label)) && len(o.Label) > len(best) {
								best = o.Label
							}
						}
					}
				}
				if best != "" {
					return best
				}
			}
		}
	}

	// Pass 1c: map key index syntax `[item.<Field>] = ...` when target is short/key-like.
	for _, sub := range wantSubs {
		if strings.HasPrefix(sub, "[item.") {
			for _, o := range options {
				if strings.Contains(sub, "[item."+o.Label+"]") {
					return o.Label
				}
			}
		}
	}

	// Pass 1d: exact or prefix leaf-name match against target phrase (e.g. Blob.HashMD5 for HashMD5, SerialHex for Serial).
	for _, o := range options {
		leaf := o.Label
		if dot := strings.LastIndexByte(leaf, '.'); dot >= 0 {
			leaf = leaf[dot+1:]
		}
		ll := strings.ToLower(leaf)
		if ll == normPhrase || (len(normPhrase) >= 4 && strings.HasPrefix(ll, normPhrase)) {
			return o.Label
		}
	}

	// Pass 2: match option label anywhere in wantSubs (e.g. slice projection / map key).
	best := ""
	for _, sub := range wantSubs {
		for _, o := range options {
			if strings.Contains(sub, "."+o.Label) || strings.Contains(sub, o.Label) {
				if len(o.Label) > len(best) {
					best = o.Label
				}
			}
		}
	}
	if best != "" {
		return best
	}
	// Pass 3: deterministic order-independent match on option label for fields not listed in wantSubs.
	for _, o := range options {
		if strings.Contains(strings.ToLower(o.Label), normPhrase) {
			return o.Label
		}
	}
	best = options[0].Label
	for _, o := range options[1:] {
		if o.Label < best {
			best = o.Label
		}
	}
	return best
}
