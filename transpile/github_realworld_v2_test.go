package transpile_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/decision/noul"
	"gollm/transpile"
)

func buildGitHubRealWorldV2() []ghRealCase {
	return []ghRealCase{
		// 101. navidrome/navidrome — server/jellyfin/dto/mappers.go:105 (MediaSourceFromMediaFile (Container<-Suffix, Name<-Title))
		{
			id: 101, repo: "navidrome/navidrome", source: "server/jellyfin/dto/mappers.go:105",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/jellyfin/dto/mappers.go#L105",
			name:     "MediaSourceFromMediaFile (Container<-Suffix, Name<-Title)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype MediaFile struct {\n\tID      string `db:\"id\" json:\"id\"`\n\tTitle   string `db:\"title\" json:\"title\"`\n\tAlbum   string `db:\"album\" json:\"album\"`\n\tSuffix  string `db:\"suffix\" json:\"suffix\"`\n\tSize    int64  `db:\"size\" json:\"size\"`\n\tBitRate int    `db:\"bit_rate\" json:\"bitRate\"`\n\tCodec   string `db:\"codec\" json:\"codec\"`\n}\n\ntype MediaSourceInfo struct {\n\tContainer string `json:\"Container,omitempty\"`\n\tName      string `json:\"Name,omitempty\"`\n\tSize      int64  `json:\"Size,omitempty\"`\n}\n\nfunc MediaSourceFromMediaFile(mf MediaFile) MediaSourceInfo {\n\treturn decide.From[MediaSourceInfo](mf)\n}",
			wantSubs: []string{"Container: mf.Suffix", "Name: mf.Title", "Size: mf.Size"},
		},
		// 102. navidrome/navidrome — server/jellyfin/dto/mappers.go:152 (UserData (IsFavorite<-Starred))
		{
			id: 102, repo: "navidrome/navidrome", source: "server/jellyfin/dto/mappers.go:152",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/jellyfin/dto/mappers.go#L152",
			name:     "UserData (IsFavorite<-Starred)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Annotations struct {\n\tPlayCount int64 `db:\"play_count\" json:\"playCount,omitempty\"`\n\tRating    int   `db:\"rating\" json:\"rating,omitempty\"`\n\tStarred   bool  `db:\"starred\" json:\"starred,omitempty\"`\n\tIsPrivate bool  `db:\"is_private\" json:\"isPrivate,omitempty\"`\n}\n\ntype UserItemDataDto struct {\n\tIsFavorite bool `json:\"IsFavorite\"`\n}\n\nfunc ToUserItemData(a Annotations) UserItemDataDto {\n\treturn decide.From[UserItemDataDto](a)\n}",
			wantSubs: []string{"IsFavorite: a.Starred"},
		},
		// 103. navidrome/navidrome — server/jellyfin/dto/mappers.go:175 (SongToBaseItem (Name<-Title, Container<-Suffix, RGTrackGain))
		{
			id: 103, repo: "navidrome/navidrome", source: "server/jellyfin/dto/mappers.go:175",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/jellyfin/dto/mappers.go#L175",
			name:     "SongToBaseItem (Name<-Title, Container<-Suffix, RGTrackGain)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype MediaFile struct {\n\tTitle       string   `db:\"title\" json:\"title\"`\n\tAlbum       string   `db:\"album\" json:\"album\"`\n\tAlbumArtist string   `db:\"album_artist\" json:\"albumArtist\"`\n\tSuffix      string   `db:\"suffix\" json:\"suffix\"`\n\tCodec       string   `db:\"codec\" json:\"codec\"`\n\tRGTrackGain *float64 `db:\"rg_track_gain\" json:\"rgTrackGain\"` // ReplayGain track gain in dB\n\tRGAlbumGain *float64 `db:\"rg_album_gain\" json:\"rgAlbumGain\"` // ReplayGain album gain in dB\n\tRGTrackPeak *float64 `db:\"rg_track_peak\" json:\"rgTrackPeak\"`\n\tRGAlbumPeak *float64 `db:\"rg_album_peak\" json:\"rgAlbumPeak\"`\n}\n\ntype BaseItemDto struct {\n\tName                   string   `json:\"Name\"`\n\tAlbum                  string   `json:\"Album,omitempty\"`\n\tAlbumArtist            string   `json:\"AlbumArtist,omitempty\"`\n\tContainer              string   `json:\"Container,omitempty\"`\n\tNormalizationGain      *float64 `json:\"NormalizationGain,omitempty\"`\n\tAlbumNormalizationGain *float64 `json:\"AlbumNormalizationGain,omitempty\"`\n}\n\nfunc SongToBaseItem(mf MediaFile) BaseItemDto {\n\treturn decide.From[BaseItemDto](mf)\n}",
			wantSubs: []string{"Name: mf.Title", "Album: mf.Album", "AlbumArtist: mf.AlbumArtist", "Container: mf.Suffix", "NormalizationGain: mf.RGTrackGain", "AlbumNormalizationGain: mf.RGAlbumGain"},
		},
		// 104. navidrome/navidrome — server/jellyfin/dto/mappers.go:282 (AlbumToBaseItem (ChildCount<-SongCount, NormalizationGain<-RGAlbumGain))
		{
			id: 104, repo: "navidrome/navidrome", source: "server/jellyfin/dto/mappers.go:282",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/jellyfin/dto/mappers.go#L282",
			name:     "AlbumToBaseItem (ChildCount<-SongCount, NormalizationGain<-RGAlbumGain)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Album struct {\n\tName        string   `db:\"name\" json:\"name\"`\n\tAlbumArtist string   `db:\"album_artist\" json:\"albumArtist\"`\n\tSongCount   int      `db:\"song_count\" json:\"songCount\"`\n\tMaxYear     int      `db:\"max_year\" json:\"maxYear\"`\n\tMinYear     int      `db:\"min_year\" json:\"minYear\"`\n\tRGAlbumGain *float64 `db:\"rg_album_gain\" json:\"rgAlbumGain\"` // album ReplayGain gain in dB\n\tRGAlbumPeak *float64 `db:\"rg_album_peak\" json:\"rgAlbumPeak\"` // album ReplayGain peak\n}\n\ntype AlbumItemDto struct {\n\tName              string   `json:\"Name\"`\n\tAlbumArtist       string   `json:\"AlbumArtist,omitempty\"`\n\tChildCount        int      `json:\"ChildCount,omitempty\"`\n\tNormalizationGain *float64 `json:\"NormalizationGain,omitempty\"`\n}\n\nfunc AlbumToBaseItem(al Album) AlbumItemDto {\n\treturn decide.From[AlbumItemDto](al)\n}",
			wantSubs: []string{"Name: al.Name", "AlbumArtist: al.AlbumArtist", "ChildCount: al.SongCount", "NormalizationGain: al.RGAlbumGain"},
		},
		// 105. navidrome/navidrome — server/jellyfin/dto/mappers.go:523 (MediaSourceFromRadio (Path<-StreamUrl))
		{
			id: 105, repo: "navidrome/navidrome", source: "server/jellyfin/dto/mappers.go:523",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/jellyfin/dto/mappers.go#L523",
			name:     "MediaSourceFromRadio (Path<-StreamUrl)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Radio struct {\n\tID            string `db:\"id\" json:\"id\"`\n\tStreamUrl     string `db:\"stream_url\" json:\"streamUrl\"`\n\tName          string `db:\"name\" json:\"name\"`\n\tHomePageUrl   string `db:\"home_page_url\" json:\"homePageUrl\"`\n\tUploadedImage string `db:\"uploaded_image\" json:\"uploadedImage,omitempty\"`\n}\n\ntype RadioMediaSource struct {\n\tPath string `json:\"Path,omitempty\"`\n\tName string `json:\"Name,omitempty\"`\n}\n\nfunc MediaSourceFromRadio(rd Radio) RadioMediaSource {\n\treturn decide.From[RadioMediaSource](rd)\n}",
			wantSubs: []string{"Path: rd.StreamUrl", "Name: rd.Name"},
		},
		// 106. navidrome/navidrome — server/apiv1/dto.go:189 (toRelease (Year<-MaxYear, TrackCount<-SongCount))
		{
			id: 106, repo: "navidrome/navidrome", source: "server/apiv1/dto.go:189",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/apiv1/dto.go#L189",
			name:     "toRelease (Year<-MaxYear, TrackCount<-SongCount)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Album struct {\n\tName        string  `db:\"name\" json:\"name\"`\n\tMaxYear     int     `db:\"max_year\" json:\"maxYear\"`\n\tMinYear     int     `db:\"min_year\" json:\"minYear\"`\n\tSongCount   int     `db:\"song_count\" json:\"songCount\"`\n\tDuration    float32 `db:\"duration\" json:\"duration\"`\n\tCompilation bool    `db:\"compilation\" json:\"compilation\"`\n}\n\ntype Release struct {\n\tName        string  `json:\"name\"`\n\tYear        *int    `json:\"year,omitempty\"`\n\tTrackCount  int     `json:\"trackCount\"`\n\tDuration    float32 `json:\"duration\"`\n\tCompilation bool    `json:\"compilation\"`\n}\n\nfunc toRelease(al Album) Release {\n\treturn decide.From[Release](al)\n}",
			wantSubs: []string{"Name: al.Name", "_ptr1 := al.MaxYear", "Year: &_ptr1", "TrackCount: al.SongCount", "Duration: al.Duration", "Compilation: al.Compilation"},
		},
		// 107. navidrome/navidrome — server/apiv1/dto.go:154 (toTrack dates (RecordingDate<-Date))
		{
			id: 107, repo: "navidrome/navidrome", source: "server/apiv1/dto.go:154",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/apiv1/dto.go#L154",
			name:     "toTrack dates (RecordingDate<-Date)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype MediaFile struct {\n\tTitle        string `db:\"title\" json:\"title\"`\n\tDate         string `db:\"date\" json:\"date,omitempty\"`\n\tOriginalDate string `db:\"original_date\" json:\"originalDate,omitempty\"`\n\tReleaseDate  string `db:\"release_date\" json:\"releaseDate,omitempty\"`\n\tComment      string `db:\"comment\" json:\"comment,omitempty\"`\n}\n\ntype TrackDates struct {\n\tRecordingDate string `json:\"recordingDate,omitempty\"`\n\tOriginalDate  string `json:\"originalDate,omitempty\"`\n\tReleaseDate   string `json:\"releaseDate,omitempty\"`\n}\n\nfunc toTrackDates(mf MediaFile) TrackDates {\n\treturn decide.From[TrackDates](mf)\n}",
			wantSubs: []string{"RecordingDate: mf.Date", "OriginalDate: mf.OriginalDate", "ReleaseDate: mf.ReleaseDate"},
		},
		// 108. navidrome/navidrome — server/apiv1/dto.go:54 (toGrantCreated AuthUser (Username<-UserName))
		{
			id: 108, repo: "navidrome/navidrome", source: "server/apiv1/dto.go:54",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/apiv1/dto.go#L54",
			name:     "toGrantCreated AuthUser (Username<-UserName)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype User struct {\n\tID       string `db:\"id\" json:\"id\"`\n\tUserName string `db:\"user_name\" json:\"userName\"`\n\tName     string `db:\"name\" json:\"name\"`\n\tEmail    string `db:\"email\" json:\"email\"`\n\tIsAdmin  bool   `db:\"is_admin\" json:\"isAdmin\"`\n}\n\ntype AuthUser struct {\n\tId       string `json:\"id\"`\n\tUsername string `json:\"username\"`\n\tName     string `json:\"name\"`\n\tIsAdmin  bool   `json:\"isAdmin\"`\n}\n\nfunc toAuthUser(u User) AuthUser {\n\treturn decide.From[AuthUser](u)\n}",
			wantSubs: []string{"Id: u.ID", "Username: u.UserName", "Name: u.Name", "IsAdmin: u.IsAdmin"},
		},
		// 109. navidrome/navidrome — server/apiv1/dto.go:258 (toArtist (ReleaseCount<-AlbumCount, TrackCount<-SongCount))
		{
			id: 109, repo: "navidrome/navidrome", source: "server/apiv1/dto.go:258",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/apiv1/dto.go#L258",
			name:     "toArtist (ReleaseCount<-AlbumCount, TrackCount<-SongCount)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Artist struct {\n\tID         string `db:\"id\" json:\"id\"`\n\tName       string `db:\"name\" json:\"name\"`\n\tAlbumCount int    `db:\",readonly\" json:\"albumCount,omitempty\"`\n\tSongCount  int    `db:\",readonly\" json:\"songCount,omitempty\"`\n\tMissing    bool   `db:\"missing\" json:\"missing\"`\n}\n\ntype APIArtist struct {\n\tId           string `json:\"id\"`\n\tName         string `json:\"name\"`\n\tReleaseCount int    `json:\"releaseCount,omitempty\"`\n\tTrackCount   int    `json:\"trackCount,omitempty\"`\n}\n\nfunc toArtist(a Artist) APIArtist {\n\treturn decide.From[APIArtist](a)\n}",
			wantSubs: []string{"Id: a.ID", "Name: a.Name", "ReleaseCount: a.AlbumCount", "TrackCount: a.SongCount"},
		},
		// 110. navidrome/navidrome — server/apiv1/dto.go:35 (toGrant (Id<-ID, LastUsedIp<-LastUsedIP))
		{
			id: 110, repo: "navidrome/navidrome", source: "server/apiv1/dto.go:35",
			url:      "https://github.com/navidrome/navidrome/blob/master/server/apiv1/dto.go#L35",
			name:     "toGrant (Id<-ID, LastUsedIp<-LastUsedIP)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Grant struct {\n\tID            string `db:\"id\" json:\"id\"`\n\tUserID        string `db:\"user_id\" json:\"userId\"`\n\tName          string `db:\"name\" json:\"name\"`\n\tClient        string `db:\"client\" json:\"client\"`\n\tClientVersion string `db:\"client_version\" json:\"clientVersion\"`\n\tProvider      string `db:\"provider\" json:\"provider\"`\n\tLastUsedIP    string `db:\"last_used_ip\" json:\"lastUsedIp\"`\n}\n\ntype APIGrant struct {\n\tId            string `json:\"id\"`\n\tName          string `json:\"name\"`\n\tClient        string `json:\"client\"`\n\tClientVersion string `json:\"clientVersion,omitempty\"`\n\tProvider      string `json:\"provider\"`\n\tLastUsedIp    string `json:\"lastUsedIp,omitempty\"`\n}\n\nfunc toGrant(g Grant) APIGrant {\n\treturn decide.From[APIGrant](g)\n}",
			wantSubs: []string{"Id: g.ID", "Name: g.Name", "Client: g.Client", "ClientVersion: g.ClientVersion", "Provider: g.Provider", "LastUsedIp: g.LastUsedIP"},
		},
		// 111. coder/coder — codersdk/agentsdk/convert.go:59 (ManifestFromProto (OwnerName<-OwnerUsername, MOTDFile<-MotdPath))
		{
			id: 111, repo: "coder/coder", source: "codersdk/agentsdk/convert.go:59",
			url:      "https://github.com/coder/coder/blob/main/codersdk/agentsdk/convert.go#L59",
			name:     "ManifestFromProto (OwnerName<-OwnerUsername, MOTDFile<-MotdPath)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ProtoManifest struct {\n\tAgentName          string `json:\"agent_name,omitempty\"`\n\tOwnerUsername      string `json:\"owner_username,omitempty\"`\n\tWorkspaceName      string `json:\"workspace_name,omitempty\"`\n\tTemplateName       string `json:\"template_name,omitempty\"`\n\tDirectory          string `json:\"directory,omitempty\"`\n\tVsCodePortProxyUri string `json:\"vs_code_port_proxy_uri,omitempty\"`\n\tMotdPath           string `json:\"motd_path,omitempty\"`\n}\n\ntype Manifest struct {\n\tAgentName          string `json:\"agent_name\"`\n\tOwnerName          string `json:\"owner_name\"`\n\tWorkspaceName      string `json:\"workspace_name\"`\n\tTemplateName       string `json:\"template_name\"`\n\tDirectory          string `json:\"directory\"`\n\tVSCodePortProxyURI string `json:\"vscode_port_proxy_uri\"`\n\tMOTDFile           string `json:\"motd_file\"`\n}\n\nfunc ManifestFromProto(m ProtoManifest) Manifest {\n\treturn decide.From[Manifest](m)\n}",
			wantSubs: []string{"AgentName: m.AgentName", "OwnerName: m.OwnerUsername", "WorkspaceName: m.WorkspaceName", "TemplateName: m.TemplateName", "Directory: m.Directory", "VSCodePortProxyURI: m.VsCodePortProxyUri", "MOTDFile: m.MotdPath"},
		},
		// 112. coder/coder — codersdk/agentsdk/convert.go:97 (ProtoFromManifest (OwnerUsername<-OwnerName, MotdPath<-MOTDFile))
		{
			id: 112, repo: "coder/coder", source: "codersdk/agentsdk/convert.go:97",
			url:      "https://github.com/coder/coder/blob/main/codersdk/agentsdk/convert.go#L97",
			name:     "ProtoFromManifest (OwnerUsername<-OwnerName, MotdPath<-MOTDFile)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Manifest struct {\n\tAgentName          string `json:\"agent_name\"`\n\tOwnerName          string `json:\"owner_name\"`\n\tWorkspaceName      string `json:\"workspace_name\"`\n\tTemplateName       string `json:\"template_name\"`\n\tDirectory          string `json:\"directory\"`\n\tVSCodePortProxyURI string `json:\"vscode_port_proxy_uri\"`\n\tMOTDFile           string `json:\"motd_file\"`\n}\n\ntype ProtoManifest struct {\n\tAgentName          string `json:\"agent_name,omitempty\"`\n\tOwnerUsername      string `json:\"owner_username,omitempty\"`\n\tWorkspaceName      string `json:\"workspace_name,omitempty\"`\n\tTemplateName       string `json:\"template_name,omitempty\"`\n\tDirectory          string `json:\"directory,omitempty\"`\n\tVsCodePortProxyUri string `json:\"vs_code_port_proxy_uri,omitempty\"`\n\tMotdPath           string `json:\"motd_path,omitempty\"`\n}\n\nfunc ProtoFromManifest(m Manifest) ProtoManifest {\n\treturn decide.From[ProtoManifest](m)\n}",
			wantSubs: []string{"AgentName: m.AgentName", "OwnerUsername: m.OwnerName", "WorkspaceName: m.WorkspaceName", "TemplateName: m.TemplateName", "Directory: m.Directory", "VsCodePortProxyUri: m.VSCodePortProxyURI", "MotdPath: m.MOTDFile"},
		},
		// 113. coder/coder — tailnet/convert.go:194 (DERPNodeToProto (StunOnly, CanPort_80, StunTestIp))
		{
			id: 113, repo: "coder/coder", source: "tailnet/convert.go:194",
			url:      "https://github.com/coder/coder/blob/main/tailnet/convert.go#L194",
			name:     "DERPNodeToProto (StunOnly, CanPort_80, StunTestIp)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype DERPNode struct {\n\t// Name is a unique node name (across all regions).\n\tName string\n\t// HostName is the DERP node's hostname.\n\tHostName string\n\t// CertName optionally specifies the expected TLS cert common name.\n\tCertName string `json:\",omitempty\"`\n\t// IPv4 optionally forces an IPv4 address to use, instead of using DNS.\n\tIPv4 string `json:\",omitempty\"`\n\t// IPv6 optionally forces an IPv6 address to use, instead of using DNS.\n\tIPv6 string `json:\",omitempty\"`\n\t// STUNOnly marks a node as only a STUN server and not a DERP server.\n\tSTUNOnly bool `json:\",omitempty\"`\n\t// InsecureForTests is used by unit tests to disable TLS verification.\n\tInsecureForTests bool `json:\",omitempty\"`\n\t// STUNTestIP is used in tests to override the STUN server's IP.\n\tSTUNTestIP string `json:\",omitempty\"`\n\t// CanPort80 specifies whether this DERP node is accessible over HTTP on port 80 specifically.\n\tCanPort80 bool `json:\",omitempty\"`\n}\n\ntype ProtoDERPNode struct {\n\tName             string `json:\"name,omitempty\"`\n\tHostName         string `json:\"host_name,omitempty\"`\n\tCertName         string `json:\"cert_name,omitempty\"`\n\tIpv4             string `json:\"ipv4,omitempty\"`\n\tIpv6             string `json:\"ipv6,omitempty\"`\n\tStunOnly         bool   `json:\"stun_only,omitempty\"`\n\tInsecureForTests bool   `json:\"insecure_for_tests,omitempty\"`\n\tStunTestIp       string `json:\"stun_test_ip,omitempty\"`\n\tCanPort_80       bool   `json:\"can_port_80,omitempty\"`\n}\n\nfunc DERPNodeToProto(n DERPNode) ProtoDERPNode {\n\treturn decide.From[ProtoDERPNode](n)\n}",
			wantSubs: []string{"Ipv4: n.IPv4", "Ipv6: n.IPv6", "StunOnly: n.STUNOnly", "StunTestIp: n.STUNTestIP", "CanPort_80: n.CanPort80"},
		},
		// 114. coder/coder — tailnet/convert.go:257 (DERPNodeFromProto (IPv4/6, STUNOnly, CanPort80))
		{
			id: 114, repo: "coder/coder", source: "tailnet/convert.go:257",
			url:      "https://github.com/coder/coder/blob/main/tailnet/convert.go#L257",
			name:     "DERPNodeFromProto (IPv4/6, STUNOnly, CanPort80)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ProtoDERPNode struct {\n\tName             string `json:\"name,omitempty\"`\n\tHostName         string `json:\"host_name,omitempty\"`\n\tCertName         string `json:\"cert_name,omitempty\"`\n\tIpv4             string `json:\"ipv4,omitempty\"`\n\tIpv6             string `json:\"ipv6,omitempty\"`\n\tStunOnly         bool   `json:\"stun_only,omitempty\"`\n\tInsecureForTests bool   `json:\"insecure_for_tests,omitempty\"`\n\tStunTestIp       string `json:\"stun_test_ip,omitempty\"`\n\tCanPort_80       bool   `json:\"can_port_80,omitempty\"`\n}\n\ntype DERPNode struct {\n\tName             string `json:\",omitempty\"`\n\tHostName         string `json:\",omitempty\"`\n\tCertName         string `json:\",omitempty\"`\n\tIPv4             string `json:\",omitempty\"`\n\tIPv6             string `json:\",omitempty\"`\n\tSTUNOnly         bool   `json:\",omitempty\"`\n\tInsecureForTests bool   `json:\",omitempty\"`\n\tSTUNTestIP       string `json:\",omitempty\"`\n\tCanPort80        bool   `json:\",omitempty\"`\n}\n\nfunc DERPNodeFromProto(n ProtoDERPNode) DERPNode {\n\treturn decide.From[DERPNode](n)\n}",
			wantSubs: []string{"IPv4: n.Ipv4", "IPv6: n.Ipv6", "STUNOnly: n.StunOnly", "STUNTestIP: n.StunTestIp", "CanPort80: n.CanPort_80"},
		},
		// 115. mattermost/mattermost — server/channels/app/export_converters.go:13 (importLineFromTeam (Scheme<-SchemeName))
		{
			id: 115, repo: "mattermost/mattermost", source: "server/channels/app/export_converters.go:13",
			url:      "https://github.com/mattermost/mattermost/blob/master/server/channels/app/export_converters.go#L13",
			name:     "importLineFromTeam (Scheme<-SchemeName)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype TeamForExport struct {\n\tName            string `json:\"name\"`\n\tDisplayName     string `json:\"display_name\"`\n\tType            string `json:\"type\"`\n\tDescription     string `json:\"description\"`\n\tAllowOpenInvite bool   `json:\"allow_open_invite\"`\n\tSchemeName      string `json:\"scheme_name\"`\n\tCompanyName     string `json:\"company_name\"`\n}\n\ntype TeamImportData struct {\n\tName            *string `json:\"name\"`\n\tDisplayName     *string `json:\"display_name\"`\n\tType            *string `json:\"type\"`\n\tDescription     *string `json:\"description,omitempty\"`\n\tAllowOpenInvite *bool   `json:\"allow_open_invite,omitempty\"`\n\tScheme          *string `json:\"scheme,omitempty\"`\n}\n\nfunc teamImportFromExport(team TeamForExport) TeamImportData {\n\treturn decide.From[TeamImportData](team)\n}",
			wantSubs: []string{"team.Name", "team.DisplayName", "team.SchemeName", "Scheme: &_ptr"},
		},
		// 116. mattermost/mattermost — server/channels/app/export_converters.go:27 (importLineFromChannel (Team<-TeamName, Scheme<-SchemeName, DeletedAt<-DeleteAt))
		{
			id: 116, repo: "mattermost/mattermost", source: "server/channels/app/export_converters.go:27",
			url:      "https://github.com/mattermost/mattermost/blob/master/server/channels/app/export_converters.go#L27",
			name:     "importLineFromChannel (Team<-TeamName, Scheme<-SchemeName, DeletedAt<-DeleteAt)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ChannelForExport struct {\n\tName        string `json:\"name\"`\n\tDisplayName string `json:\"display_name\"`\n\tType        string `json:\"type\"`\n\tHeader      string `json:\"header\"`\n\tPurpose     string `json:\"purpose\"`\n\tTeamName    string `json:\"team_name\"`\n\tSchemeName  string `json:\"scheme_name\"`\n\tCreateAt    int64  `json:\"create_at\"`\n\tDeleteAt    int64  `json:\"delete_at\"`\n}\n\ntype ChannelImportData struct {\n\tTeam        *string `json:\"team\"`\n\tName        *string `json:\"name\"`\n\tDisplayName *string `json:\"display_name\"`\n\tType        *string `json:\"type\"`\n\tHeader      *string `json:\"header,omitempty\"`\n\tPurpose     *string `json:\"purpose,omitempty\"`\n\tScheme      *string `json:\"scheme,omitempty\"`\n\tDeletedAt   *int64  `json:\"deleted_at,omitempty\"`\n}\n\nfunc channelImportFromExport(channel ChannelForExport) ChannelImportData {\n\treturn decide.From[ChannelImportData](channel)\n}",
			wantSubs: []string{":= channel.TeamName", ":= channel.SchemeName", ":= channel.DeleteAt", "DeletedAt: &_ptr"},
		},
		// 117. mattermost/mattermost — server/channels/app/export_converters.go:271 (importLineForPost (Team, Channel, User from *Name/Username))
		{
			id: 117, repo: "mattermost/mattermost", source: "server/channels/app/export_converters.go:271",
			url:      "https://github.com/mattermost/mattermost/blob/master/server/channels/app/export_converters.go#L271",
			name:     "importLineForPost (Team, Channel, User from *Name/Username)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype PostForExport struct {\n\tTeamName    string `json:\"team_name\"`\n\tChannelName string `json:\"channel_name\"`\n\tUsername    string `json:\"username\"`\n\tType        string `json:\"type\"`\n\tMessage     string `json:\"message\"`\n\tCreateAt    int64  `json:\"create_at\"`\n\tEditAt      int64  `json:\"edit_at\"`\n\tIsPinned    bool   `json:\"is_pinned\"`\n\tHashtags    string `json:\"hashtags\"`\n}\n\ntype PostImportData struct {\n\tTeam     *string `json:\"team\"`\n\tChannel  *string `json:\"channel\"`\n\tUser     *string `json:\"user\"`\n\tType     *string `json:\"type\"`\n\tMessage  *string `json:\"message\"`\n\tCreateAt *int64  `json:\"create_at\"`\n\tEditAt   *int64  `json:\"edit_at\"`\n\tIsPinned *bool   `json:\"is_pinned,omitempty\"`\n}\n\nfunc postImportFromExport(post PostForExport) PostImportData {\n\treturn decide.From[PostImportData](post)\n}",
			wantSubs: []string{":= post.TeamName", ":= post.ChannelName", ":= post.Username", ":= post.Message"},
		},
		// 118. mattermost/mattermost — server/channels/app/export_converters.go:204 (importUserTeamDataFromTeamMember (Name<-TeamName))
		{
			id: 118, repo: "mattermost/mattermost", source: "server/channels/app/export_converters.go:204",
			url:      "https://github.com/mattermost/mattermost/blob/master/server/channels/app/export_converters.go#L204",
			name:     "importUserTeamDataFromTeamMember (Name<-TeamName)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype TeamMemberForExport struct {\n\tTeamId        string `json:\"team_id\"`\n\tTeamName      string `json:\"team_name\"`\n\tRoles         string `json:\"roles\"`\n\tExplicitRoles string `json:\"explicit_roles\"`\n}\n\ntype UserTeamImportData struct {\n\tName  *string `json:\"name\"`\n\tRoles *string `json:\"roles\"`\n}\n\nfunc userTeamImport(member TeamMemberForExport) UserTeamImportData {\n\treturn decide.From[UserTeamImportData](member)\n}",
			wantSubs: []string{":= member.TeamName", ":= member.Roles", "Name: &_ptr1"},
		},
		// 119. mattermost/mattermost — server/channels/app/export_converters.go:222 (importUserChannelDataFromChannelMember (Name<-ChannelName))
		{
			id: 119, repo: "mattermost/mattermost", source: "server/channels/app/export_converters.go:222",
			url:      "https://github.com/mattermost/mattermost/blob/master/server/channels/app/export_converters.go#L222",
			name:     "importUserChannelDataFromChannelMember (Name<-ChannelName)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype ChannelMemberForExport struct {\n\tChannelId    string `json:\"channel_id\"`\n\tChannelName  string `json:\"channel_name\"`\n\tRoles        string `json:\"roles\"`\n\tMentionCount int64  `json:\"mention_count\"`\n\tMsgCount     int64  `json:\"msg_count\"`\n\tLastViewedAt int64  `json:\"last_viewed_at\"`\n}\n\ntype UserChannelImportData struct {\n\tName         *string `json:\"name\"`\n\tRoles        *string `json:\"roles\"`\n\tMentionCount *int64  `json:\"mention_count,omitempty\"`\n\tMsgCount     *int64  `json:\"msg_count,omitempty\"`\n\tLastViewedAt *int64  `json:\"last_viewed_at,omitempty\"`\n}\n\nfunc userChannelImport(member ChannelMemberForExport) UserChannelImportData {\n\treturn decide.From[UserChannelImportData](member)\n}",
			wantSubs: []string{":= member.ChannelName", ":= member.Roles", ":= member.MentionCount", ":= member.MsgCount", ":= member.LastViewedAt"},
		},
		// 120. usememos/memos — server/api/user_service_converters.go:18 (convertUserFromStore (DisplayName<-Nickname, AvatarUrl<-AvatarURL))
		{
			id: 120, repo: "usememos/memos", source: "server/api/user_service_converters.go:18",
			url:      "https://github.com/usememos/memos/blob/main/server/api/user_service_converters.go#L18",
			name:     "convertUserFromStore (DisplayName<-Nickname, AvatarUrl<-AvatarURL)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype StoreUser struct {\n\t// Unique username used to sign in.\n\tUsername string\n\t// Email address of the user.\n\tEmail string\n\t// Human-readable display nickname.\n\tNickname string\n\t// Avatar image URL of the user.\n\tAvatarURL string\n\t// Optional profile description.\n\tDescription string\n\t// Bcrypt password hash (never returned).\n\tPasswordHash string\n}\n\ntype APIUser struct {\n\tUsername    string `json:\"username,omitempty\"`\n\tDisplayName string `json:\"display_name,omitempty\"`\n\tEmail       string `json:\"email,omitempty\"`\n\tAvatarUrl   string `json:\"avatar_url,omitempty\"`\n\tDescription string `json:\"description,omitempty\"`\n}\n\nfunc convertUserFromStore(u StoreUser) APIUser {\n\treturn decide.From[APIUser](u)\n}",
			wantSubs: []string{"Username: u.Username", "DisplayName: u.Nickname", "Email: u.Email", "AvatarUrl: u.AvatarURL", "Description: u.Description"},
		},
		// 121. usememos/memos — server/api/user_service_converters.go:205 (convertUserWebhookFromStore (DisplayName<-Title))
		{
			id: 121, repo: "usememos/memos", source: "server/api/user_service_converters.go:205",
			url:      "https://github.com/usememos/memos/blob/main/server/api/user_service_converters.go#L205",
			name:     "convertUserWebhookFromStore (DisplayName<-Title)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype StoreWebhook struct {\n\t// Unique identifier for the webhook\n\tId string `json:\"id,omitempty\"`\n\t// Descriptive title for the webhook\n\tTitle string `json:\"title,omitempty\"`\n\t// The webhook URL endpoint\n\tUrl string `json:\"url,omitempty\"`\n\t// Optional signing secret for webhook authentication.\n\tSigningSecret string `json:\"signing_secret,omitempty\"`\n}\n\ntype UserWebhook struct {\n\t// A human-readable name for the webhook.\n\tDisplayName string `json:\"display_name,omitempty\"`\n\t// The URL the webhook request is sent to. Required on create.\n\tUrl string `json:\"url,omitempty\"`\n}\n\nfunc convertUserWebhookFromStore(w StoreWebhook) UserWebhook {\n\treturn decide.From[UserWebhook](w)\n}",
			wantSubs: []string{"DisplayName: w.Title", "Url: w.Url"},
		},
		// 122. usememos/memos — server/api/user_service_converters.go:263 (convertUserWebhookToStore (Title<-DisplayName))
		{
			id: 122, repo: "usememos/memos", source: "server/api/user_service_converters.go:263",
			url:      "https://github.com/usememos/memos/blob/main/server/api/user_service_converters.go#L263",
			name:     "convertUserWebhookToStore (Title<-DisplayName)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype UserWebhook struct {\n\t// Identifier. The resource name of the webhook.\n\tName string `json:\"name,omitempty\"`\n\t// A human-readable name for the webhook.\n\tDisplayName string `json:\"display_name,omitempty\"`\n\t// The URL the webhook request is sent to.\n\tUrl string `json:\"url,omitempty\"`\n\t// Secret used to HMAC-SHA256 sign the webhook request body.\n\tSigningSecret string `json:\"signing_secret,omitempty\"`\n}\n\ntype StoreWebhook struct {\n\t// Descriptive title for the webhook\n\tTitle string `json:\"title,omitempty\"`\n\t// The webhook URL endpoint\n\tUrl string `json:\"url,omitempty\"`\n\t// Optional signing secret for webhook authentication.\n\tSigningSecret string `json:\"signing_secret,omitempty\"`\n}\n\nfunc convertUserWebhookToStore(w UserWebhook) StoreWebhook {\n\treturn decide.From[StoreWebhook](w)\n}",
			wantSubs: []string{"Title: w.DisplayName", "Url: w.Url", "SigningSecret: w.SigningSecret"},
		},
		// 123. tailscale/tailscale — ipn/auditlog/auditlog.go:285 (sendToTransport (transaction -> AuditLogRequest, Timestamp<-TimeStamp))
		{
			id: 123, repo: "tailscale/tailscale", source: "ipn/auditlog/auditlog.go:285",
			url:      "https://github.com/tailscale/tailscale/blob/main/ipn/auditlog/auditlog.go#L285",
			name:     "sendToTransport (transaction -> AuditLogRequest, Timestamp<-TimeStamp)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\ntype Transaction struct {\n\t// EventID is the unique identifier for the event being logged.\n\tEventID string `json:\",omitempty\"`\n\t// Details is an opaque string specific to the action being logged.\n\tDetails string `json:\",omitempty\"`\n\t// TimeStamp is the time at which the audit log was generated on the node.\n\tTimeStamp time.Time `json:\",omitzero\"`\n\t// ReceivedAt is when the local buffer recorded the event.\n\tReceivedAt time.Time `json:\",omitzero\"`\n}\n\ntype AuditLogRequest struct {\n\tDetails   string    `json:\",omitempty\"`\n\tTimestamp time.Time `json:\",omitzero\"`\n}\n\nfunc toAuditLogRequest(txn Transaction) AuditLogRequest {\n\treturn decide.From[AuditLogRequest](txn)\n}",
			wantSubs: []string{"Details: txn.Details", "Timestamp: txn.TimeStamp"},
		},
		// 124. restic/restic — cmd/restic/cmd_snapshots.go:277 (printSnapshots (Snapshot -> SnapshotRow, Timestamp<-Time))
		{
			id: 124, repo: "restic/restic", source: "cmd/restic/cmd_snapshots.go:277",
			url:      "https://github.com/restic/restic/blob/master/cmd/restic/cmd_snapshots.go#L277",
			name:     "printSnapshots (Snapshot -> SnapshotRow, Timestamp<-Time)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\ntype Snapshot struct {\n\tTime           time.Time `json:\"time\"`\n\tExpireAt       time.Time `json:\"expire_at,omitempty\"`\n\tPaths          []string  `json:\"paths\"`\n\tHostname       string    `json:\"hostname,omitempty\"`\n\tUsername       string    `json:\"username,omitempty\"`\n\tTags           []string  `json:\"tags,omitempty\"`\n\tProgramVersion string    `json:\"program_version,omitempty\"`\n}\n\ntype SnapshotRow struct {\n\tTimestamp time.Time `json:\"timestamp\"`\n\tPaths     []string  `json:\"paths\"`\n\tHostname  string    `json:\"hostname,omitempty\"`\n\tUsername  string    `json:\"username,omitempty\"`\n\tTags      []string  `json:\"tags,omitempty\"`\n}\n\nfunc toSnapshotRow(sn Snapshot) SnapshotRow {\n\treturn decide.From[SnapshotRow](sn)\n}",
			wantSubs: []string{"Timestamp: sn.Time", "Paths: sn.Paths", "Hostname: sn.Hostname", "Username: sn.Username", "Tags: sn.Tags"},
		},
		// 125. docker/cli — cli/command/container/stats_helpers.go:118 (calculateContainerStats (nested PidsStats.Current -> PidsCurrent))
		{
			id: 125, repo: "docker/cli", source: "cli/command/container/stats_helpers.go:118",
			url:      "https://github.com/docker/cli/blob/master/cli/command/container/stats_helpers.go#L118",
			name:     "calculateContainerStats (nested PidsStats.Current -> PidsCurrent)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype PidsStats struct {\n\t// Current is the number of PIDs in the cgroup.\n\tCurrent uint64 `json:\"current,omitempty\"`\n\t// Limit is the hard limit on the number of PIDs in the cgroup.\n\tLimit uint64 `json:\"limit,omitempty\"`\n}\n\ntype StatsResponse struct {\n\t// ID is the container ID.\n\tID string `json:\"id,omitempty\"`\n\t// Name is the container name.\n\tName string `json:\"name,omitempty\"`\n\t// PidsStats contains the current and maximum PID counts.\n\tPidsStats PidsStats `json:\"pids_stats,omitempty\"`\n}\n\ntype StatsEntry struct {\n\tContainer   string `json:\"container\"`\n\tName        string `json:\"name\"`\n\tPidsCurrent uint64 `json:\"pids_current\"`\n}\n\nfunc toStatsEntry(v StatsResponse) StatsEntry {\n\treturn decide.From[StatsEntry](v)\n}",
			wantSubs: []string{"Container: v.ID", "Name: v.Name", "PidsCurrent: v.PidsStats.Current"},
		},
		// 126. pocket-id/pocket-id — backend/internal/dto/user_dto.go:1 (UserToDto (pointer-to-value & value-to-pointer tags, LdapID->LdapId))
		{
			id: 126, repo: "pocket-id/pocket-id", source: "backend/internal/dto/user_dto.go:1",
			url:      "https://github.com/pocket-id/pocket-id/blob/main/backend/internal/dto/user_dto.go#L1",
			name:     "UserToDto (pointer-to-value & value-to-pointer tags, LdapID->LdapId)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype UserModel struct {\n\tID            string  `json:\"id\"`\n\tUsername      string  `json:\"username\"`\n\tEmail         *string `json:\"email\"`\n\tEmailVerified bool    `json:\"email_verified\"`\n\tFirstName     string  `json:\"first_name\"`\n\tLastName      string  `json:\"last_name\"`\n\tDisplayName   string  `json:\"display_name\"`\n\tLocale        *string `json:\"locale\"`\n\tLdapID        *string `json:\"ldap_id\"`\n\tDisabled      bool    `json:\"disabled\"`\n}\n\ntype UserDto struct {\n\tID            string  `json:\"id\"`\n\tUsername      string  `json:\"username\"`\n\tEmail         *string `json:\"email\"`\n\tEmailVerified bool    `json:\"emailVerified\"`\n\tFirstName     string  `json:\"firstName\"`\n\tLastName      *string `json:\"lastName\"`\n\tDisplayName   string  `json:\"displayName\"`\n\tLdapId        *string `json:\"ldapId\"`\n\tDisabled      bool    `json:\"disabled\"`\n}\n\nfunc userToDto(u UserModel) UserDto {\n\treturn decide.From[UserDto](u)\n}",
			wantSubs: []string{"ID: u.ID", "Username: u.Username", ":= u.LastName", "LdapId: u.LdapID"},
		},
		// 127. goharbor/harbor — src/pkg/artifact/model.go:35 (ArtifactSummary (RepoName<-RepositoryName))
		{
			id: 127, repo: "goharbor/harbor", source: "src/pkg/artifact/model.go:35",
			url:      "https://github.com/goharbor/harbor/blob/main/src/pkg/artifact/model.go#L35",
			name:     "ArtifactSummary (RepoName<-RepositoryName)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Artifact struct {\n\tID                int64  `json:\"id\"`\n\tType              string `json:\"type\"`                // image, chart or other OCI compatible\n\tMediaType         string `json:\"media_type\"`          // the media type of artifact\n\tManifestMediaType string `json:\"manifest_media_type\"` // the media type of manifest/index\n\tProjectID         int64  `json:\"project_id\"`\n\tRepositoryID      int64  `json:\"repository_id\"`\n\tRepositoryName    string `json:\"repository_name\"`\n\tDigest            string `json:\"digest\"`\n}\n\ntype ArtifactSummary struct {\n\tID       int64  `json:\"id\"`\n\tRepoName string `json:\"repo_name\"`\n\tDigest   string `json:\"digest\"`\n}\n\nfunc toArtifactSummary(a Artifact) ArtifactSummary {\n\treturn decide.From[ArtifactSummary](a)\n}",
			wantSubs: []string{"ID: a.ID", "RepoName: a.RepositoryName", "Digest: a.Digest"},
		},
		// 128. rclone/rclone — fs/operations/lsjson.go:20 (ListJSONItem (Path<-Remote, Tier<-StorageTier))
		{
			id: 128, repo: "rclone/rclone", source: "fs/operations/lsjson.go:20",
			url:      "https://github.com/rclone/rclone/blob/master/fs/operations/lsjson.go#L20",
			name:     "ListJSONItem (Path<-Remote, Tier<-StorageTier)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype DirEntry struct {\n\t// Remote is the full path to the object relative to the root.\n\tRemote string `json:\"remote\"`\n\t// MimeType is the MIME type of the object if known.\n\tMimeType string `json:\"mime_type\"`\n\t// StorageTier is the storage class of the object.\n\tStorageTier string `json:\"storage_tier\"`\n\t// Size is the size of the object in bytes.\n\tSize int64 `json:\"size\"`\n}\n\ntype ListJSONItem struct {\n\tPath     string `json:\"Path\"`\n\tSize     int64  `json:\"Size\"`\n\tMimeType string `json:\"MimeType,omitempty\"`\n\tTier     string `json:\"Tier,omitempty\"`\n}\n\nfunc toListJSONItem(entry DirEntry) ListJSONItem {\n\treturn decide.From[ListJSONItem](entry)\n}",
			wantSubs: []string{"Path: entry.Remote", "Size: entry.Size", "MimeType: entry.MimeType", "Tier: entry.StorageTier"},
		},
	}
}

func TestGitHubRealWorldV2Offline(t *testing.T) {
	cases := buildGitHubRealWorldV2()
	if len(cases) < 25 {
		t.Fatalf("expected >= 25 new cases, got %d", len(cases))
	}
	for _, tc := range cases {
		dec := &mockDecider{
			fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
				sel := pickOptionFromWantSubs(state, options, tc.wantSubs)
				return decision.ChoiceResult{Selected: sel, Confidence: 0.95}, nil
			},
		}
		res, err := transpile.File(context.Background(), fmt.Sprintf("gh%d.go", tc.id), []byte(tc.src), transpile.Options{Decider: dec})
		if err != nil {
			t.Fatalf("v2 #%d (%s) failed offline transpile: %v", tc.id, tc.name, err)
		}
		if dec.calls.Load() == 0 {
			t.Fatalf("v2 #%d (%s) resolved deterministically (0 model calls)", tc.id, tc.name)
		}
		got := collapseTestWS(string(res.GoSource))
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, collapseTestWS(sub)) {
				t.Fatalf("v2 #%d (%s) missing %q\n--- got ---\n%s", tc.id, tc.name, sub, string(res.GoSource))
			}
		}
	}
}

func TestLiveGitHubRealWorldV2(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live v2 real-world decide.From suite")
	}
	ctx := context.Background()
	t.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	pass, fc, wrong := 0, 0, 0
	for _, tc := range buildGitHubRealWorldV2() {
		res, err := transpile.File(ctx, fmt.Sprintf("gh%d.go", tc.id), []byte(tc.src), transpile.Options{
			Model:         "coba:1b",
			MinConfidence: 0.70,
			MinMargin:     0.40,
		})
		if err != nil {
			fc++
			t.Logf("[FAIL_CLOSED] #%d %s (%s)", tc.id, tc.name, tc.repo)
			continue
		}
		if matchesAll(string(res.GoSource), tc.wantSubs) {
			pass++
			t.Logf("[PASS       ] #%d %s (%s)", tc.id, tc.name, tc.repo)
		} else {
			wrong++
			t.Logf("[WRONG      ] #%d %s (%s)\n%s", tc.id, tc.name, tc.repo, string(res.GoSource))
		}
	}
	t.Logf("LIVE DECIDE.FROM V2 (%d) SUMMARY: pass=%d fail_closed=%d wrong=%d", pass+fc+wrong, pass, fc, wrong)
	if wrong > 0 {
		t.Fatalf("expected 0 wrong emissions in v2 suite, got %d", wrong)
	}
}
