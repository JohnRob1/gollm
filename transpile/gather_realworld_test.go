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

type gatherRealCase struct {
	name             string
	repo             string
	source           string
	expectFailClosed bool
	expectDetOnly    bool
	src              string
	wantSubs         []string
	mockSelect       func(state, instr string, opts []decision.Option) string
}

func buildGatherRealWorldCases() []gatherRealCase {
	return []gatherRealCase{
		{
			name:   "MattermostGitLabLHSData",
			repo:   "mattermost/mattermost-plugin-gitlab",
			source: "server/gitlab/api.go:382",
			src: `package gitlab

import (
	"context"
	"gollm/decide"
)

type UserInfo struct {
	// UserID is the Mattermost user identifier.
	UserID string ` + "`json:\"user_id\"`" + `
	// GitLabUsername is the user's GitLab handle.
	GitLabUsername string ` + "`json:\"gitlab_username\"`" + `
}

type MergeRequest struct {
	ID    int
	Title string
}

type Issue struct {
	ID    int
	Title string
}

type Todo struct {
	ID   int
	Body string
}

type LHSContent struct {
	Reviews        []MergeRequest
	AssignedPRs    []MergeRequest
	AssignedIssues []Issue
	Todos          []Todo
}

// GetReviews returns merge requests where the user is requested as a reviewer.
func GetReviews(ctx context.Context, username string) ([]MergeRequest, error) {
	return nil, nil
}

// GetYourAssignedPrs returns merge requests assigned to the user as author or assignee.
func GetYourAssignedPrs(ctx context.Context, username string) ([]MergeRequest, error) {
	return nil, nil
}

// GetYourAssignedIssues returns open GitLab issues assigned to the user.
func GetYourAssignedIssues(ctx context.Context, username string) ([]Issue, error) {
	return nil, nil
}

// GetToDoList returns pending GitLab todo items for the user.
func GetToDoList(ctx context.Context, username string) ([]Todo, error) {
	return nil, nil
}

func LoadLHSData(ctx context.Context, user UserInfo) (LHSContent, error) {
	return decide.Fetch[LHSContent](ctx, user,
		GetReviews,
		GetYourAssignedPrs,
		GetYourAssignedIssues,
		GetToDoList,
	)
}`,
			wantSubs: []string{
				"Reviews: _g1Res0",
				"AssignedPRs: _g1Res1",
				"AssignedIssues: _g1Res2",
				"Todos: _g1Res3",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				s := strings.ToLower(state)
				switch {
				case strings.Contains(s, "username"):
					return "user.GitLabUsername"
				case strings.Contains(s, "reviews"):
					return "GetReviews"
				case strings.Contains(s, "assigned prs") || strings.Contains(s, "assignedprs"):
					return "GetYourAssignedPrs"
				}
				return ""
			},
		},
		{
			name:          "MatrixCoreUserProfileBFF",
			repo:          "the-zion/matrix-core",
			source:        "app/bff/interface/internal/biz/user.go:136",
			expectDetOnly: true,
			src: `package biz

import (
	"context"
	"gollm/decide"
)

type UserReq struct {
	// UUID is the globally unique account identifier.
	UUID string ` + "`json:\"uuid\"`" + `
}

type BasicProfile struct {
	Username string ` + "`json:\"username\"`" + `
	Company  string ` + "`json:\"company\"`" + `
	// Introduce is the user's personal biography text.
	Introduce string ` + "`json:\"introduce\"`" + `
}

type UserAchievement struct {
	Score    int64 ` + "`json:\"score\"`" + `
	Follow   int64 ` + "`json:\"follow\"`" + `
	Followed int64 ` + "`json:\"followed\"`" + `
}

type CreationStats struct {
	Article     int64 ` + "`json:\"article\"`" + `
	Collections int64 ` + "`json:\"collections\"`" + `
}

type UserProfile struct {
	UUID        string
	Username    string
	Company     string
	Bio         string // user biography text
	Score       int64
	Follow      int64
	Followed    int64
	Article     int64
	Collections int64
}

// GetBasicProfile fetches identity fields for the user.
func GetBasicProfile(ctx context.Context, uuid string) (BasicProfile, error) {
	return BasicProfile{}, nil
}

// GetUserAchievement fetches reputation and follower counts.
func GetUserAchievement(ctx context.Context, uuid string) (UserAchievement, error) {
	return UserAchievement{}, nil
}

// GetCreationUser fetches published content counters.
func GetCreationUser(ctx context.Context, uuid string) (CreationStats, error) {
	return CreationStats{}, nil
}

func LoadUserInfo(ctx context.Context, req UserReq) (UserProfile, error) {
	return decide.Fetch[UserProfile](ctx, req, GetBasicProfile, GetUserAchievement, GetCreationUser)
}`,
			wantSubs: []string{
				"UUID: req.UUID",
				"Username: _g1Res0.Username",
				"Company: _g1Res0.Company",
				"Bio: _g1Res0.Introduce",
				"Score: _g1Res1.Score",
				"Follow: _g1Res1.Follow",
				"Followed: _g1Res1.Followed",
				"Article: _g1Res2.Article",
				"Collections: _g1Res2.Collections",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				if strings.Contains(strings.ToLower(state), "bio") {
					return "GetBasicProfile.Introduce"
				}
				return ""
			},
		},
		{
			name:          "RapidaAIVoiceAuthPrinciple",
			repo:          "rapidaai/voice-ai",
			source:        "api/web-api/internal/service/user/service.go:55",
			expectDetOnly: true,
			src: `package user

import (
	"context"
	"gollm/decide"
)

type AuthLookup struct {
	// UserAuthID is the primary key of the authenticated user account.
	UserAuthID uint64 ` + "`db:\"user_auth_id\"`" + `
}

type UserAuthToken struct {
	// TokenValue is the active bearer auth token string.
	TokenValue string ` + "`db:\"token_value\"`" + `
}

type UserOrganizationRole struct {
	OrgName string ` + "`db:\"org_name\"`" + `
	Role    string ` + "`db:\"role\"`" + `
}

type UserProjectRole struct {
	ProjectID uint64
}

type UserFeaturePermission struct {
	Feature string
}

type AuthPrinciple struct {
	UserAuthID         uint64
	Token              string // active bearer authentication token
	OrgName            string
	Role               string
	UserProjectRoles   []*UserProjectRole
	FeaturePermissions []*UserFeaturePermission
}

// fetchAuthToken loads the active auth token for a user.
func fetchAuthToken(ctx context.Context, userAuthID uint64) (UserAuthToken, error) {
	return UserAuthToken{}, nil
}

// fetchOrgRole loads the user's active organization role.
func fetchOrgRole(ctx context.Context, userAuthID uint64) (UserOrganizationRole, error) {
	return UserOrganizationRole{}, nil
}

// fetchProjectRoles loads all project role bindings for the user.
func fetchProjectRoles(ctx context.Context, userAuthID uint64) ([]*UserProjectRole, error) {
	return nil, nil
}

// fetchPermissions loads all feature permission grants for the user.
func fetchPermissions(ctx context.Context, userAuthID uint64) ([]*UserFeaturePermission, error) {
	return nil, nil
}

func ResolvePrinciple(ctx context.Context, lookup AuthLookup) (AuthPrinciple, error) {
	return decide.Fetch[AuthPrinciple](ctx, lookup,
		fetchAuthToken,
		fetchOrgRole,
		fetchProjectRoles,
		fetchPermissions,
	)
}`,
			wantSubs: []string{
				"UserAuthID: lookup.UserAuthID",
				"Token: _g1Res0.TokenValue",
				"OrgName: _g1Res1.OrgName",
				"Role: _g1Res1.Role",
				"UserProjectRoles: _g1Res2",
				"FeaturePermissions: _g1Res3",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				if strings.Contains(strings.ToLower(state), "token") {
					return "fetchAuthToken.TokenValue"
				}
				return ""
			},
		},
		{
			name:   "AnimeGoSocialProfileFlags",
			repo:   "lawrenceli0228/animego",
			source: "go-api/internal/social/profile.go:76",
			src: `package social

import (
	"context"
	"gollm/decide"
)

type ProfileQuery struct {
	// ViewerID is the authenticated requester viewing the profile.
	ViewerID int64 ` + "`json:\"viewer_id\"`" + `
	// TargetUserID is the profile owner being viewed.
	TargetUserID int64 ` + "`json:\"target_user_id\"`" + `
}

type ProfileCounts struct {
	Followers int ` + "`json:\"followers\"`" + `
	Following int ` + "`json:\"following\"`" + `
}

type WatchingRow struct {
	Title string
}

type ProfileView struct {
	Followers       int
	Following       int
	Watching        []WatchingRow
	IsFollowing     bool // true when the viewer follows the target user
	IsBlocked       bool // true when a symmetric block exists in either direction
	BlockedByViewer bool // true when the viewer specifically blocked the target user
}

// GetProfileCounts loads follower and following totals for the target profile.
func GetProfileCounts(ctx context.Context, targetUserID int64) (ProfileCounts, error) {
	return ProfileCounts{}, nil
}

// ListProfileWatching returns anime currently watched by the target profile user.
func ListProfileWatching(ctx context.Context, targetUserID int64) ([]WatchingRow, error) {
	return nil, nil
}

// FollowExists reports whether the viewer follows the target user.
func FollowExists(ctx context.Context, viewerID, targetUserID int64) (bool, error) {
	return false, nil
}

// UserBlockExists reports whether a symmetric block exists between viewer and target in either direction.
func UserBlockExists(ctx context.Context, viewerID, targetUserID int64) (bool, error) {
	return false, nil
}

// UserBlockedTarget reports directionally whether the viewer blocked the target user.
func UserBlockedTarget(ctx context.Context, viewerID, targetUserID int64) (bool, error) {
	return false, nil
}

func LoadProfile(ctx context.Context, q ProfileQuery) (ProfileView, error) {
	return decide.Fetch[ProfileView](ctx, q,
		GetProfileCounts,
		ListProfileWatching,
		FollowExists,
		UserBlockExists,
		UserBlockedTarget,
	)
}`,
			wantSubs: []string{
				"Followers: _g1Res0.Followers",
				"Following: _g1Res0.Following",
				"Watching: _g1Res1",
				"IsFollowing: _g1Res2",
				"IsBlocked: _g1Res3",
				"BlockedByViewer: _g1Res4",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				s := strings.ToLower(state)
				switch {
				case strings.Contains(s, "is following"):
					return "FollowExists"
				case strings.Contains(s, "is blocked"):
					return "UserBlockExists"
				case strings.Contains(s, "blocked by viewer"):
					return "UserBlockedTarget"
				}
				return ""
			},
		},
		{
			name:   "GitFusionUserOrganizationsPtr",
			repo:   "KubeRocketCI/gitfusion",
			source: "internal/services/github/github.go:238",
			src: `package github

import (
	"context"
	"gollm/decide"
)

type UserReq struct {
	Login string ` + "`json:\"login\"`" + `
}

type GitHubUser struct {
	ID int64 ` + "`json:\"id\"`" + `
	// Login is the user's GitHub account handle.
	Login     string ` + "`json:\"login\"`" + `
	AvatarURL string ` + "`json:\"avatar_url\"`" + `
}

type Organization struct {
	Name string
}

type UserOrgsView struct {
	ID        int64
	Handle    string // user GitHub login handle
	AvatarURL string
	Orgs      []Organization
}

// GetCurrentUser fetches the GitHub user record.
func GetCurrentUser(ctx context.Context, login string) (*GitHubUser, error) {
	return &GitHubUser{}, nil
}

// ListOrgMemberships lists active organizations for the user.
func ListOrgMemberships(ctx context.Context, login string) ([]Organization, error) {
	return nil, nil
}

func LoadUserOrgs(ctx context.Context, req UserReq) (UserOrgsView, error) {
	return decide.Fetch[UserOrgsView](ctx, req, GetCurrentUser, ListOrgMemberships)
}`,
			wantSubs: []string{
				"if _g1Res0 == nil",
				`fmt.Errorf("GetCurrentUser: returned nil")`,
				"ID: _g1Res0.ID",
				"Handle: _g1Res0.Login",
				"AvatarURL: _g1Res0.AvatarURL",
				"Orgs: _g1Res1",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				if strings.Contains(strings.ToLower(state), "handle") {
					return "GetCurrentUser.Login"
				}
				return ""
			},
		},
		{
			name:   "EasyCLAManagerDetails",
			repo:   "linuxfoundation/easycla",
			source: "cla-backend-go/v2/my_clas/service.go:601",
			src: `package myclas

import (
	"context"
	"gollm/decide"
)

type ItemSignature struct {
	// SignatureProjectID is the CLA Group project identifier.
	SignatureProjectID string ` + "`json:\"signature_project_id\"`" + `
	// SignatureUserCompanyID is the user's company identifier.
	SignatureUserCompanyID string ` + "`json:\"signature_user_company_id\"`" + `
}

type ProjectInfo struct {
	// Name is the human-readable project name.
	Name string ` + "`json:\"name\"`" + `
}

type Company struct {
	CompanyName       string ` + "`json:\"company_name\"`" + `
	CompanyExternalID string ` + "`json:\"company_external_id\"`" + `
}

type CorporateSignature struct {
	SignatureID string ` + "`json:\"signature_id\"`" + `
}

type ManagerDetails struct {
	CLAGroupID   string
	CLAGroupName string // name of the CLA group
	ProjectName  string // name of the project
	CompanyName  string
	CompanySFID  string // Salesforce external ID for the company
	CCLA         *CorporateSignature
}

// FetchCLAGroupName returns the display name of a CLA group by project ID.
func FetchCLAGroupName(ctx context.Context, projectID string) (string, error) {
	return "", nil
}

// FetchProjectInfo loads metadata for the CLA project.
func FetchProjectInfo(ctx context.Context, projectID string) (ProjectInfo, error) {
	return ProjectInfo{}, nil
}

// FetchCompany loads the company record for a company ID.
func FetchCompany(ctx context.Context, companyID string) (*Company, error) {
	return &Company{}, nil
}

// GetCorporateSignature loads the covering corporate CLA signature.
func GetCorporateSignature(ctx context.Context, projectID, companyID string) (*CorporateSignature, error) {
	return &CorporateSignature{}, nil
}

func LoadManagerDetails(ctx context.Context, sig ItemSignature) (ManagerDetails, error) {
	return decide.Fetch[ManagerDetails](ctx, sig,
		FetchCLAGroupName,
		FetchProjectInfo,
		FetchCompany,
		GetCorporateSignature,
		ManagerDetails{CLAGroupID: sig.SignatureProjectID},
	)
}`,
			wantSubs: []string{
				"if _g1Res2 == nil",
				`fmt.Errorf("FetchCompany: returned nil")`,
				"CLAGroupID: sig.SignatureProjectID",
				"CLAGroupName: _g1Res0",
				"ProjectName: _g1Res1.Name",
				"CompanyName: _g1Res2.CompanyName",
				"CompanySFID: _g1Res2.CompanyExternalID",
				"CCLA: _g1Res3",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				s := strings.ToLower(state)
				switch {
				case strings.Contains(s, "project id"):
					return "sig.SignatureProjectID"
				case strings.Contains(s, "company id"):
					return "sig.SignatureUserCompanyID"
				case strings.Contains(s, "cla group name"):
					return "FetchCLAGroupName"
				case strings.Contains(s, "project name"):
					return "FetchProjectInfo.Name"
				case strings.Contains(s, "company sfid"):
					return "FetchCompany.CompanyExternalID"
				}
				return ""
			},
		},
		{
			name:   "PacaProjectDashboardStats",
			repo:   "Paca-AI/paca",
			source: "services/api/internal/transport/http/handler/project_handler.go:358",
			src: `package handler

import (
	"context"
	"gollm/decide"
)

type StatsScope struct {
	ProjectIDs []string
}

type WorkspaceStats struct {
	OpenTaskCount   int64 // number of open tasks across accessible projects
	TeamMemberCount int64 // total team members across all users
	AIAgentCount    int64 // distinct AI agents assigned to accessible projects
}

// CountOpenTasksByProjects counts open tasks across the given project IDs.
func CountOpenTasksByProjects(ctx context.Context, projectIDs []string) (int64, error) {
	return 0, nil
}

// CountUsers returns the total number of team members in the users table.
func CountUsers(ctx context.Context) (int64, error) {
	return 0, nil
}

// CountDistinctAgentsByProjects counts distinct AI agents across the given project IDs.
func CountDistinctAgentsByProjects(ctx context.Context, projectIDs []string) (int64, error) {
	return 0, nil
}

func LoadWorkspaceStats(ctx context.Context, scope StatsScope) (WorkspaceStats, error) {
	return decide.Fetch[WorkspaceStats](ctx, scope,
		CountOpenTasksByProjects,
		CountUsers,
		CountDistinctAgentsByProjects,
	)
}`,
			wantSubs: []string{
				"OpenTaskCount: _g1Res0",
				"TeamMemberCount: _g1Res1",
				"AIAgentCount: _g1Res2",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				s := strings.ToLower(state)
				switch {
				case strings.Contains(s, "open task count"):
					return "CountOpenTasksByProjects"
				case strings.Contains(s, "team member count"):
					return "CountUsers"
				case strings.Contains(s, "agent count"):
					return "CountDistinctAgentsByProjects"
				}
				return ""
			},
		},
		{
			name:          "RidusMOrderComponents",
			repo:          "RidusM/Order-Service",
			source:        "internal/service/service.go:410",
			expectDetOnly: true,
			src: `package service

import (
	"context"
	"gollm/decide"
)

type OrderQuery struct {
	OrderUID string
}

type Delivery struct {
	Address string
	City    string
}

type Payment struct {
	Amount   int
	Currency string
}

type Item struct {
	Name  string
	Price int
}

type OrderBundle struct {
	OrderUID string
	Address  string
	City     string
	Amount   int
	Currency string
	Items    []*Item
}

func getDelivery(ctx context.Context, orderUID string) (*Delivery, error) {
	return &Delivery{}, nil
}

func getPayment(ctx context.Context, orderUID string) (*Payment, error) {
	return &Payment{}, nil
}

func getItems(ctx context.Context, orderUID string) ([]*Item, error) {
	return nil, nil
}

func FetchOrderBundle(ctx context.Context, q OrderQuery) (OrderBundle, error) {
	return decide.Fetch[OrderBundle](ctx, q, getDelivery, getPayment, getItems)
}`,
			wantSubs: []string{
				"if _g1Res0 == nil",
				"if _g1Res1 == nil",
				"OrderUID: q.OrderUID",
				"Address: _g1Res0.Address",
				"City: _g1Res0.City",
				"Amount: _g1Res1.Amount",
				"Currency: _g1Res1.Currency",
				"Items: _g1Res2",
			},
		},
		{
			name:   "TwitterGatewayUserTimeline",
			repo:   "twitter-learn-cloud-development/backend-services",
			source: "internal/gateway/handler/user_handler.go:407",
			src: `package handler

import (
	"context"
	"gollm/decide"
)

type ProfileReq struct {
	UserID uint64
}

type User struct {
	Username string ` + "`json:\"username\"`" + `
	Bio      string ` + "`json:\"bio\"`" + `
}

type FollowStats struct {
	// FollowerCount is the number of accounts following this user.
	FollowerCount int64 ` + "`json:\"follower_count\"`" + `
	// FolloweeCount is the number of accounts this user follows.
	FolloweeCount int64 ` + "`json:\"followee_count\"`" + `
}

type Tweet struct {
	ID   string
	Text string
}

type UserTimelineResponse struct {
	Tweets []Tweet
}

type UserTimelineView struct {
	Username  string
	Bio       string
	Followers int64 // number of accounts following this user
	Following int64 // number of accounts this user follows
	Tweets    []Tweet
}

// GetProfile loads the user identity and bio.
func GetProfile(ctx context.Context, userID uint64) (*User, error) {
	return &User{}, nil
}

// GetFollowStats loads follower and followee counters.
func GetFollowStats(ctx context.Context, userID uint64) (*FollowStats, error) {
	return &FollowStats{}, nil
}

// GetUserTimeline loads recent tweets authored by the user.
func GetUserTimeline(ctx context.Context, userID uint64) (*UserTimelineResponse, error) {
	return &UserTimelineResponse{}, nil
}

func LoadUserTimeline(ctx context.Context, req ProfileReq) (UserTimelineView, error) {
	return decide.Fetch[UserTimelineView](ctx, req, GetProfile, GetFollowStats, GetUserTimeline)
}`,
			wantSubs: []string{
				"if _g1Res0 == nil",
				"if _g1Res1 == nil",
				"if _g1Res2 == nil",
				"Username: _g1Res0.Username",
				"Bio: _g1Res0.Bio",
				"Followers: _g1Res1.FollowerCount",
				"Following: _g1Res1.FolloweeCount",
				"Tweets: _g1Res2.Tweets",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				s := strings.ToLower(state)
				switch {
				case strings.Contains(s, "followers"):
					return "GetFollowStats.FollowerCount"
				case strings.Contains(s, "following"):
					return "GetFollowStats.FolloweeCount"
				}
				return ""
			},
		},
		{
			name:   "FocusNestUserProfileAssign",
			repo:   "FocusNestProject/focusnest-services",
			source: "user-service/internal/user/service.go:41",
			src: `package user

import (
	"context"
	"gollm/decide"
)

type ProfileInput struct {
	// UserID is the unique identifier for the user.
	UserID string ` + "`json:\"user_id\"`" + `
	// Timezone is the IANA timezone name for localization.
	Timezone string ` + "`json:\"timezone\"`" + `
}

type Profile struct {
	DisplayName string ` + "`json:\"display_name\"`" + `
	Email       string ` + "`json:\"email\"`" + `
}

type ProfileMetadata struct {
	LocalDate  string ` + "`json:\"local_date\"`" + `
	StreakDays int    ` + "`json:\"streak_days\"`" + `
}

type ProfileResponse struct {
	UserID      string
	DisplayName string
	Email       string
	LocalDate   string
	StreakDays  int
}

// GetProfile loads the core user profile record.
func GetProfile(ctx context.Context, userID string) (*Profile, error) {
	return &Profile{}, nil
}

// GetProfileMetadata computes localized streak metadata using the user's IANA timezone.
func GetProfileMetadata(ctx context.Context, userID, tz string) (ProfileMetadata, error) {
	return ProfileMetadata{}, nil
}

func BuildProfile(ctx context.Context, in ProfileInput) (*ProfileResponse, error) {
	resp, err := decide.Fetch[ProfileResponse](ctx, in, GetProfile, GetProfileMetadata)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}`,
			wantSubs: []string{
				"if _g1Err == nil && _g1Res0 == nil",
				"UserID: in.UserID",
				"DisplayName: _g1Res0.DisplayName",
				"Email: _g1Res0.Email",
				"LocalDate: _g1Res1.LocalDate",
				"StreakDays: _g1Res1.StreakDays",
				"resp, err := _g1Out, _g1Err",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				if strings.Contains(strings.ToLower(state), "tz") {
					return "in.Timezone"
				}
				return ""
			},
		},
		{
			name:   "MikenaiGoWorkUserPageOverride",
			repo:   "mikenai/gowork",
			source: "compose/handlers/handler.go:42",
			src: `package handlers

import (
	"context"
	"gollm/decide"
)

type PageReq struct {
	UserID string
}

type Post struct {
	ID string
}

type Profile struct {
	// Tagline is the user's short profile headline.
	Tagline string ` + "`json:\"tagline\"`" + `
}

type User struct {
	Name string ` + "`json:\"name\"`" + `
}

type UserPageResponse struct {
	Posts    []Post
	Headline string // short profile headline
	Name     string
	Version  string
}

// GetPosts loads posts authored by the user.
func GetPosts(ctx context.Context, userID string) ([]Post, error) {
	return nil, nil
}

// GetProfile loads the user profile metadata.
func GetProfile(ctx context.Context, userID string) (Profile, error) {
	return Profile{}, nil
}

// GetUser loads the core user record.
func GetUser(ctx context.Context, userID string) (User, error) {
	return User{}, nil
}

func UserPage(ctx context.Context, req PageReq) (UserPageResponse, error) {
	return decide.Fetch[UserPageResponse](ctx, req, GetPosts, GetProfile, GetUser, UserPageResponse{
		Version: "v1",
	})
}`,
			wantSubs: []string{
				"Posts: _g1Res0",
				"Headline: _g1Res1.Tagline",
				"Name: _g1Res2.Name",
				`Version: "v1"`,
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				if strings.Contains(strings.ToLower(state), "headline") {
					return "GetProfile.Tagline"
				}
				return ""
			},
		},
		{
			name:   "CartRelayQuoteDependencies",
			repo:   "pamidu1540/cartrelay",
			source: "engine/grpc_orders.go:94",
			src: `package engine

import (
	"context"
	"gollm/decide"
)

type QuoteReq struct {
	// WarehouseLat is the origin warehouse latitude.
	WarehouseLat float64 ` + "`json:\"warehouse_lat\"`" + `
	// WarehouseLon is the origin warehouse longitude.
	WarehouseLon float64 ` + "`json:\"warehouse_lon\"`" + `
	// UserLat is the destination customer latitude.
	UserLat float64 ` + "`json:\"user_lat\"`" + `
	// UserLon is the destination customer longitude.
	UserLon float64 ` + "`json:\"user_lon\"`" + `
	ItemIDs []string
}

type SystemSettings struct {
	BaseFee float64
}

type Item struct {
	ID string
}

type QuoteDeps struct {
	BaseFee    float64
	Items      map[string]Item
	DistanceKM float64 // driving distance in kilometers
}

// GetSystemSettings fetches pricing configuration.
func GetSystemSettings(ctx context.Context) (*SystemSettings, error) {
	return &SystemSettings{}, nil
}

// DBGetItemsByIDs fetches catalog items keyed by ID.
func DBGetItemsByIDs(ctx context.Context, itemIDs []string) (map[string]Item, error) {
	return nil, nil
}

// FetchMapboxDistance computes driving distance in kilometers between origin and destination coordinates.
func FetchMapboxDistance(ctx context.Context, originLat, originLon, destLat, destLon float64) (float64, error) {
	return 0, nil
}

func LoadQuoteDeps(ctx context.Context, req QuoteReq) (QuoteDeps, error) {
	return decide.Fetch[QuoteDeps](ctx, req,
		GetSystemSettings,
		DBGetItemsByIDs,
		FetchMapboxDistance,
	)
}`,
			wantSubs: []string{
				"if _g1Res0 == nil",
				"BaseFee: _g1Res0.BaseFee",
				"Items: _g1Res1",
				"DistanceKM: _g1Res2",
			},
			mockSelect: func(state, _ string, _ []decision.Option) string {
				s := strings.ToLower(state)
				switch {
				case strings.Contains(s, "origin lat"):
					return "req.WarehouseLat"
				case strings.Contains(s, "origin lon"):
					return "req.WarehouseLon"
				case strings.Contains(s, "dest lat"):
					return "req.UserLat"
				case strings.Contains(s, "dest lon"):
					return "req.UserLon"
				case strings.Contains(s, "distance km"):
					return "FetchMapboxDistance"
				}
				return ""
			},
		},
		{
			name:             "ZeroEvidenceScatterGatherFailClosed",
			repo:             "gollm/hell",
			source:           "gather_realworld_test.go",
			expectFailClosed: true,
			src: `package hell

import (
	"context"
	"gollm/decide"
)

type Input struct {
	ID string
}

type Out struct {
	Value string
}

func loadA(ctx context.Context, id string) (string, error) { return id, nil }
func loadB(ctx context.Context, id string) (string, error) { return id, nil }

func Run(ctx context.Context, in Input) (Out, error) {
	return decide.Fetch[Out](ctx, in, loadA, loadB)
}`,
		},
	}
}

func TestGatherRealWorldOffline(t *testing.T) {
	for _, tc := range buildGatherRealWorldCases() {
		t.Run(tc.name, func(t *testing.T) {
			dec := &mockDecider{
				fn: func(state, instr string, opts []decision.Option) (decision.ChoiceResult, error) {
					if tc.expectFailClosed {
						t.Fatalf("%s must fail closed before calling model (state=%s)", tc.name, state)
					}
					if tc.mockSelect == nil {
						t.Fatalf("%s expected deterministic resolution, got Choice call: %s", tc.name, state)
					}
					sel := tc.mockSelect(state, instr, opts)
					if sel == "" {
						t.Fatalf("%s mockSelect returned empty for state=%q opts=%+v", tc.name, state, opts)
					}
					return decision.ChoiceResult{Selected: sel, Confidence: 0.95}, nil
				},
			}
			res, err := transpile.File(context.Background(), tc.name+".go", []byte(tc.src), transpile.Options{Decider: dec})
			if tc.expectFailClosed {
				if err == nil || !strings.Contains(err.Error(), "no evidence") {
					t.Fatalf("%s expected zero-evidence fail-closed, got: %v", tc.name, err)
				}
				if dec.calls.Load() != 0 {
					t.Fatalf("%s should make 0 model calls, got %d", tc.name, dec.calls.Load())
				}
				return
			}
			if err != nil {
				t.Fatalf("%s failed offline transpile: %v", tc.name, err)
			}
			if !tc.expectDetOnly && dec.calls.Load() == 0 {
				t.Fatalf("%s made 0 model calls; expected non-deterministic Choice resolution", tc.name)
			}
			got := string(res.GoSource)
			for _, sub := range tc.wantSubs {
				if !strings.Contains(got, sub) {
					t.Fatalf("%s missing %q in emitted Go:\n%s", tc.name, sub, got)
				}
			}
		})
	}
}

func TestLiveGatherRealWorld(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live decide.Fetch real-world benchmark")
	}
	ctx := context.Background()
	t.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	passed, failClosed, wrong := 0, 0, 0
	for _, tc := range buildGatherRealWorldCases() {
		res, err := transpile.File(ctx, tc.name+".go", []byte(tc.src), transpile.Options{
			Model:         "coba:1b",
			MinConfidence: 0.70,
			MinMargin:     0.40,
		})
		if err != nil {
			failClosed++
			t.Logf("[FAIL_CLOSED] %s (%s): %v", tc.name, tc.repo, err)
			continue
		}
		got := string(res.GoSource)
		if !tc.expectFailClosed && matchesAll(got, tc.wantSubs) {
			passed++
			t.Logf("[PASS       ] %s (%s)", tc.name, tc.repo)
		} else {
			wrong++
			t.Logf("[WRONG      ] %s (%s)\n%s", tc.name, tc.repo, got)
		}
	}
	t.Logf("LIVE DECIDE.GATHER SUMMARY: pass=%d fail_closed=%d wrong=%d (total=%d)", passed, failClosed, wrong, passed+failClosed+wrong)
	if wrong > 0 {
		t.Fatalf("expected 0 wrong emissions, got %d", wrong)
	}
}
