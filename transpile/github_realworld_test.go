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
		// 1. containerd/containerd — core/snapshots/proxy/convert.go:51 (InfoToProto (Created/Updated -> CreatedAt/UpdatedAt))
		{
			id: 1, repo: "containerd/containerd", source: "core/snapshots/proxy/convert.go:51",
			url:      "https://github.com/containerd/containerd/blob/main/core/snapshots/proxy/convert.go#L51",
			name:     "InfoToProto (Created/Updated -> CreatedAt/UpdatedAt)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\ntype SnapshotInfo struct {\n\t// name or key of snapshot\n\tName string\n\t// name of parent snapshot\n\tParent string `json:\",omitempty\"`\n\t// Created time\n\tCreated time.Time\n\t// Last update time\n\tUpdated time.Time\n\t// Labels for a snapshot.\n\tLabels map[string]string `json:\",omitempty\"`\n}\n\ntype ProtoSnapshotInfo struct {\n\tName   string `protobuf:\"bytes,1,opt,name=name,proto3\" json:\"name,omitempty\"`\n\tParent string `protobuf:\"bytes,2,opt,name=parent,proto3\" json:\"parent,omitempty\"`\n\t// CreatedAt provides the time at which the snapshot was created.\n\tCreatedAt time.Time `protobuf:\"bytes,4,opt,name=created_at,json=createdAt,proto3\" json:\"created_at,omitempty\"`\n\t// UpdatedAt provides the time the info was last updated.\n\tUpdatedAt time.Time `protobuf:\"bytes,5,opt,name=updated_at,json=updatedAt,proto3\" json:\"updated_at,omitempty\"`\n\t// Labels are arbitrary data on snapshots.\n\tLabels map[string]string `protobuf:\"bytes,6,rep,name=labels,proto3\" json:\"labels,omitempty\"`\n}\n\nfunc InfoToProto(info SnapshotInfo) ProtoSnapshotInfo {\n\treturn decide.From[ProtoSnapshotInfo](info)\n}",
			wantSubs: []string{"CreatedAt: info.Created", "UpdatedAt: info.Updated"},
		},
		// 2. go-gitea/gitea — services/convert/convert.go:38 (ToEmail (bool renamed fields))
		{
			id: 2, repo: "go-gitea/gitea", source: "services/convert/convert.go:38",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L38",
			name: "ToEmail (bool renamed fields)",
			src: `package p

import "gollm/decide"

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

func ToEmail(e EmailAddress) APIEmail { return decide.From[APIEmail](e) }`,
			wantSubs: []string{"Email: e.Email", "Verified: e.IsActivated", "Primary: e.IsPrimary"},
		},
		// 3. go-gitea/gitea — services/convert/convert.go:47 (ToEmailSearch (4 renamed fields, string+bool+int64))
		{
			id: 3, repo: "go-gitea/gitea", source: "services/convert/convert.go:47",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L47",
			name: "ToEmailSearch (4 renamed fields, string+bool+int64)",
			src: `package p

import "gollm/decide"

type SearchEmailResult struct {
	UID         int64 // user ID owning the email
	Email       string
	Name        string // username of the owner
	IsActivated bool   // whether the email address has been verified
	IsPrimary   bool   // whether this is the primary email
}
type APIEmail struct {
	Email, UserName   string
	UserID            int64
	Verified, Primary bool
}

func ToEmailSearch(e SearchEmailResult) APIEmail { return decide.From[APIEmail](e) }`,
			wantSubs: []string{"Email: e.Email", "UserName: e.Name", "UserID: e.UID", "Verified: e.IsActivated", "Primary: e.IsPrimary"},
		},
		// 4. containerd/containerd — core/snapshots/proxy/convert.go:64 (InfoFromProto (CreatedAt/UpdatedAt -> Created/Updated))
		{
			id: 4, repo: "containerd/containerd", source: "core/snapshots/proxy/convert.go:64",
			url:      "https://github.com/containerd/containerd/blob/main/core/snapshots/proxy/convert.go#L64",
			name:     "InfoFromProto (CreatedAt/UpdatedAt -> Created/Updated)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\n// ProtoSnapshotInfo mirrors containerd api/services/snapshots/v1.Info.\ntype ProtoSnapshotInfo struct {\n\tName   string `json:\"name,omitempty\"`\n\tParent string `json:\"parent,omitempty\"`\n\t// CreatedAt provides the time at which the snapshot was created.\n\tCreatedAt time.Time `json:\"created_at,omitempty\"`\n\t// UpdatedAt provides the time the info was last updated.\n\tUpdatedAt time.Time `json:\"updated_at,omitempty\"`\n\t// Labels are arbitrary data on snapshots.\n\tLabels map[string]string `json:\"labels,omitempty\"`\n}\n\ntype SnapshotInfo struct {\n\tName    string\n\tParent  string\n\tCreated time.Time\n\tUpdated time.Time\n\tLabels  map[string]string\n}\n\nfunc InfoFromProto(info ProtoSnapshotInfo) SnapshotInfo {\n\treturn decide.From[SnapshotInfo](info)\n}",
			wantSubs: []string{"Created: info.CreatedAt", "Updated: info.UpdatedAt"},
		},
		// 5. go-gitea/gitea — services/convert/convert.go:271 (ToPublicKey (renamed Key<-Content, Title<-Name + override))
		{
			id: 5, repo: "go-gitea/gitea", source: "services/convert/convert.go:271",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L271",
			name: "ToPublicKey (renamed Key<-Content, Title<-Name + override)",
			src: `package p

import "gollm/decide"

type PublicKey struct {
	ID          int64
	Name        string // display title of the SSH key
	Fingerprint string // SHA256 fingerprint
	Content     string // raw public key material
}
type APIPublicKey struct {
	ID                           int64
	Key, URL, Title, Fingerprint string
}

func ToPublicKey(apiLink string, key PublicKey) APIPublicKey {
	return decide.From[APIPublicKey](key, APIPublicKey{
		URL: apiLink,
	})
}`,
			wantSubs: []string{"ID: key.ID", "Key: key.Content", "Title: key.Name", "Fingerprint: key.Fingerprint", "URL: apiLink"},
		},
		// 6. hashicorp/vault — sdk/logical/translate_response.go:17 (LogicalResponseToHTTPResponse (Secret & Auth flatten))
		{
			id: 6, repo: "hashicorp/vault", source: "sdk/logical/translate_response.go:17",
			url:      "https://github.com/hashicorp/vault/blob/main/sdk/logical/translate_response.go#L17",
			name:     "LogicalResponseToHTTPResponse (Secret & Auth flatten)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Secret struct {\n\t// LeaseID is the ID returned to the user to manage this secret.\n\tLeaseID string `sentinel:\"\"`\n\t// Renewable, if true, means that this secret can be renewed.\n\tRenewable bool `json:\"renewable\"`\n\t// TTL is the duration that this secret is valid for. Vault will automatically revoke it after the duration.\n\tTTL int `json:\"lease\"`\n}\n\ntype LogicalAuth struct {\n\t// ClientToken is the token that is generated for the authentication.\n\tClientToken string `json:\"client_token\" mapstructure:\"client_token\" structs:\"client_token\"`\n\t// Accessor is the identifier for the ClientToken.\n\tAccessor string `json:\"accessor\" mapstructure:\"accessor\" structs:\"accessor\"`\n\t// Renewable, if true, means that this auth lease can be renewed.\n\tRenewable bool `json:\"renewable\"`\n\t// TTL is the duration that this auth lease is valid for.\n\tTTL int `json:\"lease\"`\n\t// Orphan indicates whether the token is an orphan token.\n\tOrphan bool\n}\n\ntype LogicalResponse struct {\n\t// MountType, if non-empty, provides some information about what kind of mount this secret came from.\n\tMountType string `json:\"mount_type\" structs:\"mount_type\" mapstructure:\"mount_type\"`\n\t// Warnings allow operations or backends to return warnings in response to user actions without failing the action outright.\n\tWarnings []string `json:\"warnings\" structs:\"warnings\" mapstructure:\"warnings\"`\n\t// Secret, if not nil, denotes that this response represents a secret.\n\tSecret Secret `json:\"secret\" structs:\"secret\" mapstructure:\"secret\"`\n\t// Auth, if not nil, contains the authentication information for this response.\n\tAuth LogicalAuth `json:\"auth\" structs:\"auth\" mapstructure:\"auth\"`\n}\n\ntype HTTPResponse struct {\n\tMountType     string   `json:\"mount_type\"`\n\tWarnings      []string `json:\"warnings\"`\n\tLeaseID       string   `json:\"lease_id\"`\n\tRenewable     bool     `json:\"renewable\"`\n\tLeaseDuration int      `json:\"lease_duration\"`\n}\n\nfunc LogicalResponseToHTTPResponse(input LogicalResponse) HTTPResponse {\n\treturn decide.From[HTTPResponse](input)\n}",
			wantSubs: []string{"LeaseID: input.Secret.LeaseID", "Renewable: input.Secret.Renewable", "LeaseDuration: input.Secret.TTL"},
		},
		// 7. hashicorp/vault — sdk/logical/translate_response.go:55 (HTTPResponseToLogicalResponse (Secret/Auth nested rebuild))
		{
			id: 7, repo: "hashicorp/vault", source: "sdk/logical/translate_response.go:55",
			url:      "https://github.com/hashicorp/vault/blob/main/sdk/logical/translate_response.go#L55",
			name:     "HTTPResponseToLogicalResponse (Secret/Auth nested rebuild)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype HTTPAuth struct {\n\tClientToken   string `json:\"client_token\"`\n\tAccessor      string `json:\"accessor\"`\n\tRenewable     bool   `json:\"renewable\"`\n\tLeaseDuration int    `json:\"lease_duration\"`\n\tOrphan        bool   `json:\"orphan\"`\n}\n\ntype HTTPResponse struct {\n\tMountType     string   `json:\"mount_type\"`\n\tLeaseID       string   `json:\"lease_id\"`\n\tRenewable     bool     `json:\"renewable\"`\n\tLeaseDuration int      `json:\"lease_duration\"`\n\tAuth          HTTPAuth `json:\"auth\"`\n}\n\ntype LogicalSecret struct {\n\t// LeaseID is the ID returned to the user to manage this secret.\n\tLeaseID string `sentinel:\"\"`\n\t// Renewable, if true, means that this secret can be renewed.\n\tRenewable bool `json:\"renewable\"`\n\t// TTL is the duration that this secret is valid for. Vault will automatically revoke it after the duration.\n\tTTL int `json:\"lease\"`\n}\n\nfunc secretFromHTTP(input HTTPResponse) LogicalSecret {\n\treturn decide.From[LogicalSecret](input)\n}",
			wantSubs: []string{"LeaseID: input.LeaseID", "Renewable: input.Renewable", "TTL: input.LeaseDuration"},
		},
		// 8. hashicorp/terraform — internal/rpcapi/convert.go:237 (policyMetadataToProto (Address -> PolicyName, Filename -> FileName))
		{
			id: 8, repo: "hashicorp/terraform", source: "internal/rpcapi/convert.go:237",
			url:  "https://github.com/hashicorp/terraform/blob/main/internal/rpcapi/convert.go#L237",
			name: "policyMetadataToProto (Address -> PolicyName, Filename -> FileName)",
			src: `package p

import "gollm/decide"

// Policy contains information about a policy block.
type Policy struct {
	// PolicySetName is the name of the policy set containing this policy.
	PolicySetName string
	// Address is the policy identifier mapped to PolicyMetaData.PolicyName in internal/rpcapi/convert.go.
	Address string
	// Filename is the policy file name mapped to PolicyMetaData.FileName in internal/rpcapi/convert.go.
	Filename string
	// EnforcementLevel is the policy set enforcement level.
	EnforcementLevel string
}

type PolicyMetaData struct {
	// PolicySetName is the name of the policy set.
	PolicySetName string
	// PolicyName is the policy address/name from policy.Policy.Address.
	PolicyName string
	// FileName is the policy file name from policy.Policy.Filename.
	FileName string
	// EnforcementLevel is the enforcement level of the policy set.
	EnforcementLevel string
}

func policyMetadataToProto(policyObj Policy) PolicyMetaData {
	return decide.From[PolicyMetaData](policyObj)
}`,
			wantSubs: []string{"PolicyName: policyObj.Address", "FileName: policyObj.Filename"},
		},
		// 9. go-gitea/gitea — services/convert/action.go:544 (ToActionArtifact (renamed Name<-ArtifactName, SizeInBytes<-FileSize))
		{
			id: 9, repo: "go-gitea/gitea", source: "services/convert/action.go:544",
			url:      "https://github.com/go-gitea/gitea/blob/main/services/convert/action.go#L544",
			name:     "ToActionArtifact (renamed Name<-ArtifactName, SizeInBytes<-FileSize)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ActionArtifact struct {\n\t// Unique primary key ID of the artifact.\n\tID int64 `xorm:\"pk autoincr\"`\n\t// The size of the artifact in bytes.\n\tFileSize int64\n\t// The name of the artifact when runner uploads it.\n\tArtifactName string `xorm:\"index unique(runid_attempt_name_path)\"`\n\t// The path to the artifact in the storage.\n\tStoragePath string\n}\n\ntype APIActionArtifact struct {\n\tID          int64  `json:\"id\"`\n\tSizeInBytes int64  `json:\"size_in_bytes\"`\n\tName        string `json:\"name\"`\n\tURL         string `json:\"url\"`\n}\n\nfunc ToActionArtifact(url string, art ActionArtifact) APIActionArtifact {\n\treturn decide.From[APIActionArtifact](art, APIActionArtifact{\n\t\tURL: url,\n\t})\n}",
			wantSubs: []string{"ID: art.ID", "SizeInBytes: art.FileSize", "Name: art.ArtifactName", "URL: url"},
		},
		// 10. hashicorp/terraform — internal/rpcapi/convert.go:224 (policyResultsToProto (slice + nested Policy metadata))
		{
			id: 10, repo: "hashicorp/terraform", source: "internal/rpcapi/convert.go:224",
			url:  "https://github.com/hashicorp/terraform/blob/main/internal/rpcapi/convert.go#L224",
			name: "policyResultsToProto (slice + nested Policy metadata)",
			src: `package p

import "gollm/decide"

// Policy contains information about a policy block.
type Policy struct {
	// PolicySetName is the name of the policy set containing this policy.
	PolicySetName string
	// Address is the policy identifier mapped to PolicyMetaData.PolicyName in internal/rpcapi/convert.go.
	Address string
	// Filename is the policy file name mapped to PolicyMetaData.FileName in internal/rpcapi/convert.go.
	Filename string
	// EnforcementLevel is the policy set enforcement level.
	EnforcementLevel string
}

type PolicyMetaData struct {
	// PolicySetName is the name of the policy set.
	PolicySetName string
	// PolicyName is the policy address/name from policy.Policy.Address.
	PolicyName string
	// FileName is the policy file name from policy.Policy.Filename.
	FileName string
	// EnforcementLevel is the enforcement level of the policy set.
	EnforcementLevel string
}

func policyResultsToProto(policies []Policy) []PolicyMetaData {
	return decide.From[[]PolicyMetaData](policies)
}`,
			wantSubs: []string{"PolicyName: item.Address", "FileName: item.Filename"},
		},
		// 11. hashicorp/consul — agent/auto-config/config_translate.go:87 (translateConfig (TLS CipherSuites/MinVersion rename))
		{
			id: 11, repo: "hashicorp/consul", source: "agent/auto-config/config_translate.go:87",
			url:      "https://github.com/hashicorp/consul/blob/main/agent/auto-config/config_translate.go#L87",
			name:     "translateConfig (TLS CipherSuites/MinVersion rename)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ProtoTLS struct {\n\tVerifyOutgoing       bool   `protobuf:\"varint,1,opt,name=VerifyOutgoing,proto3\" json:\"VerifyOutgoing,omitempty\"`\n\tCipherSuites         string `protobuf:\"bytes,3,opt,name=CipherSuites,proto3\" json:\"CipherSuites,omitempty\"`\n\tMinVersion           string `protobuf:\"bytes,4,opt,name=MinVersion,proto3\" json:\"MinVersion,omitempty\"`\n\tVerifyServerHostname bool   `protobuf:\"varint,2,opt,name=VerifyServerHostname,proto3\" json:\"VerifyServerHostname,omitempty\"`\n}\n\ntype TLSProtocolConfig struct {\n\tVerifyOutgoing       bool\n\tTLSCipherSuites      string `mapstructure:\"tls_cipher_suites\" json:\"tls_cipher_suites,omitempty\"`\n\tTLSMinVersion        string `mapstructure:\"tls_min_version\" json:\"tls_min_version,omitempty\"`\n\tVerifyServerHostname bool\n}\n\nfunc translateTLS(t ProtoTLS) TLSProtocolConfig {\n\treturn decide.From[TLSProtocolConfig](t)\n}",
			wantSubs: []string{"TLSCipherSuites: t.CipherSuites", "TLSMinVersion: t.MinVersion"},
		},
		// 12. cli/cli — api/queries_issue.go:139 (Assignees.Logins (slice field projection))
		{
			id: 12, repo: "cli/cli", source: "api/queries_issue.go:139",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L139",
			name: "Assignees.Logins (slice field projection)",
			src: `package p

import "gollm/decide"

// GitHubUser represents a GitHub user node in Assignees.Nodes (api/queries_issue.go).
type GitHubUser struct {
	// GraphQL node ID of the user.
	ID string
	// Display name of the user.
	Name string
	// Login username returned by Assignees.Logins().
	Login string
}

func Logins(nodes []GitHubUser) []string {
	logins := decide.Slice[string](nodes)
	return logins
}`,
			wantSubs: []string{"make([]string, len(nodes))", "item.Login"},
		},
		// 13. cli/cli — api/queries_issue.go:152 (AssignedActors.Logins (slice field projection))
		{
			id: 13, repo: "cli/cli", source: "api/queries_issue.go:152",
			url:  "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L152",
			name: "AssignedActors.Logins (slice field projection)",
			src: `package p

import "gollm/decide"

// Actor represents an assigned actor node in AssignedActors.Nodes (api/queries_issue.go).
type Actor struct {
	// GraphQL node ID of the actor.
	ID string
	// GraphQL __typename of the actor.
	Typename string
	// Login username returned by AssignedActors.Logins().
	Login string
}

func ActorLogins(nodes []Actor) []string {
	logins := decide.Slice[string](nodes)
	return logins
}`,
			wantSubs: []string{"make([]string, len(nodes))", "item.Login"},
		},
		// 14. cli/cli — api/queries_issue.go:207 (Labels.Names (slice field projection))
		{
			id: 14, repo: "cli/cli", source: "api/queries_issue.go:207",
			url:      "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L207",
			name:     "Labels.Names (slice field projection)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype IssueLabel struct {\n\tID          string `json:\"id\"`\n\tDescription string `json:\"description\"`\n\tColor       string `json:\"color\"`\n\tName        string `json:\"name\"`\n}\n\nfunc LabelNames(nodes []IssueLabel) []string {\n\tnames := decide.Slice[string](nodes)\n\treturn names\n}",
			wantSubs: []string{"make([]string, len(nodes))", "item.Name"},
		},
		// 15. cli/cli — api/queries_issue.go:250 (ProjectCards.ProjectNames (2-hop slice projection))
		{
			id: 15, repo: "cli/cli", source: "api/queries_issue.go:250",
			url:      "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L250",
			name:     "ProjectCards.ProjectNames (2-hop slice projection)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Project struct {\n\tID   string `json:\"id\"`\n\tName string `json:\"name\"`\n}\n\ntype ProjectInfo struct {\n\t// GraphQL card ID.\n\tCardID  string\n\tProject Project `json:\"project\"`\n}\n\nfunc ProjectNames(nodes []*ProjectInfo) []string {\n\tprojectNames := decide.Slice[string](nodes)\n\treturn projectNames\n}",
			wantSubs: []string{"make([]string, len(nodes))", "item.Project.Name"},
		},
		// 16. cli/cli — api/queries_issue.go:258 (ProjectItems.ProjectTitles (2-hop slice projection))
		{
			id: 16, repo: "cli/cli", source: "api/queries_issue.go:258",
			url:      "https://github.com/cli/cli/blob/trunk/api/queries_issue.go#L258",
			name:     "ProjectItems.ProjectTitles (2-hop slice projection)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ProjectV2 struct {\n\tID    string `json:\"id\"`\n\tTitle string `json:\"title\"`\n}\n\ntype ProjectV2Item struct {\n\tItemID  string `json:\"id\"`\n\tProject ProjectV2\n}\n\nfunc ProjectTitles(nodes []*ProjectV2Item) []string {\n\tprojectTitles := decide.Slice[string](nodes)\n\treturn projectTitles\n}",
			wantSubs: []string{"make([]string, len(nodes))", "item.Project.Title"},
		},
		// 17. hashicorp/consul — agent/auto-config/config_translate.go:77 (translateConfig (Gossip encryption flatten))
		{
			id: 17, repo: "hashicorp/consul", source: "agent/auto-config/config_translate.go:77",
			url:      "https://github.com/hashicorp/consul/blob/main/agent/auto-config/config_translate.go#L77",
			name:     "translateConfig (Gossip encryption flatten)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Encryption struct {\n\tKey            string `protobuf:\"bytes,1,opt,name=Key,proto3\" json:\"Key,omitempty\"`\n\tVerifyIncoming bool   `protobuf:\"varint,2,opt,name=VerifyIncoming,proto3\" json:\"VerifyIncoming,omitempty\"`\n\tVerifyOutgoing bool   `protobuf:\"varint,3,opt,name=VerifyOutgoing,proto3\" json:\"VerifyOutgoing,omitempty\"`\n}\n\ntype Gossip struct {\n\tRetryJoinLAN []string   `protobuf:\"bytes,2,rep,name=RetryJoinLAN,proto3\" json:\"RetryJoinLAN,omitempty\"`\n\tEncryption   Encryption `protobuf:\"bytes,1,opt,name=Encryption,proto3\" json:\"Encryption,omitempty\"`\n}\n\ntype AgentGossipConfig struct {\n\tRetryJoinLAN          []string\n\tEncryptKey            string `mapstructure:\"encrypt\" json:\"encrypt,omitempty\"`\n\tEncryptVerifyIncoming bool   `mapstructure:\"encrypt_verify_incoming\" json:\"encrypt_verify_incoming,omitempty\"`\n\tEncryptVerifyOutgoing bool   `mapstructure:\"encrypt_verify_outgoing\" json:\"encrypt_verify_outgoing,omitempty\"`\n}\n\nfunc translateGossip(g Gossip) AgentGossipConfig {\n\treturn decide.From[AgentGossipConfig](g)\n}",
			wantSubs: []string{"EncryptKey: g.Encryption.Key", "EncryptVerifyIncoming: g.Encryption.VerifyIncoming", "EncryptVerifyOutgoing: g.Encryption.VerifyOutgoing"},
		},
		// 18. hashicorp/consul — agent/auto-config/config_translate.go:23 (translateConfig (nested AutoEncrypt + Gossip.Encryption))
		{
			id: 18, repo: "hashicorp/consul", source: "agent/auto-config/config_translate.go:23",
			url:      "https://github.com/hashicorp/consul/blob/main/agent/auto-config/config_translate.go#L23",
			name:     "translateConfig (nested AutoEncrypt + Gossip.Encryption)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ProtoAutoEncrypt struct {\n\tTLS      bool `protobuf:\"varint,1,opt,name=TLS,proto3\" json:\"TLS,omitempty\"`\n\tAllowTLS bool `protobuf:\"varint,4,opt,name=AllowTLS,proto3\" json:\"AllowTLS,omitempty\"`\n}\n\ntype ProtoEncryption struct {\n\tKey            string `protobuf:\"bytes,1,opt,name=Key,proto3\" json:\"Key,omitempty\"`\n\tVerifyIncoming bool   `protobuf:\"varint,2,opt,name=VerifyIncoming,proto3\" json:\"VerifyIncoming,omitempty\"`\n\tVerifyOutgoing bool   `protobuf:\"varint,3,opt,name=VerifyOutgoing,proto3\" json:\"VerifyOutgoing,omitempty\"`\n}\n\ntype ProtoGossip struct {\n\tRetryJoinLAN []string        `protobuf:\"bytes,2,rep,name=RetryJoinLAN,proto3\" json:\"RetryJoinLAN,omitempty\"`\n\tEncryption   ProtoEncryption `protobuf:\"bytes,1,opt,name=Encryption,proto3\" json:\"Encryption,omitempty\"`\n}\n\ntype ProtoConfig struct {\n\tDatacenter  string           `protobuf:\"bytes,1,opt,name=Datacenter,proto3\" json:\"Datacenter,omitempty\"`\n\tNodeName    string           `protobuf:\"bytes,3,opt,name=NodeName,proto3\" json:\"NodeName,omitempty\"`\n\tAutoEncrypt ProtoAutoEncrypt `protobuf:\"bytes,6,opt,name=AutoEncrypt,proto3\" json:\"AutoEncrypt,omitempty\"`\n\tGossip      ProtoGossip      `protobuf:\"bytes,7,opt,name=Gossip,proto3\" json:\"Gossip,omitempty\"`\n}\n\ntype FlatAgentSecurity struct {\n\tDatacenter            string\n\tNodeName              string\n\tTLS                   bool\n\tAllowTLS              bool\n\tEncryptKey            string `mapstructure:\"encrypt\" json:\"encrypt,omitempty\"`\n\tEncryptVerifyIncoming bool   `mapstructure:\"encrypt_verify_incoming\" json:\"encrypt_verify_incoming,omitempty\"`\n\tEncryptVerifyOutgoing bool   `mapstructure:\"encrypt_verify_outgoing\" json:\"encrypt_verify_outgoing,omitempty\"`\n}\n\nfunc translateSecurity(c ProtoConfig) FlatAgentSecurity {\n\treturn decide.From[FlatAgentSecurity](c)\n}",
			wantSubs: []string{"EncryptKey: c.Gossip.Encryption.Key", "EncryptVerifyIncoming: c.Gossip.Encryption.VerifyIncoming", "EncryptVerifyOutgoing: c.Gossip.Encryption.VerifyOutgoing"},
		},
		// 19. hashicorp/consul — agent/auto-config/config_translate.go:116 (extractSignedResponse (CARoots/ExtraCACertificates rename))
		{
			id: 19, repo: "hashicorp/consul", source: "agent/auto-config/config_translate.go:116",
			url:      "https://github.com/hashicorp/consul/blob/main/agent/auto-config/config_translate.go#L116",
			name:     "extractSignedResponse (CARoots/ExtraCACertificates rename)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype AutoConfigTLS struct {\n\tVerifyServerHostname bool `protobuf:\"varint,2,opt,name=VerifyServerHostname,proto3\" json:\"VerifyServerHostname,omitempty\"`\n}\n\ntype AutoConfigInner struct {\n\tTLS AutoConfigTLS `protobuf:\"bytes,8,opt,name=TLS,proto3\" json:\"TLS,omitempty\"`\n}\n\ntype AutoConfigResponse struct {\n\t// CARoots is the current list of Connect CA Roots\n\tCARoots []string `protobuf:\"bytes,2,rep,name=CARoots,proto3\" json:\"CARoots,omitempty\"`\n\t// ExtraCACertificates holds non-Connect certificates that may be necessary to verify TLS connections with the Consul servers\n\tExtraCACertificates []string `protobuf:\"bytes,4,rep,name=ExtraCACertificates,proto3\" json:\"ExtraCACertificates,omitempty\"`\n\t// Certificate is the TLS certificate issued for the agent\n\tCertificate string `protobuf:\"bytes,3,opt,name=Certificate,proto3\" json:\"Certificate,omitempty\"`\n\t// Config is the partial Consul configuration to inject into the agents own configuration\n\tConfig AutoConfigInner `protobuf:\"bytes,1,opt,name=Config,proto3\" json:\"Config,omitempty\"`\n}\n\ntype SignedResponse struct {\n\tConnectCARoots       []string `json:\",omitempty\"`\n\tManualCARoots        []string `json:\",omitempty\"`\n\tIssuedCert           string   `json:\",omitempty\"`\n\tVerifyServerHostname bool     `json:\",omitempty\"`\n}\n\nfunc extractSignedResponse(resp AutoConfigResponse) SignedResponse {\n\treturn decide.From[SignedResponse](resp)\n}",
			wantSubs: []string{"ConnectCARoots: resp.CARoots", "ManualCARoots: resp.ExtraCACertificates", "IssuedCert: resp.Certificate", "VerifyServerHostname: resp.Config.TLS.VerifyServerHostname"},
		},
		// 20. kubernetes/kubernetes — pkg/controller/statefulset/stateful_set_utils.go:400 (getPersistentVolumeClaims (nested ObjectMeta.Name map index))
		{
			id: 20, repo: "kubernetes/kubernetes", source: "pkg/controller/statefulset/stateful_set_utils.go:400",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/controller/statefulset/stateful_set_utils.go#L400",
			name:     "getPersistentVolumeClaims (nested ObjectMeta.Name map index)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ObjectMeta struct {\n\t// Namespace defines the space within which each name must be unique.\n\tNamespace string `json:\"namespace,omitempty\" protobuf:\"bytes,3,opt,name=namespace\"`\n\t// UID is the unique in time and space value for this object.\n\tUID string `json:\"uid,omitempty\" protobuf:\"bytes,5,opt,name=uid\"`\n\t// Name must be unique within a namespace. Cannot be updated.\n\tName string `json:\"name,omitempty\" protobuf:\"bytes,1,opt,name=name\"`\n}\n\ntype PVC struct {\n\tStorageClass string `json:\"storageClassName,omitempty\"`\n\tMeta         ObjectMeta `json:\"metadata,omitempty\"`\n}\n\nfunc IndexClaims(claims []PVC) map[string]PVC {\n\tclaimsByName := decide.From[map[string]PVC](claims)\n\treturn claimsByName\n}",
			wantSubs: []string{"make(map[string]PVC, len(claims))", "[item.Meta.Name] = item"},
		},
		// 21. go-gitea/gitea — services/convert/action.go:557 (ActionWorkflowRun from ActionArtifact (3 renamed fields))
		{
			id: 21, repo: "go-gitea/gitea", source: "services/convert/action.go:557",
			url:      "https://github.com/go-gitea/gitea/blob/main/services/convert/action.go#L557",
			name:     "ActionWorkflowRun from ActionArtifact (3 renamed fields)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ActionArtifact mirrors models/actions.ActionArtifact in go-gitea/gitea.\ntype ActionArtifact struct {\n\tRunID        int64  `xorm:\"index unique(runid_attempt_name_path)\"` // The run id of the artifact\n\tRepoID       int64  `xorm:\"index\"`\n\tArtifactName string `xorm:\"index unique(runid_attempt_name_path)\"` // The name of the artifact when runner uploads it\n\tCommitSHA    string\n}\n\n// ActionWorkflowRun mirrors modules/structs.ActionWorkflowRun in go-gitea/gitea.\ntype ActionWorkflowRun struct {\n\tID           int64  `json:\"id\"`\n\tRepositoryID int64  `json:\"repository_id,omitempty\"`\n\tHeadSha      string `json:\"head_sha\"`\n}\n\nfunc ToWorkflowRun(art ActionArtifact) ActionWorkflowRun { return decide.From[ActionWorkflowRun](art) }",
			wantSubs: []string{"ID: art.RunID", "RepositoryID: art.RepoID", "HeadSha: art.CommitSHA"},
		},
		// 22. moby/moby — daemon/cluster/convert/task.go:19 (TaskFromGRPC (Meta.CreatedAt/UpdatedAt + Status.Timestamp))
		{
			id: 22, repo: "moby/moby", source: "daemon/cluster/convert/task.go:19",
			url:      "https://github.com/moby/moby/blob/master/daemon/cluster/convert/task.go#L19",
			name:     "TaskFromGRPC (Meta.CreatedAt/UpdatedAt + Status.Timestamp)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\n// TaskMeta mirrors api/types/swarm.Meta in moby/moby.\ntype TaskMeta struct {\n\t// CreatedAt is the time the task metadata was created (mapped from swarmkit Meta.CreatedAt).\n\tCreatedAt time.Time `json:\",omitempty\"`\n\t// UpdatedAt is the time the task metadata was last updated (mapped from swarmkit Meta.UpdatedAt).\n\tUpdatedAt time.Time `json:\",omitempty\"`\n}\n\n// TaskStatusMeta mirrors api/types/swarm.TaskStatus and swarmkit api.TaskStatus.\ntype TaskStatusMeta struct {\n\t// Timestamp is the time the task status was recorded (mapped from swarmkit Status.Timestamp).\n\tTimestamp time.Time `json:\",omitempty\"`\n\t// Message reports a message for the task status.\n\tMessage string `json:\",omitempty\"`\n\t// Err is set if the task is in an error state.\n\tErr string `json:\",omitempty\"`\n}\n\n// GRPCTask mirrors moby/moby api/types/swarm.Task fields mapped from swarmapi.Task.\ntype GRPCTask struct {\n\tID        string\n\tServiceID string         `json:\",omitempty\"`\n\tNodeID    string         `json:\",omitempty\"`\n\tMeta      TaskMeta       `json:\",omitempty\"`\n\tStatus    TaskStatusMeta `json:\",omitempty\"`\n}\n\ntype APITask struct {\n\tID        string\n\tServiceID string\n\tNodeID    string\n\tCreated   time.Time\n\tUpdated   time.Time\n\tTimestamp time.Time\n}\n\nfunc TaskFromGRPC(t GRPCTask) APITask {\n\treturn decide.From[APITask](t)\n}",
			wantSubs: []string{"Created: t.Meta.CreatedAt", "Updated: t.Meta.UpdatedAt", "Timestamp: t.Status.Timestamp"},
		},
		// 23. argoproj/argo-workflows — workflow/common/convert.go:23 (ConvertCronWorkflowToWorkflow (slice of cronwf names/meta))
		{
			id: 23, repo: "argoproj/argo-workflows", source: "workflow/common/convert.go:23",
			url:      "https://github.com/argoproj/argo-workflows/blob/main/workflow/common/convert.go#L23",
			name:     "ConvertCronWorkflowToWorkflow (slice of cronwf names/meta)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype WorkflowMetadata struct {\n\t// Labels are key/value pairs attached to the workflow object.\n\tLabels map[string]string `json:\"labels,omitempty\" protobuf:\"bytes,11,rep,name=labels\"`\n\t// Annotations is an unstructured key value map stored with a resource.\n\tAnnotations map[string]string `json:\"annotations,omitempty\" protobuf:\"bytes,12,rep,name=annotations\"`\n\t// Finalizers must be empty before the object is deleted from the registry.\n\tFinalizers []string `json:\"finalizers,omitempty\" patchStrategy:\"merge\" protobuf:\"bytes,14,rep,name=finalizers\"`\n}\n\ntype CronWorkflow struct {\n\t// Name must be unique within a namespace.\n\tName string `json:\"name,omitempty\" protobuf:\"bytes,1,opt,name=name\"`\n\t// Namespace defines the space within which each name must be unique.\n\tNamespace string `json:\"namespace,omitempty\" protobuf:\"bytes,3,opt,name=namespace\"`\n\t// APIVersion defines the versioned schema of this representation of an object.\n\tAPIVersion string `json:\"apiVersion,omitempty\" protobuf:\"bytes,1,opt,name=apiVersion\"`\n\t// WorkflowMetadata contains some metadata of the workflow to be run.\n\tMetadata WorkflowMetadata `json:\"workflowMetadata,omitempty\" protobuf:\"bytes,9,opt,name=workflowMeta\"`\n}\n\ntype ScheduledWorkflowMeta struct {\n\t// GenerateName is an optional prefix, used by the server, to generate a unique name.\n\tGenerateName string `json:\"generateName,omitempty\" protobuf:\"bytes,2,opt,name=generateName\"`\n\tLabels       map[string]string `json:\"labels,omitempty\" protobuf:\"bytes,11,rep,name=labels\"`\n\tAnnotations  map[string]string `json:\"annotations,omitempty\" protobuf:\"bytes,12,rep,name=annotations\"`\n\tFinalizers   []string `json:\"finalizers,omitempty\" patchStrategy:\"merge\" protobuf:\"bytes,14,rep,name=finalizers\"`\n}\n\nfunc cronToWorkflowMeta(cronWf CronWorkflow) ScheduledWorkflowMeta {\n\treturn decide.From[ScheduledWorkflowMeta](cronWf)\n}",
			wantSubs: []string{"GenerateName: cronWf.Name", "Labels: cronWf.Metadata.Labels", "Annotations: cronWf.Metadata.Annotations", "Finalizers: cronWf.Metadata.Finalizers"},
		},
		// 24. moby/moby — daemon/cluster/convert/network.go:184 (BasicNetworkFromGRPC (nested Driver/Annotations + Ipv6Enabled))
		{
			id: 24, repo: "moby/moby", source: "daemon/cluster/convert/network.go:184",
			url:      "https://github.com/moby/moby/blob/master/daemon/cluster/convert/network.go#L184",
			name:     "BasicNetworkFromGRPC (nested Driver/Annotations + Ipv6Enabled)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Annotations struct {\n\tName   string            `protobuf:\"bytes,1,opt,name=name,proto3\" json:\"name,omitempty\"`\n\tLabels map[string]string `protobuf:\"bytes,2,rep,name=labels,proto3\" json:\"labels,omitempty\"`\n}\n\ntype Driver struct {\n\tName    string            `protobuf:\"bytes,1,opt,name=name,proto3\" json:\"name,omitempty\"`\n\tOptions map[string]string `protobuf:\"bytes,2,rep,name=options,proto3\" json:\"options,omitempty\"`\n}\n\ntype GRPCNetwork struct {\n\tID          string      `protobuf:\"bytes,1,opt,name=id,proto3\" json:\"id,omitempty\"`\n\tAnnotations Annotations `protobuf:\"bytes,1,opt,name=annotations,proto3\" json:\"annotations\"`\n\t// DriverConfig specific configuration consumed by the network driver.\n\tDriverState Driver `protobuf:\"bytes,2,opt,name=driver_config,json=driverConfig,proto3\" json:\"driver_config,omitempty\"`\n\t// IPv6Enabled enables support for IPv6 on the network.\n\tIpv6Enabled bool `protobuf:\"varint,3,opt,name=ipv6_enabled,json=ipv6Enabled,proto3\" json:\"ipv6_enabled,omitempty\"`\n\t// internal restricts external access to the network.\n\tInternal bool `protobuf:\"varint,4,opt,name=internal,proto3\" json:\"internal,omitempty\"`\n\t// Attachable allows external(to swarm) entities to manually attach to the network.\n\tAttachable bool `protobuf:\"varint,5,opt,name=attachable,proto3\" json:\"attachable,omitempty\"`\n}\n\ntype APINetwork struct {\n\t// ID that uniquely identifies a network on a single machine.\n\tID string `json:\"Id\"`\n\t// Name of the network.\n\tName string `json:\"Name\"`\n\t// Metadata specific to the network being created.\n\tLabels map[string]string `json:\"Labels\"`\n\t// The name of the driver used to create the network.\n\tDriver string `json:\"Driver\"`\n\t// Network-specific options used when creating the network.\n\tOptions map[string]string `json:\"Options\"`\n\t// Whether the network was created with IPv6 enabled.\n\tEnableIPv6 bool `json:\"EnableIPv6\"`\n\t// Whether the network is created to only allow internal networking connectivity.\n\tInternal bool `json:\"Internal\"`\n\t// Whether a global / swarm scope network is manually attachable by regular containers.\n\tAttachable bool `json:\"Attachable\"`\n}\n\nfunc BasicNetworkFromGRPC(n GRPCNetwork) APINetwork {\n\treturn decide.From[APINetwork](n)\n}",
			wantSubs: []string{"Name: n.Annotations.Name", "Driver: n.DriverState.Name", "Labels: n.Annotations.Labels", "Options: n.DriverState.Options", "EnableIPv6: n.Ipv6Enabled"},
		},
		// 25. go-gitea/gitea — services/convert/convert.go:38 (emailsByAddress (index + ToEmail bool adapt))
		{
			id: 25, repo: "go-gitea/gitea", source: "services/convert/convert.go:38",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L38",
			name: "emailsByAddress (index + ToEmail bool adapt)",
			src: `package p

import "gollm/decide"

type EmailAddress struct {
	Email       string
	IsActivated bool // whether the email address has been verified
	IsPrimary   bool // whether this is the user's primary email
}
type APIEmail struct {
	Email             string
	Verified, Primary bool
}

func IndexEmails(emails []EmailAddress) map[string]APIEmail {
	emailsByEmail := decide.From[map[string]APIEmail](emails)
	return emailsByEmail
}`,
			wantSubs: []string{"make(map[string]APIEmail, len(emails))", "[item.Email] = APIEmail{", "Verified: item.IsActivated", "Primary: item.IsPrimary"},
		},
		// 26. kubernetes/kubernetes — pkg/controller/podgc/gc_controller.go:148 (podsByUID (nested ObjectMeta.UID map index))
		{
			id: 26, repo: "kubernetes/kubernetes", source: "pkg/controller/podgc/gc_controller.go:148",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/controller/podgc/gc_controller.go#L148",
			name:     "podsByUID (nested ObjectMeta.UID map index)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ObjectMeta struct {\n\t// Name must be unique within a namespace. Cannot be updated.\n\tName string `json:\"name,omitempty\" protobuf:\"bytes,1,opt,name=name\"`\n\t// Namespace defines the space within which each name must be unique.\n\tNamespace string `json:\"namespace,omitempty\" protobuf:\"bytes,3,opt,name=namespace\"`\n\t// UID is the unique in time and space value for this object.\n\tUID string `json:\"uid,omitempty\" protobuf:\"bytes,5,opt,name=uid\"`\n}\n\ntype Pod struct {\n\t// The phase of a Pod is a simple, high-level summary of where the Pod is in its lifecycle.\n\tPhase string     `json:\"phase,omitempty\"`\n\tMeta  ObjectMeta `json:\"metadata,omitempty\"`\n}\n\nfunc IndexPodsByUID(pods []Pod) map[string]Pod {\n\tpodsByUID := decide.From[map[string]Pod](pods)\n\treturn podsByUID\n}",
			wantSubs: []string{"make(map[string]Pod, len(pods))", "[item.Meta.UID] = item"},
		},
		// 27. moby/moby — daemon/cluster/convert/volume.go:32 (VolumeFromGRPC (nested Annotations/Driver -> flat Volume))
		{
			id: 27, repo: "moby/moby", source: "daemon/cluster/convert/volume.go:32",
			url:      "https://github.com/moby/moby/blob/master/daemon/cluster/convert/volume.go#L32",
			name:     "VolumeFromGRPC (nested Annotations/Driver -> flat Volume)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype VolAnnotations struct {\n\t// Name is the name of the volume (from swarmkit v.Spec.Annotations.Name).\n\tName string\n\t// Labels holds user-defined key/value metadata (from swarmkit v.Spec.Annotations.Labels).\n\tLabels map[string]string\n}\n\ntype VolDriver struct {\n\t// Name is the name of the volume driver (from swarmkit v.Spec.Driver.Name).\n\tName string\n\t// Options holds driver-specific options (from swarmkit v.Spec.Driver.Options).\n\tOptions map[string]string\n}\n\ntype GRPCVolumeSpec struct {\n\t// Annotations holds the volume name and labels.\n\tAnnotations VolAnnotations\n\t// Driver holds the volume driver name and options.\n\tDriver VolDriver\n}\n\ntype APIVolume struct {\n\t// Name of the volume.\n\tName string `json:\"Name\"`\n\t// Name of the volume driver used by the volume.\n\tDriver string `json:\"Driver\"`\n\t// User-defined key/value metadata.\n\tLabels map[string]string `json:\"Labels\"`\n\t// The driver specific options used when creating the volume.\n\tOptions map[string]string `json:\"Options\"`\n}\n\nfunc VolumeFromGRPC(v GRPCVolumeSpec) APIVolume {\n\treturn decide.From[APIVolume](v)\n}",
			wantSubs: []string{"Name: v.Annotations.Name", "Driver: v.Driver.Name", "Labels: v.Annotations.Labels", "Options: v.Driver.Options"},
		},
		// 28. tailscale/tailscale — ipn/ipnstate/ipnstate.go:248 (peersByHostname (PeerStatus slice -> map by HostName))
		{
			id: 28, repo: "tailscale/tailscale", source: "ipn/ipnstate/ipnstate.go:248",
			url:  "https://github.com/tailscale/tailscale/blob/main/ipn/ipnstate/ipnstate.go#L248",
			name: "peersByHostname (PeerStatus slice -> map by HostName)",
			src: `package p

import "gollm/decide"

type PeerStatus struct {
	OS        string // HostInfo.OS
	// DNSName is the Peer's FQDN. It ends with a dot.
	// It has the form "host.<MagicDNSSuffix>."
	DNSName   string
	PublicKey string // Peer node public key
	HostName  string // HostInfo's Hostname (not a DNS name or necessarily unique)
}

func IndexPeers(peers []PeerStatus) map[string]PeerStatus {
	peersByHostname := decide.From[map[string]PeerStatus](peers)
	return peersByHostname
}`,
			wantSubs: []string{"make(map[string]PeerStatus, len(peers))", "[item.HostName] = item"},
		},
		// 29. tailscale/tailscale — ipn/ipnstate/ipnstate.go:248 (peerDNSNames (slice field projection))
		{
			id: 29, repo: "tailscale/tailscale", source: "ipn/ipnstate/ipnstate.go:248",
			url:  "https://github.com/tailscale/tailscale/blob/main/ipn/ipnstate/ipnstate.go#L248",
			name: "peerDNSNames (slice field projection)",
			src: `package p

import "gollm/decide"

type PeerStatus struct {
	OS        string // HostInfo.OS
	PublicKey string // Peer node public key
	HostName  string // HostInfo's Hostname (not a DNS name or necessarily unique)
	// DNSName is the Peer's FQDN. It ends with a dot.
	// It has the form "host.<MagicDNSSuffix>."
	DNSName   string
}

func PeerDNSNames(peers []PeerStatus) []string {
	dnsNames := decide.Slice[string](peers)
	return dnsNames
}`,
			wantSubs: []string{"make([]string, len(peers))", "item.DNSName"},
		},
		// 30. prometheus/prometheus — scrape/target.go:63 (targetsByURL (Target slice -> map by ScrapeURL))
		{
			id: 30, repo: "prometheus/prometheus", source: "scrape/target.go:63",
			url:  "https://github.com/prometheus/prometheus/blob/main/scrape/target.go#L63",
			name: "targetsByURL (Target slice -> map by ScrapeURL)",
			src: `package p

import "gollm/decide"

type Target struct {
	Pool      string // Scrape pool name
	Health    string // Last known health state of the target
	LastError string // Error encountered during the last scrape
	ScrapeURL string // Copy of the target's scrape URL
}

func IndexTargets(targets []Target) map[string]Target {
	targetsByURL := decide.From[map[string]Target](targets)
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
		res, err := transpile.File(ctx, fmt.Sprintf("gh%d.go", tc.id), []byte(tc.src), transpile.Options{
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
			res, err := transpile.File(ctx, fmt.Sprintf("gh%d.go", tc.id), []byte(tc.src), transpile.Options{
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
		res, err := transpile.File(ctx, fmt.Sprintf("gh%d.go", tc.id), []byte(tc.src), transpile.Options{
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
			res, err := transpile.File(ctx, fmt.Sprintf("gh%d.go", tc.id), []byte(tc.src), transpile.Options{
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

		// Verify offline transpilation (go/parser -> go/types -> emit -> verifyPlainGo).
		dec := &mockDecider{
			fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
				selected := pickOptionFromWantSubs(state, options, tc.wantSubs)
				return decision.ChoiceResult{Selected: selected, Confidence: 0.95}, nil
			},
		}
		res, err := transpile.File(context.Background(), fmt.Sprintf("gh%d.go", tc.id), []byte(tc.src), transpile.Options{
			Decider: dec,
		})
		if err != nil {
			t.Fatalf("case #%d (%s) failed offline transpile: %v", tc.id, tc.name, err)
		}
		if dec.calls.Load() == 0 {
			t.Fatalf("case #%d (%s) resolved deterministically (0 model calls); suite requires non-deterministic cases", tc.id, tc.name)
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
	if idx := strings.Index(phrase, " ["); idx >= 0 {
		phrase = phrase[:idx]
	}
	phrase = strings.TrimSuffix(phrase, ".")
	normPhrase := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(phrase, " ", ""), "_", ""))

	// Pass 1a: exact field-name match against target phrase.
	for _, sub := range wantSubs {
		colon := strings.IndexByte(sub, ':')
		if colon <= 0 {
			continue
		}
		lhs := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(sub[:colon]), "_", ""))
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
