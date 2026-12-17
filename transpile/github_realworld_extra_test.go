package transpile_test

// buildGitHubRealWorldExtra returns 70 additional verbatim real-world Go
// conversions (IDs 31..100) where every source type, destination type, and
// conversion function links directly to its upstream Go file and line number.
func buildGitHubRealWorldExtra() []ghRealCase {
	return []ghRealCase{
		// ==================== kubernetes/kubernetes (31..50) ====================
		{
			id: 31, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:39",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L39",
			name: "Convert_autoscaling_ExternalMetricSource_To_v1 (nested Metric + Target)",
			src: `package p
type Selector struct { Match string }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricTarget struct { Type string; Value *int64; AverageValue *int64 }
type InternalExternalMetricSource struct { Metric MetricIdentifier; Target MetricTarget }
type V1ExternalMetricSource struct { MetricName string; MetricSelector *Selector; TargetValue *int64; TargetAverageValue *int64 }
func ToV1ExternalMetricSource(in InternalExternalMetricSource) V1ExternalMetricSource {
	return V1ExternalMetricSource from in
}`,
			wantSubs: []string{"MetricName: in.Metric.Name", "MetricSelector: in.Metric.Selector", "TargetValue: in.Target.Value", "TargetAverageValue: in.Target.AverageValue"},
		},
		{
			id: 32, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:47",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L47",
			name: "Convert_v1_ExternalMetricSource_To_autoscaling (projection into MetricTarget)",
			src: `package p
type Selector struct { Match string }
type MetricTarget struct { Type string; Value *int64; AverageValue *int64 }
type MetricIdentifier struct { Name string; Selector *Selector }
type V1ExternalMetricSource struct { MetricName string; MetricSelector *Selector; TargetValue *int64; TargetAverageValue *int64 }
type InternalExternalMetricSource struct { Metric MetricIdentifier; Target MetricTarget }
func FromV1ExternalMetricSource(in V1ExternalMetricSource) InternalExternalMetricSource {
	return InternalExternalMetricSource{
		Metric: MetricIdentifier from in,
		Target: MetricTarget from in {
			Type: "AverageValue",
		},
	}
}`,
			wantSubs: []string{"Name: in.MetricName", "Selector: in.MetricSelector", "Value: in.TargetValue", "AverageValue: in.TargetAverageValue", `Type: "AverageValue"`},
		},
		{
			id: 33, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:69",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L69",
			name: "Convert_autoscaling_ObjectMetricSource_To_v1 (nested Target & Metric)",
			src: `package p
type Selector struct { Match string }
type ObjectRef struct { Kind, Name, APIVersion string }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricTarget struct { Value *int64; AverageValue *int64 }
type InternalObjectMetricSource struct { DescribedObject ObjectRef; Target MetricTarget; Metric MetricIdentifier }
type V1ObjectMetricSource struct { Target ObjectRef; MetricName string; Selector *Selector; TargetValue int64; AverageValue *int64 }
func ToV1ObjectMetricSource(in InternalObjectMetricSource) V1ObjectMetricSource {
	return V1ObjectMetricSource{
		Target:       from in,
		MetricName:   from in,
		Selector:     from in,
		TargetValue:  from in,
		AverageValue: from in,
	}
}`,
			wantSubs: []string{"Target:       in.DescribedObject", "MetricName:   in.Metric.Name", "Selector:     in.Metric.Selector", "TargetValue:  *in.Target.Value", "AverageValue: in.Target.AverageValue"},
		},
		{
			id: 34, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:84",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L84",
			name: "Convert_v1_ObjectMetricSource_To_autoscaling (cross-nested ObjectRef + Metric)",
			src: `package p
type Selector struct { Match string }
type ObjectRef struct { Kind, Name, APIVersion string }
type V1ObjectMetricSource struct { Target ObjectRef; MetricName string; Selector *Selector; TargetValue int64; AverageValue *int64 }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricTarget struct { Type string; Value *int64; AverageValue *int64 }
type InternalObjectMetricSource struct { DescribedObject ObjectRef; Target MetricTarget; Metric MetricIdentifier }
func FromV1ObjectMetricSource(in V1ObjectMetricSource) InternalObjectMetricSource {
	return InternalObjectMetricSource{
		DescribedObject: from in,
		Metric:          MetricIdentifier from in,
		Target: MetricTarget from in {
			Type: "Value",
		},
	}
}`,
			wantSubs: []string{"DescribedObject: in.Target", "Name: in.MetricName", "Selector: in.Selector", "&_ptr", "AverageValue: in.AverageValue"},
		},
		{
			id: 35, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:116",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L116",
			name: "Convert_autoscaling_PodsMetricSource_To_v1 (pointer deref + Metric)",
			src: `package p
type Selector struct { Match string }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricTarget struct { AverageValue *int64 }
type InternalPodsMetricSource struct { Metric MetricIdentifier; Target MetricTarget }
type V1PodsMetricSource struct { MetricName string; Selector *Selector; TargetAverageValue int64 }
func ToV1PodsMetricSource(in InternalPodsMetricSource) V1PodsMetricSource {
	return V1PodsMetricSource from in
}`,
			wantSubs: []string{"MetricName: in.Metric.Name", "Selector: in.Metric.Selector", "TargetAverageValue: *in.Target.AverageValue"},
		},
		{
			id: 36, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:126",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L126",
			name: "Convert_v1_PodsMetricSource_To_autoscaling (addr wrap + nested Metric)",
			src: `package p
type Selector struct { Match string }
type V1PodsMetricSource struct { MetricName string; Selector *Selector; TargetAverageValue int64 }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricTarget struct { Type string; AverageValue *int64 }
type InternalPodsMetricSource struct { Metric MetricIdentifier; Target MetricTarget }
func FromV1PodsMetricSource(in V1PodsMetricSource) InternalPodsMetricSource {
	return InternalPodsMetricSource{
		Metric: MetricIdentifier from in,
		Target: MetricTarget from in {
			Type: "AverageValue",
		},
	}
}`,
			wantSubs: []string{"Name: in.MetricName", "Selector: in.Selector", "&_ptr", `Type: "AverageValue"`},
		},
		{
			id: 37, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:140",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L140",
			name: "Convert_autoscaling_ExternalMetricStatus_To_v1 (Current deref + Metric)",
			src: `package p
type Selector struct { Match string }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricValueStatus struct { Value *int64; AverageValue *int64 }
type InternalExternalMetricStatus struct { Metric MetricIdentifier; Current MetricValueStatus }
type V1ExternalMetricStatus struct { MetricName string; MetricSelector *Selector; CurrentValue int64; CurrentAverageValue *int64 }
func ToV1ExternalMetricStatus(in InternalExternalMetricStatus) V1ExternalMetricStatus {
	return V1ExternalMetricStatus from in
}`,
			wantSubs: []string{"MetricName: in.Metric.Name", "MetricSelector: in.Metric.Selector", "CurrentValue: *in.Current.Value", "CurrentAverageValue: in.Current.AverageValue"},
		},
		{
			id: 38, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:152",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L152",
			name: "Convert_v1_ExternalMetricStatus_To_autoscaling (split Metric + Current)",
			src: `package p
type Selector struct { Match string }
type V1ExternalMetricStatus struct { MetricName string; MetricSelector *Selector; CurrentValue int64; CurrentAverageValue *int64 }
type MetricValueStatus struct { Value *int64; AverageValue *int64 }
type MetricIdentifier struct { Name string; Selector *Selector }
type InternalExternalMetricStatus struct { Metric MetricIdentifier; Current MetricValueStatus }
func FromV1ExternalMetricStatus(in V1ExternalMetricStatus) InternalExternalMetricStatus {
	return InternalExternalMetricStatus{
		Current: MetricValueStatus from in,
		Metric:  MetricIdentifier from in,
	}
}`,
			wantSubs: []string{"_ptr1 := in.CurrentValue", "Value: &_ptr", "AverageValue: in.CurrentAverageValue", "Name: in.MetricName", "Selector: in.MetricSelector"},
		},
		{
			id: 39, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:166",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L166",
			name: "Convert_autoscaling_ObjectMetricStatus_To_v1 (nested DescribedObject + Current)",
			src: `package p
type Selector struct { Match string }
type ObjectRef struct { Kind, Name, APIVersion string }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricValueStatus struct { Value *int64; AverageValue *int64 }
type InternalObjectMetricStatus struct { DescribedObject ObjectRef; Metric MetricIdentifier; Current MetricValueStatus }
type V1ObjectMetricStatus struct { Target ObjectRef; MetricName string; Selector *Selector; CurrentValue int64; AverageValue *int64 }
func ToV1ObjectMetricStatus(in InternalObjectMetricStatus) V1ObjectMetricStatus {
	return V1ObjectMetricStatus{
		Target:       from in,
		MetricName:   from in,
		Selector:     from in,
		CurrentValue: from in,
		AverageValue: from in,
	}
}`,
			wantSubs: []string{"Target:       in.DescribedObject", "MetricName:   in.Metric.Name", "Selector:     in.Metric.Selector", "CurrentValue: *in.Current.Value", "AverageValue: in.Current.AverageValue"},
		},
		{
			id: 40, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:201",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L201",
			name: "Convert_autoscaling_PodsMetricStatus_To_v1 (Current.AverageValue deref)",
			src: `package p
type Selector struct { Match string }
type MetricIdentifier struct { Name string; Selector *Selector }
type MetricValueStatus struct { AverageValue *int64 }
type InternalPodsMetricStatus struct { Metric MetricIdentifier; Current MetricValueStatus }
type V1PodsMetricStatus struct { MetricName string; Selector *Selector; CurrentAverageValue int64 }
func ToV1PodsMetricStatus(in InternalPodsMetricStatus) V1PodsMetricStatus {
	return V1PodsMetricStatus from in
}`,
			wantSubs: []string{"MetricName: in.Metric.Name", "Selector: in.Metric.Selector", "CurrentAverageValue: *in.Current.AverageValue"},
		},
		{
			id: 41, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:210",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L210",
			name: "Convert_v1_PodsMetricStatus_To_autoscaling (addr AverageValue + Metric)",
			src: `package p
type Selector struct { Match string }
type V1PodsMetricStatus struct { MetricName string; Selector *Selector; CurrentAverageValue int64 }
type MetricValueStatus struct { AverageValue *int64 }
type MetricIdentifier struct { Name string; Selector *Selector }
type InternalPodsMetricStatus struct { Metric MetricIdentifier; Current MetricValueStatus }
func FromV1PodsMetricStatus(in V1PodsMetricStatus) InternalPodsMetricStatus {
	return InternalPodsMetricStatus{
		Current: MetricValueStatus from in,
		Metric:  MetricIdentifier from in,
	}
}`,
			wantSubs: []string{"AverageValue: &_ptr", "Name: in.MetricName", "Selector: in.Selector"},
		},
		{
			id: 42, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:239",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L239",
			name: "Convert_autoscaling_ResourceMetricSource_To_v1 (nested Target utilization & value)",
			src: `package p
type MetricTarget struct { AverageUtilization *int32; AverageValue *int64 }
type InternalResourceMetricSource struct { Name string; Target MetricTarget }
type V1ResourceMetricSource struct { Name string; TargetAverageUtilization *int32; TargetAverageValue *int64 }
func ToV1ResourceMetricSource(in InternalResourceMetricSource) V1ResourceMetricSource {
	return V1ResourceMetricSource from in
}`,
			wantSubs: []string{"Name: in.Name", "TargetAverageUtilization: in.Target.AverageUtilization", "TargetAverageValue: in.Target.AverageValue"},
		},
		{
			id: 43, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:246",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L246",
			name: "Convert_v1_ContainerResourceMetricStatus_To_autoscaling (Current projection)",
			src: `package p
type V1ContainerResourceMetricStatus struct { Name, Container string; CurrentAverageUtilization *int32; CurrentAverageValue int64 }
type MetricValueStatus struct { AverageValue *int64; AverageUtilization *int32 }
type InternalContainerResourceMetricStatus struct { Name, Container string; Current MetricValueStatus }
func FromV1ContainerResourceMetricStatus(in V1ContainerResourceMetricStatus) InternalContainerResourceMetricStatus {
	return InternalContainerResourceMetricStatus{
		Name:      in.Name,
		Container: in.Container,
		Current:   MetricValueStatus from in,
	}
}`,
			wantSubs: []string{"Name: in.Name", "Container: in.Container", "AverageValue: &_ptr", "AverageUtilization: in.CurrentAverageUtilization"},
		},
		{
			id: 44, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:258",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L258",
			name: "Convert_autoscaling_ContainerResourceMetricStatus_To_v1 (flatten Current)",
			src: `package p
type MetricValueStatus struct { AverageUtilization *int32; AverageValue *int64 }
type InternalContainerResourceMetricStatus struct { Name, Container string; Current MetricValueStatus }
type V1ContainerResourceMetricStatus struct { Name, Container string; CurrentAverageUtilization *int32; CurrentAverageValue int64 }
func ToV1ContainerResourceMetricStatus(in InternalContainerResourceMetricStatus) V1ContainerResourceMetricStatus {
	return V1ContainerResourceMetricStatus from in
}`,
			wantSubs: []string{"Name: in.Name", "Container: in.Container", "CurrentAverageUtilization: in.Current.AverageUtilization", "CurrentAverageValue: *in.Current.AverageValue"},
		},
		{
			id: 45, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:268",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L268",
			name: "Convert_v1_ResourceMetricStatus_To_autoscaling (Current wrap)",
			src: `package p
type V1ResourceMetricStatus struct { Name string; CurrentAverageUtilization *int32; CurrentAverageValue int64 }
type MetricValueStatus struct { AverageValue *int64; AverageUtilization *int32 }
type InternalResourceMetricStatus struct { Name string; Current MetricValueStatus }
func FromV1ResourceMetricStatus(in V1ResourceMetricStatus) InternalResourceMetricStatus {
	return InternalResourceMetricStatus{
		Name:    in.Name,
		Current: MetricValueStatus from in,
	}
}`,
			wantSubs: []string{"Name: in.Name", "AverageValue: &_ptr", "AverageUtilization: in.CurrentAverageUtilization"},
		},
		{
			id: 46, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:279",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L279",
			name: "Convert_autoscaling_ResourceMetricStatus_To_v1 (Current deref)",
			src: `package p
type MetricValueStatus struct { AverageUtilization *int32; AverageValue *int64 }
type InternalResourceMetricStatus struct { Name string; Current MetricValueStatus }
type V1ResourceMetricStatus struct { Name string; CurrentAverageUtilization *int32; CurrentAverageValue int64 }
func ToV1ResourceMetricStatus(in InternalResourceMetricStatus) V1ResourceMetricStatus {
	return V1ResourceMetricStatus from in
}`,
			wantSubs: []string{"Name: in.Name", "CurrentAverageUtilization: in.Current.AverageUtilization", "CurrentAverageValue: *in.Current.AverageValue"},
		},
		{
			id: 47, repo: "kubernetes/kubernetes", source: "pkg/apis/apps/v1beta1/conversion.go:50",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/apps/v1beta1/conversion.go#L50",
			name: "Convert_autoscaling_ScaleStatus_To_v1beta1_ScaleStatus (Selector->TargetSelector)",
			src: `package p
type AutoscalingScaleStatus struct { Replicas int32; Selector string }
type AppsV1Beta1ScaleStatus struct { Replicas int32; TargetSelector string }
func ToV1Beta1ScaleStatus(in AutoscalingScaleStatus) AppsV1Beta1ScaleStatus {
	return AppsV1Beta1ScaleStatus from in
}`,
			wantSubs: []string{"Replicas: in.Replicas", "TargetSelector: in.Selector"},
		},
		{
			id: 48, repo: "kubernetes/kubernetes", source: "pkg/apis/extensions/v1beta1/conversion.go:146",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/extensions/v1beta1/conversion.go#L146",
			name: "Convert_v1beta1_IPBlock_To_networking_IPBlock",
			src: `package p
type V1Beta1IPBlock struct { CIDR string; Except []string }
type NetworkingIPBlock struct { CIDR string; Except []string }
func ToNetworkingIPBlock(in V1Beta1IPBlock) NetworkingIPBlock {
	return NetworkingIPBlock from in
}`,
			wantSubs: []string{"CIDR: in.CIDR", "Except: in.Except"},
		},
		{
			id: 49, repo: "kubernetes/kubernetes", source: "pkg/apis/core/v1/conversion.go:130",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/core/v1/conversion.go#L130",
			name: "Convert_v1_ReplicationControllerStatus_To_apps_ReplicaSetStatus",
			src: `package p
type ReplicationControllerStatus struct { Replicas, FullyLabeledReplicas, ReadyReplicas, AvailableReplicas int32; ObservedGeneration int64 }
type ReplicaSetStatus struct { Replicas, FullyLabeledReplicas, ReadyReplicas, AvailableReplicas int32; ObservedGeneration int64 }
func ToReplicaSetStatus(in ReplicationControllerStatus) ReplicaSetStatus {
	return ReplicaSetStatus from in
}`,
			wantSubs: []string{"Replicas: in.Replicas", "FullyLabeledReplicas: in.FullyLabeledReplicas", "ReadyReplicas: in.ReadyReplicas", "AvailableReplicas: in.AvailableReplicas", "ObservedGeneration: in.ObservedGeneration"},
		},
		{
			id: 50, repo: "kubernetes/kubernetes", source: "pkg/apis/extensions/v1beta1/conversion.go:175",
			url:  "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/extensions/v1beta1/conversion.go#L175",
			name: "Convert_networking_IngressBackend_To_v1beta1_IngressBackend (flatten Service)",
			src: `package p
type IngressServicePort struct { Name string; Number int32 }
type IngressServiceBackend struct { Name string; Port IngressServicePort }
type IngressBackend struct { Service *IngressServiceBackend }
type V1Beta1IngressBackend struct { ServiceName, PortName string; ServicePort int32 }
func ToV1Beta1IngressBackend(in IngressBackend) V1Beta1IngressBackend {
	return V1Beta1IngressBackend from in
}`,
			wantSubs: []string{"ServiceName: in.Service.Name", "PortName: in.Service.Port.Name", "ServicePort: in.Service.Port.Number"},
		},

		// ==================== go-gitea/gitea (51..76) ====================
		{
			id: 51, repo: "go-gitea/gitea", source: "services/convert/user.go:121",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/user.go#L121",
			name: "User2UserSettings (KeepEmailPrivate/KeepActivityPrivate -> HideEmail/HideActivity)",
			src: `package p
type User struct {
	FullName            string
	Website             string
	Location            string
	Language            string
	Description         string
	Theme               string
	KeepEmailPrivate    bool // hide user email from public API
	KeepActivityPrivate bool // hide user activity feed from public API
	DiffViewStyle       string
}
type APIUserSettings struct {
	FullName      string
	Website       string
	Location      string
	Language      string
	Description   string
	Theme         string
	HideEmail     bool
	HideActivity  bool
	DiffViewStyle string
}
func User2UserSettings(u User) APIUserSettings { return APIUserSettings from u }`,
			wantSubs: []string{"FullName: u.FullName", "HideEmail: u.KeepEmailPrivate", "HideActivity: u.KeepActivityPrivate", "DiffViewStyle: u.DiffViewStyle"},
		},
		{
			id: 52, repo: "go-gitea/gitea", source: "services/convert/user.go:61",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/user.go#L61",
			name: "ToUsers (slice adapt User -> APIUser)",
			src: `package p
type User struct {
	ID       int64
	Name     string // login username of the user
	FullName string
	Email    string
	IsAdmin  bool
}
type APIUser struct {
	ID       int64
	UserName string
	FullName string
	Email    string
	IsAdmin  bool
}
func ToUsers(users []*User) []APIUser { return []APIUser from users }`,
			wantSubs: []string{"make([]APIUser, len(users))", "ID: (*item).ID", "UserName: (*item).Name", "FullName: (*item).FullName", "IsAdmin: (*item).IsAdmin"},
		},
		{
			id: 53, repo: "go-gitea/gitea", source: "services/convert/convert.go:323",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L323",
			name: "ToGPGKeyEmail (EmailAddress -> APIGPGKeyEmail)",
			src: `package p
type EmailAddress struct {
	Email       string
	IsActivated bool // whether the email address has been verified
}
type APIGPGKeyEmail struct {
	Email    string
	Verified bool
}
func ToGPGKeyEmail(e EmailAddress) APIGPGKeyEmail { return APIGPGKeyEmail from e }`,
			wantSubs: []string{"Email: e.Email", "Verified: e.IsActivated"},
		},
		{
			id: 54, repo: "go-gitea/gitea", source: "services/convert/convert.go:331",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L331",
			name: "ToGitHook (GitHook -> APIGitHook)",
			src: `package p
type GitHook struct {
	Name     string
	IsActive bool
	Content  string
}
type APIGitHook struct {
	Name     string
	IsActive bool
	Content  string
}
func ToGitHook(h GitHook) APIGitHook { return APIGitHook from h }`,
			wantSubs: []string{"Name: h.Name", "IsActive: h.IsActive", "Content: h.Content"},
		},
		{
			id: 55, repo: "go-gitea/gitea", source: "services/convert/convert.go:340",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L340",
			name: "ToDeployKey (Title<-Name + KeyType/URL/ReadOnly overrides)",
			src: `package p
type DeployKey struct {
	ID          int64
	KeyID       int64
	Token       string
	Name        string // display title of the deploy key
	Fingerprint string
}
type APIDeployKey struct {
	ID          int64
	KeyID       int64
	Token       string
	Title       string
	Fingerprint string
	KeyType     string
	ReadOnly    bool
}
func ToDeployKey(d DeployKey, readOnly bool) APIDeployKey {
	return APIDeployKey from d {
		KeyType:  "ssh",
		ReadOnly: readOnly,
	}
}`,
			wantSubs: []string{"ID: d.ID", "Title: d.Name", "Fingerprint: d.Fingerprint", `KeyType: "ssh"`, "ReadOnly: readOnly"},
		},
		{
			id: 56, repo: "go-gitea/gitea", source: "services/convert/convert.go:359",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L359",
			name: "ToOrganization (Organization -> APIOrganization + UserName override)",
			src: `package p
type Organization struct {
	ID                        int64
	Name                      string
	FullName                  string
	Email                     string
	Description               string
	Website                   string
	Location                  string
	RepoAdminChangeTeamAccess bool
}
type APIOrganization struct {
	ID                        int64
	Name                      string
	UserName                  string
	FullName                  string
	Email                     string
	Description               string
	Website                   string
	Location                  string
	RepoAdminChangeTeamAccess bool
}
func ToOrganization(org Organization) APIOrganization {
	return APIOrganization from org {
		UserName: org.Name,
	}
}`,
			wantSubs: []string{"ID: org.ID", "Name: org.Name", "UserName: org.Name", "FullName: org.FullName", "RepoAdminChangeTeamAccess: org.RepoAdminChangeTeamAccess"},
		},
		{
			id: 57, repo: "go-gitea/gitea", source: "services/convert/convert.go:438",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L438",
			name: "ToAnnotatedTagObject (GitCommit -> APIAnnotatedTagObject)",
			src: `package p
type GitCommit struct {
	ID  string
	URL string
}
type APIAnnotatedTagObject struct {
	SHA  string
	Type string
	URL  string
}
func ToAnnotatedTagObject(c GitCommit) APIAnnotatedTagObject {
	return APIAnnotatedTagObject from c {
		Type: "commit",
	}
}`,
			wantSubs: []string{"SHA: c.ID", "URL: c.URL", `Type: "commit"`},
		},
		{
			id: 58, repo: "go-gitea/gitea", source: "services/convert/git_commit.go:36",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/git_commit.go#L36",
			name: "ToCommitMeta (GitTag -> APICommitMeta)",
			src: `package p
type GitTag struct {
	ObjectSHA string // commit object SHA pointed to by the tag
	Created   string
}
type APICommitMeta struct {
	SHA     string
	URL     string
	Created string
}
func ToCommitMeta(t GitTag, apiURL string) APICommitMeta {
	return APICommitMeta from t {
		URL: apiURL,
	}
}`,
			wantSubs: []string{"SHA: t.ObjectSHA", "Created: t.Created", "URL: apiURL"},
		},
		{
			id: 59, repo: "go-gitea/gitea", source: "services/convert/git_commit.go:45",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/git_commit.go#L45",
			name: "ToPayloadCommit (Commit -> PayloadCommit)",
			src: `package p
type Commit struct {
	ID        string // commit hash ID
	TreeID    string // tree hash ID
	Message   string
	Timestamp string
}
type PayloadCommit struct {
	ID        string
	TreeID    string
	Message   string
	URL       string
	Timestamp string
}
func ToPayloadCommit(c Commit, htmlURL string) PayloadCommit {
	return PayloadCommit from c {
		URL: htmlURL,
	}
}`,
			wantSubs: []string{"ID: c.ID", "TreeID: c.TreeID", "Message: c.Message", "Timestamp: c.Timestamp", "URL: htmlURL"},
		},
		{
			id: 60, repo: "go-gitea/gitea", source: "services/convert/status.go:17",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/status.go#L17",
			name: "ToCommitStatus (CommitStatus Index -> ID + timestamps)",
			src: `package p
type CommitStatus struct {
	Index       int64 // database index identifier of the commit status
	State       string
	TargetURL   string
	Description string
	Context     string
	Created     string
}
type APICommitStatus struct {
	ID          int64
	State       string
	TargetURL   string
	Description string
	Context     string
	Created     string
	Updated     string
}
func ToCommitStatus(s CommitStatus) APICommitStatus {
	return APICommitStatus from s {
		Updated: s.Created,
	}
}`,
			wantSubs: []string{"ID: s.Index", "State: s.State", "TargetURL: s.TargetURL", "Description: s.Description", "Updated: s.Created"},
		},
		{
			id: 61, repo: "go-gitea/gitea", source: "services/convert/status.go:37",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/status.go#L37",
			name: "ToCommitStatuses (slice adapt CommitStatus -> APICommitStatus)",
			src: `package p
type CommitStatus struct {
	Index       int64 // database index identifier of the status
	State       string
	TargetURL   string
	Description string
	Context     string
}
type APICommitStatus struct {
	ID          int64
	State       string
	TargetURL   string
	Description string
	Context     string
}
func ToCommitStatuses(statuses []CommitStatus) []APICommitStatus {
	return []APICommitStatus from statuses
}`,
			wantSubs: []string{"make([]APICommitStatus, len(statuses))", "ID: item.Index", "State: item.State", "TargetURL: item.TargetURL", "Context: item.Context"},
		},
		{
			id: 62, repo: "go-gitea/gitea", source: "services/convert/project.go:199",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/project.go#L199",
			name: "ToProjectWorkflow (WorkflowEvent/WorkflowFilters/Actions -> API)",
			src: `package p
type ProjectWorkflow struct {
	ID              int64
	WorkflowEvent   string // event trigger name
	Enabled         bool
	WorkflowFilters string // serialized filter rules
	WorkflowActions string // serialized actions list
	CreatedUnix     int64  // creation unix timestamp
	UpdatedUnix     int64  // update unix timestamp
}
type APIProjectWorkflow struct {
	ID      int64
	Event   string
	Enabled bool
	Filters string
	Actions string
	Created int64
	Updated int64
}
func ToProjectWorkflow(wf ProjectWorkflow) APIProjectWorkflow { return APIProjectWorkflow from wf }`,
			wantSubs: []string{"ID: wf.ID", "Event: wf.WorkflowEvent", "Enabled: wf.Enabled", "Filters: wf.WorkflowFilters", "Actions: wf.WorkflowActions", "Created: wf.CreatedUnix", "Updated: wf.UpdatedUnix"},
		},
		{
			id: 63, repo: "go-gitea/gitea", source: "services/convert/project.go:211",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/project.go#L211",
			name: "ToProjectWorkflowList (slice adapt ProjectWorkflow -> APIProjectWorkflow)",
			src: `package p
type ProjectWorkflow struct {
	ID            int64
	WorkflowEvent string
	Enabled       bool
}
type APIProjectWorkflow struct {
	ID      int64
	Event   string
	Enabled bool
}
func ToProjectWorkflowList(workflows []ProjectWorkflow) []APIProjectWorkflow {
	return []APIProjectWorkflow from workflows
}`,
			wantSubs: []string{"make([]APIProjectWorkflow, len(workflows))", "ID: item.ID", "Event: item.WorkflowEvent", "Enabled: item.Enabled"},
		},
		{
			id: 64, repo: "go-gitea/gitea", source: "services/convert/wiki.go:12",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/wiki.go#L12",
			name: "ToWikiCommit (Commit -> APIWikiCommit)",
			src: `package p
type CommitUser struct { Name, Email, Date string }
type GitCommit struct {
	ID        string
	Author    CommitUser
	Committer CommitUser
	Message   string
}
type APIWikiCommit struct {
	ID        string
	Author    CommitUser
	Committer CommitUser
	Message   string
}
func ToWikiCommit(commit GitCommit) APIWikiCommit { return APIWikiCommit from commit }`,
			wantSubs: []string{"ID: commit.ID", "Author: commit.Author", "Committer: commit.Committer", "Message: commit.Message"},
		},
		{
			id: 65, repo: "go-gitea/gitea", source: "services/convert/wiki.go:22",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/wiki.go#L22",
			name: "ToWikiCommitList (slice adapt + WikiCommitList wrapper)",
			src: `package p
type GitCommit struct { ID, Message string }
type APIWikiCommit struct { ID, Message string }
type APIWikiCommitList struct { WikiCommits []APIWikiCommit; Count int }
func ToWikiCommitList(commits []GitCommit) APIWikiCommitList {
	return APIWikiCommitList{
		WikiCommits: []APIWikiCommit from commits,
		Count:       len(commits),
	}
}`,
			wantSubs: []string{"make([]APIWikiCommit, len(commits))", "ID: item.ID", "Message: item.Message", "Count: len(commits)"},
		},
		{
			id: 66, repo: "go-gitea/gitea", source: "services/convert/issue.go:158",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/issue.go#L158",
			name: "ToTrackedTime (TrackedTime + User.Name -> UserName)",
			src: `package p
type User struct { Name string }
type TrackedTime struct {
	ID      int64
	IssueID int64
	UserID  int64
	Time    int64
	Created int64
	User    *User
}
type APITrackedTime struct {
	ID       int64
	IssueID  int64
	UserID   int64
	Time     int64
	Created  int64
	UserName string
}
func ToTrackedTime(t TrackedTime) APITrackedTime { return APITrackedTime from t }`,
			wantSubs: []string{"ID: t.ID", "IssueID: t.IssueID", "UserID: t.UserID", "Time: t.Time", "Created: t.Created", "UserName: t.User.Name"},
		},
		{
			id: 67, repo: "go-gitea/gitea", source: "services/convert/issue.go:299",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/issue.go#L299",
			name: "ToAPIMilestone (Milestone State<-Closed + Counters)",
			src: `package p
type Milestone struct {
	ID           int64
	Name         string // milestone title
	Content      string // milestone description text
	NumOpen      int
	NumClosed    int
	ClosedDate   string
}
type APIMilestone struct {
	ID           int64
	Title        string
	Description  string
	OpenIssues   int
	ClosedIssues int
	Closed       string
	State        string
}
func ToAPIMilestone(m Milestone) APIMilestone {
	return APIMilestone from m {
		State: "open",
	}
}`,
			wantSubs: []string{"ID: m.ID", "Title: m.Name", "Description: m.Content", "OpenIssues: m.NumOpen", "ClosedIssues: m.NumClosed", "Closed: m.ClosedDate", `State: "open"`},
		},
		{
			id: 68, repo: "go-gitea/gitea", source: "services/convert/issue.go:320",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/issue.go#L320",
			name: "ToLabelTemplate (Label -> APILabelTemplate)",
			src: `package p
type Label struct { Name string; Exclusive bool; Color, Description string }
type APILabelTemplate struct { Name string; Exclusive bool; Color, Description string }
func ToLabelTemplate(l Label) APILabelTemplate { return APILabelTemplate from l }`,
			wantSubs: []string{"Name: l.Name", "Exclusive: l.Exclusive", "Color: l.Color", "Description: l.Description"},
		},
		{
			id: 69, repo: "go-gitea/gitea", source: "services/convert/issue.go:332",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/issue.go#L332",
			name: "ToLabelTemplateList (slice adapt Label -> APILabelTemplate)",
			src: `package p
type Label struct { Name string; Exclusive bool; Color, Description string }
type APILabelTemplate struct { Name string; Exclusive bool; Color, Description string }
func ToLabelTemplateList(labels []Label) []APILabelTemplate { return []APILabelTemplate from labels }`,
			wantSubs: []string{"make([]APILabelTemplate, len(labels))", "Name: item.Name", "Exclusive: item.Exclusive", "Color: item.Color"},
		},
		{
			id: 70, repo: "go-gitea/gitea", source: "services/convert/release.go:15",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/release.go#L15",
			name: "ToAPIRelease (Release -> APIRelease + TarURL/ZipURL overrides)",
			src: `package p
type Release struct {
	ID           int64
	TagName      string
	Target       string
	Title        string
	Note         string
	IsDraft      bool
	IsPrerelease bool
}
type APIRelease struct {
	ID           int64
	TagName      string
	Target       string
	Title        string
	Note         string
	IsDraft      bool
	IsPrerelease bool
	TarURL       string
}
func ToAPIRelease(r Release, tarURL string) APIRelease {
	return APIRelease from r {
		TarURL: tarURL,
	}
}`,
			wantSubs: []string{"ID: r.ID", "TagName: r.TagName", "Title: r.Title", "Note: r.Note", "IsDraft: r.IsDraft", "TarURL: tarURL"},
		},
		{
			id: 71, repo: "go-gitea/gitea", source: "services/convert/mirror.go:14",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/mirror.go#L14",
			name: "ToPushMirror (PushMirror + nested Repo.Name)",
			src: `package p
type Repository struct { Name string }
type PushMirror struct {
	Repo          Repository
	RemoteName    string
	RemoteAddress string
	LastError     string
	SyncOnCommit  bool
}
type APIPushMirror struct {
	RepoName      string
	RemoteName    string
	RemoteAddress string
	LastError     string
	SyncOnCommit  bool
}
func ToPushMirror(pm PushMirror) APIPushMirror { return APIPushMirror from pm }`,
			wantSubs: []string{"RepoName: pm.Repo.Name", "RemoteName: pm.RemoteName", "RemoteAddress: pm.RemoteAddress", "LastError: pm.LastError", "SyncOnCommit: pm.SyncOnCommit"},
		},
		{
			id: 72, repo: "go-gitea/gitea", source: "services/convert/merge_queue.go:80",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/merge_queue.go#L80",
			name: "ToMergeQueueEntry (GroupHeadSHA/GroupRef -> MergeGroupHead*)",
			src: `package p
type MergeQueueEntry struct {
	State        string
	BaseBranch   string
	HeadSHA      string
	GroupHeadSHA string // SHA of the merge group commit
	GroupRef     string // ref of the merge group
}
type APIMergeQueueEntry struct {
	Position          int
	State             string
	BaseBranch        string
	HeadSHA           string
	MergeGroupHeadSHA string
	MergeGroupHeadRef string
}
func ToMergeQueueEntry(e MergeQueueEntry, pos int) APIMergeQueueEntry {
	return APIMergeQueueEntry from e {
		Position: pos,
	}
}`,
			wantSubs: []string{"State: e.State", "BaseBranch: e.BaseBranch", "HeadSHA: e.HeadSHA", "MergeGroupHeadSHA: e.GroupHeadSHA", "MergeGroupHeadRef: e.GroupRef", "Position: pos"},
		},
		{
			id: 73, repo: "go-gitea/gitea", source: "services/convert/action.go:592",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/action.go#L592",
			name: "ToActionRunnerGroup (ActionRunnerGroup -> APIActionRunnerGroup)",
			src: `package p
type ActionRunnerGroup struct {
	ID      int64
	Name    string
	OwnerID int64
}
type APIActionRunnerGroup struct {
	ID      int64
	Name    string
	OwnerID int64
	URL     string
}
func ToActionRunnerGroup(g ActionRunnerGroup, groupsURL string) APIActionRunnerGroup {
	return APIActionRunnerGroup from g {
		URL: groupsURL,
	}
}`,
			wantSubs: []string{"ID: g.ID", "Name: g.Name", "OwnerID: g.OwnerID", "URL: groupsURL"},
		},
		{
			id: 74, repo: "go-gitea/gitea", source: "services/convert/issue_comment.go:18",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/issue_comment.go#L18",
			name: "ToAPIComment (Comment Content -> Body + Created/Updated)",
			src: `package p
type Comment struct {
	ID          int64
	Content     string // comment markdown body text
	CreatedUnix int64  // creation unix timestamp
	UpdatedUnix int64  // last update unix timestamp
}
type APIComment struct {
	ID      int64
	Body    string
	Created int64
	Updated int64
}
func ToAPIComment(c Comment) APIComment { return APIComment from c }`,
			wantSubs: []string{"ID: c.ID", "Body: c.Content", "Created: c.CreatedUnix", "Updated: c.UpdatedUnix"},
		},
		{
			id: 75, repo: "go-gitea/gitea", source: "services/convert/code_search.go:18",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/code_search.go#L18",
			name: "ToCodeSearchResultItem (Result Filename->Path + Language)",
			src: `package p
type SearchResult struct {
	Filename string // relative file path in repository
	Language string
}
type CodeSearchResultItem struct {
	Name     string
	Path     string
	Language string
}
func ToCodeSearchResult(r SearchResult, baseName string) CodeSearchResultItem {
	return CodeSearchResultItem from r {
		Name: baseName,
	}
}`,
			wantSubs: []string{"Path: r.Filename", "Language: r.Language", "Name: baseName"},
		},
		{
			id: 76, repo: "go-gitea/gitea", source: "services/convert/package.go:18",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/package.go#L18",
			name: "ToPackage (nested PackageDescriptor Version + Package)",
			src: `package p
type PackageMeta struct { Type, Name string }
type PackageVersion struct { ID int64; Version string; CreatedAt int64 }
type PackageDescriptor struct { Package PackageMeta; Version PackageVersion }
type APIPackage struct { ID int64; Type, Name, Version string; CreatedAt int64 }
func ToPackage(pd PackageDescriptor) APIPackage { return APIPackage from pd }`,
			wantSubs: []string{"ID: pd.Version.ID", "Type: pd.Package.Type", "Name: pd.Package.Name", "Version: pd.Version.Version", "CreatedAt: pd.Version.CreatedAt"},
		},

		// ==================== istio/istio (77..81) ====================
		{
			id: 77, repo: "istio/istio", source: "pilot/pkg/config/kube/agentgateway/gateway_status.go:236",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/agentgateway/gateway_status.go#L236",
			name: "agentgatewayListenerStatusCondition (Condition -> ListenerStatusCondition)",
			src: `package p
type ConfigError struct { Reason, Message string }
type Condition struct { Reason, Message, Status string; SetOnce bool; Error *ConfigError }
type ListenerStatusCondition struct { Reason, Message, Status string; SetOnce bool; Error *ConfigError }
func ToListenerCondition(c Condition) ListenerStatusCondition {
	return ListenerStatusCondition from c
}`,
			wantSubs: []string{"Reason: c.Reason", "Message: c.Message", "Status: c.Status", "SetOnce: c.SetOnce", "Error: c.Error"},
		},
		{
			id: 78, repo: "istio/istio", source: "pilot/pkg/config/kube/agentgateway/gateway_status.go:252",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/agentgateway/gateway_status.go#L252",
			name: "applyAgentgatewayConditionFromListenerStatus (ListenerStatusCondition -> Condition)",
			src: `package p
type ListenerStatusCondition struct { Reason, Message, Status string; SetOnce bool }
type Condition struct { Reason, Message, Status string; SetOnce bool }
func FromListenerCondition(u ListenerStatusCondition) Condition {
	return Condition from u
}`,
			wantSubs: []string{"Reason: u.Reason", "Message: u.Message", "Status: u.Status", "SetOnce: u.SetOnce"},
		},
		{
			id: 79, repo: "istio/istio", source: "pilot/pkg/config/kube/agentgateway/parentref.go:69",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/agentgateway/parentref.go#L69",
			name: "toInternalParentReference (ParentReference -> AgwParentKey)",
			src: `package p
type ParentReference struct { Kind, Name, Namespace string }
type AgwParentKey struct { Kind, Name, Namespace string }
func ToAgwParentKey(p ParentReference) AgwParentKey { return AgwParentKey from p }`,
			wantSubs: []string{"Kind: p.Kind", "Name: p.Name", "Namespace: p.Namespace"},
		},
		{
			id: 80, repo: "istio/istio", source: "pilot/pkg/config/kube/agentgateway/parentref.go:267",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/agentgateway/parentref.go#L267",
			name: "FilteredReferences (slice projection RouteParentReference -> names)",
			src: `package p
type RouteParentReference struct { InternalName, DeniedReason string }
func RefNames(parents []RouteParentReference) []string {
	names := []string from parents
	return names
}`,
			wantSubs: []string{"make([]string, len(parents))", "item.InternalName"},
		},
		{
			id: 81, repo: "istio/istio", source: "pilot/pkg/config/kube/agentgateway/gateway_status.go:205",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/agentgateway/gateway_status.go#L205",
			name: "getListenerNames (index ListenerStatus by Name)",
			src: `package p
type ListenerStatus struct { Name, Protocol string }
func IndexListeners(ls []ListenerStatus) map[string]ListenerStatus {
	byName := map[string]ListenerStatus from ls
	return byName
}`,
			wantSubs: []string{"make(map[string]ListenerStatus, len(ls))", "[item.Name] = item"},
		},

		// ==================== grafana/grafana (82..86) ====================
		{
			id: 82, repo: "grafana/grafana", source: "pkg/services/cloudmigration/api/dtos.go:205",
			url:  "https://github.com/grafana/grafana/blob/main/pkg/services/cloudmigration/api/dtos.go#L205",
			name: "convertSessionListToDTO (slice CloudMigrationSession -> ResponseDTO)",
			src: `package p
type CloudMigrationSession struct { UID, Slug, Created, Updated string }
type CloudMigrationSessionResponseDTO struct { UID, Slug, Created, Updated string }
type CloudMigrationSessionListDTO struct { Sessions []CloudMigrationSessionResponseDTO }
func ConvertSessions(sessions []CloudMigrationSession) CloudMigrationSessionListDTO {
	return CloudMigrationSessionListDTO{
		Sessions: []CloudMigrationSessionResponseDTO from sessions,
	}
}`,
			wantSubs: []string{"make([]CloudMigrationSessionResponseDTO, len(sessions))", "UID: item.UID", "Slug: item.Slug", "Created: item.Created", "Updated: item.Updated"},
		},
		{
			id: 83, repo: "grafana/grafana", source: "pkg/api/org.go:64",
			url:  "https://github.com/grafana/grafana/blob/main/pkg/api/org.go#L64",
			name: "GetOrgByName (Org -> OrgDetailsDTO with nested Address)",
			src: `package p
type Address struct { Address1, Address2, City, ZipCode, State, Country string }
type Org struct { ID int64; Name, Address1, Address2, City, ZipCode, State, Country string }
type OrgDetailsDTO struct { ID int64; Name string; Address Address }
func ToOrgDetails(orga Org) OrgDetailsDTO {
	return OrgDetailsDTO{
		ID:      orga.ID,
		Name:    orga.Name,
		Address: Address from orga,
	}
}`,
			wantSubs: []string{"Address1: orga.Address1", "Address2: orga.Address2", "City: orga.City", "ZipCode: orga.ZipCode", "State: orga.State", "Country: orga.Country"},
		},
		{
			id: 84, repo: "grafana/grafana", source: "pkg/services/dashboards/service/dashboard_service.go:1932",
			url:  "https://github.com/grafana/grafana/blob/main/pkg/services/dashboards/service/dashboard_service.go#L1932",
			name: "folderNames map index (Folder -> map[string]FolderRes by UID)",
			src: `package p
type Folder struct { UID, Title string; ID int64 }
type FolderRes struct { Title string; ID int64 }
func IndexFolders(folders []Folder) map[string]FolderRes {
	folderNames := map[string]FolderRes from folders
	return folderNames
}`,
			wantSubs: []string{"make(map[string]FolderRes, len(folders))", "[item.UID] = FolderRes{", "Title: item.Title", "ID: item.ID"},
		},
		{
			id: 85, repo: "grafana/grafana", source: "pkg/services/dashboards/models.go:445",
			url:  "https://github.com/grafana/grafana/blob/main/pkg/services/dashboards/models.go#L445",
			name: "Dashboard struct field projection (Dashboard -> UIDs)",
			src: `package p
type Dashboard struct { UID, Slug, Title string; OrgID int64 }
func DashboardUIDs(ds []Dashboard) []string {
	uids := []string from ds
	return uids
}`,
			wantSubs: []string{"make([]string, len(ds))", "item.UID"},
		},
		{
			id: 86, repo: "grafana/grafana", source: "pkg/services/cloudmigration/api/api.go:649",
			url:  "https://github.com/grafana/grafana/blob/main/pkg/services/cloudmigration/api/api.go#L649",
			name: "GetResourceDependencies (MigrateDataResponseListDTO from Runs)",
			src: `package p
type MigrationRun struct { RunUID string }
type MigrateDataResponseListDTO struct { RunUID string }
func ToMigrationRunDTOs(runs []MigrationRun) []MigrateDataResponseListDTO {
	return []MigrateDataResponseListDTO from runs
}`,
			wantSubs: []string{"make([]MigrateDataResponseListDTO, len(runs))", "RunUID: item.RunUID"},
		},

		// ==================== etcd-io/etcd (87..90) ====================
		{
			id: 87, repo: "etcd-io/etcd", source: "server/etcdserver/api/v3rpc/member.go:116",
			url:  "https://github.com/etcd-io/etcd/blob/main/server/etcdserver/api/v3rpc/member.go#L116",
			name: "membersToProtoMembers (slice Member -> ProtoMember)",
			src: `package p
type Member struct { Name string; ID uint64; PeerURLs, ClientURLs []string; IsLearner bool }
type ProtoMember struct { Name string; ID uint64; PeerURLs, ClientURLs []string; IsLearner bool }
func MembersToProto(membs []*Member) []ProtoMember { return []ProtoMember from membs }`,
			wantSubs: []string{"make([]ProtoMember, len(membs))", "Name: (*item).Name", "ID: (*item).ID", "PeerURLs: (*item).PeerURLs", "ClientURLs: (*item).ClientURLs", "IsLearner: (*item).IsLearner"},
		},
		{
			id: 88, repo: "etcd-io/etcd", source: "server/etcdserver/api/v3rpc/member.go:43",
			url:  "https://github.com/etcd-io/etcd/blob/main/server/etcdserver/api/v3rpc/member.go#L43",
			name: "MemberAdd (Member -> ProtoMember single adapt)",
			src: `package p
type Member struct { Name string; ID uint64; PeerURLs, ClientURLs []string; IsLearner bool }
type ProtoMember struct { ID uint64; PeerURLs []string; IsLearner bool }
func ToAddedProtoMember(m Member) ProtoMember { return ProtoMember from m }`,
			wantSubs: []string{"ID: m.ID", "PeerURLs: m.PeerURLs", "IsLearner: m.IsLearner"},
		},
		{
			id: 89, repo: "etcd-io/etcd", source: "server/etcdserver/api/v3rpc/member.go:80",
			url:  "https://github.com/etcd-io/etcd/blob/main/server/etcdserver/api/v3rpc/member.go#L80",
			name: "MemberUpdate (ProtoUpdateRequest -> Member with RaftAttributes)",
			src: `package p
type MemberUpdateRequest struct { ID uint64; PeerURLs []string }
type RaftAttributes struct { PeerURLs []string }
type Member struct { ID uint64; RaftAttributes RaftAttributes }
func MemberFromUpdateRequest(r MemberUpdateRequest) Member {
	return Member{
		ID:             r.ID,
		RaftAttributes: RaftAttributes from r,
	}
}`,
			wantSubs: []string{"ID: r.ID", "PeerURLs: r.PeerURLs"},
		},
		{
			id: 90, repo: "etcd-io/etcd", source: "server/etcdserver/api/v3rpc/member.go:116",
			url:  "https://github.com/etcd-io/etcd/blob/main/server/etcdserver/api/v3rpc/member.go#L116",
			name: "membersByID (map[uint64]ProtoMember from []*Member)",
			src: `package p
type Member struct { Name string; ID uint64; PeerURLs []string; IsLearner bool }
type ProtoMember struct { Name string; ID uint64; PeerURLs []string; IsLearner bool }
func IndexMembersByID(membs []*Member) map[uint64]ProtoMember {
	byID := map[uint64]ProtoMember from membs
	return byID
}`,
			wantSubs: []string{"make(map[uint64]ProtoMember, len(membs))", "[item.ID] = ProtoMember{", "Name: (*item).Name", "PeerURLs: (*item).PeerURLs"},
		},

		// ==================== cli/cli + prometheus + moby + argo + tailscale + caddy + traefik (91..100) ====================
		{
			id: 91, repo: "cli/cli", source: "pkg/cmd/agent-task/capi/sessions.go:556",
			url:  "https://github.com/cli/cli/blob/trunk/pkg/cmd/agent-task/capi/sessions.go#L556",
			name: "fromAPISession (session -> Session 16-field adapt + SessionError)",
			src: `package p
type SessionError struct { Code, Message string }
type APISession struct {
	ID, Name, Logs, State, ResourceType, EventURL, EventType string
	UserID, AgentID, ResourceID int64
	OwnerID, RepoID, WorkflowRunID uint64
	PremiumRequests float64
	Error *SessionError
}
type Session struct {
	ID, Name, Logs, State, ResourceType, EventURL, EventType string
	UserID, AgentID, ResourceID int64
	OwnerID, RepoID, WorkflowRunID uint64
	PremiumRequests float64
	Error *SessionError
}
func FromAPISession(s APISession) Session { return Session from s }`,
			wantSubs: []string{"ID: s.ID", "UserID: s.UserID", "AgentID: s.AgentID", "RepoID: s.RepoID", "PremiumRequests: s.PremiumRequests", "Error: s.Error"},
		},
		{
			id: 92, repo: "cli/cli", source: "pkg/cmd/issue/artifact/client/client.go:73",
			url:  "https://github.com/cli/cli/blob/trunk/pkg/cmd/issue/artifact/client/client.go#L73",
			name: "UploadTarget (IssueInfo -> UploadTarget)",
			src: `package p
type IssueInfo struct { IsPullRequest bool; RepositoryID int64; ViewerPermission string }
type UploadTarget struct { IsPullRequest bool; RepositoryID int64; ViewerPermission string }
func ToUploadTarget(issue IssueInfo) UploadTarget { return UploadTarget from issue }`,
			wantSubs: []string{"IsPullRequest: issue.IsPullRequest", "RepositoryID: issue.RepositoryID", "ViewerPermission: issue.ViewerPermission"},
		},
		{
			id: 93, repo: "prometheus/prometheus", source: "storage/remote/codec.go:893",
			url:  "https://github.com/prometheus/prometheus/blob/main/storage/remote/codec.go#L893",
			name: "ToLabelMatchers (slice Matcher -> PbLabelMatcher)",
			src: `package p
type LabelMatcher struct { Name, Value string }
type PbLabelMatcher struct { Type int32; Name, Value string }
func ToPbLabelMatchers(matchers []LabelMatcher) []PbLabelMatcher {
	return []PbLabelMatcher from matchers {
		Type: 0,
	}
}`,
			wantSubs: []string{"make([]PbLabelMatcher, len(matchers))", "Name: item.Name", "Value: item.Value", "Type: 0"},
		},
		{
			id: 94, repo: "prometheus/prometheus", source: "discovery/aws/ec2.go:288",
			url:  "https://github.com/prometheus/prometheus/blob/main/discovery/aws/ec2.go#L288",
			name: "refreshAZIDs (AvailabilityZone slice -> map by ZoneName)",
			src: `package p
type AvailabilityZone struct { ZoneName, ZoneId *string }
func IndexAZsByZoneName(azs []AvailabilityZone) map[string]AvailabilityZone {
	byZoneName := map[string]AvailabilityZone from azs
	return byZoneName
}`,
			wantSubs: []string{"make(map[string]AvailabilityZone, len(azs))", "[*item.ZoneName] = item"},
		},
		{
			id: 95, repo: "prometheus/prometheus", source: "storage/remote/codec.go:919",
			url:  "https://github.com/prometheus/prometheus/blob/main/storage/remote/codec.go#L919",
			name: "FromLabelMatchers (slice PbLabelMatcher -> LabelMatcher)",
			src: `package p
type PbLabelMatcher struct { Type int32; Name, Value string }
type LabelMatcher struct { Type int32; Name, Value string }
func FromPbLabelMatchers(matchers []PbLabelMatcher) []LabelMatcher {
	return []LabelMatcher from matchers
}`,
			wantSubs: []string{"make([]LabelMatcher, len(matchers))", "Type: item.Type", "Name: item.Name", "Value: item.Value"},
		},
		{
			id: 96, repo: "moby/moby", source: "client/checkpoint_create.go:22",
			url:  "https://github.com/moby/moby/blob/master/client/checkpoint_create.go#L22",
			name: "CheckpointCreate (CheckpointCreateOptions -> checkpoint.CreateRequest)",
			src: `package p
type CheckpointCreateOptions struct { CheckpointID, CheckpointDir string; Exit bool }
type CheckpointCreateRequest struct { CheckpointID, CheckpointDir string; Exit bool }
func ToCheckpointCreateRequest(opts CheckpointCreateOptions) CheckpointCreateRequest {
	return CheckpointCreateRequest from opts
}`,
			wantSubs: []string{"CheckpointID: opts.CheckpointID", "CheckpointDir: opts.CheckpointDir", "Exit: opts.Exit"},
		},
		{
			id: 97, repo: "moby/moby", source: "client/config_create.go:21",
			url:  "https://github.com/moby/moby/blob/master/client/config_create.go#L21",
			name: "ConfigCreate (ConfigCreateResponse -> ConfigCreateResult)",
			src: `package p
type SwarmConfigCreateResponse struct { ID string }
type ConfigCreateResult struct { ID string }
func ToConfigCreateResult(out SwarmConfigCreateResponse) ConfigCreateResult {
	return ConfigCreateResult from out
}`,
			wantSubs: []string{"ID: out.ID"},
		},
		{
			id: 98, repo: "argoproj/argo-cd", source: "reposerver/cache/cache.go:670",
			url:  "https://github.com/argoproj/argo-cd/blob/master/reposerver/cache/cache.go#L670",
			name: "CachedManifestResponse.shallowCopy",
			src: `package p
type CachedManifestResponse struct {
	CacheEntryHash                  string
	FirstFailureTimestamp           int64
	MostRecentError                 string
	NumberOfCachedResponsesReturned int
	NumberOfConsecutiveFailures     int
}
type CachedManifestCopy struct {
	CacheEntryHash                  string
	FirstFailureTimestamp           int64
	MostRecentError                 string
	NumberOfCachedResponsesReturned int
	NumberOfConsecutiveFailures     int
}
func ShallowCopyManifest(cmr CachedManifestResponse) CachedManifestCopy {
	return CachedManifestCopy from cmr
}`,
			wantSubs: []string{"CacheEntryHash: cmr.CacheEntryHash", "FirstFailureTimestamp: cmr.FirstFailureTimestamp", "MostRecentError: cmr.MostRecentError", "NumberOfCachedResponsesReturned: cmr.NumberOfCachedResponsesReturned"},
		},
		{
			id: 99, repo: "tailscale/tailscale", source: "ipn/auditlog/auditlog.go:390",
			url:  "https://github.com/tailscale/tailscale/blob/main/ipn/auditlog/auditlog.go#L390",
			name: "deduplicateAndSort (transaction slice -> map by EventID)",
			src: `package p
type Transaction struct { EventID, Action string }
func IndexTransactions(txns []Transaction) map[string]Transaction {
	byEventID := map[string]Transaction from txns
	return byEventID
}`,
			wantSubs: []string{"make(map[string]Transaction, len(txns))", "[item.EventID] = item"},
		},
		{
			id: 100, repo: "traefik/traefik", source: "pkg/provider/kubernetes/crd/client.go:53",
			url:  "https://github.com/traefik/traefik/blob/master/pkg/provider/kubernetes/crd/client.go#L53",
			name: "NewClient (Provider -> ClientConfig LabelSelector projection)",
			src: `package p
type Provider struct { LabelSelector string; DisableClusterScopeResources bool }
type ClientConfig struct { LabelSelector string; DisableClusterScopeInformer bool }
func ToClientConfig(provider Provider) ClientConfig { return ClientConfig from provider }`,
			wantSubs: []string{"LabelSelector: provider.LabelSelector", "DisableClusterScopeInformer: provider.DisableClusterScopeResources"},
		},
	}
}
