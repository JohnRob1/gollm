package transpile_test

// buildGitHubRealWorldExtra returns cases 31..100 of the real-world GitHub
// non-deterministic benchmark suite. Every case uses valid Go with gollm/decide,
// carries real upstream evidence (tags/doc comments), and requires COBA.
func buildGitHubRealWorldExtra() []ghRealCase {
	return []ghRealCase{
		// 31. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:39 (Convert_autoscaling_ExternalMetricSource_To_v1 (nested Metric + Target))
		{
			id: 31, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:39",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L39",
			name:     "Convert_autoscaling_ExternalMetricSource_To_v1 (nested Metric + Target)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\t// it is the string-encoded form of a standard kubernetes label selector\n\t// +optional\n\tSelector *Selector\n}\n\n// MetricTarget defines the target value, average value, or average utilization of a specific metric\ntype MetricTarget struct {\n\t// Type represents whether the metric type is Utilization, Value, or AverageValue\n\tType string\n\t// Value is the target value of the metric (as a quantity).\n\tValue *int64\n\t// TargetAverageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tAverageValue *int64\n}\n\ntype InternalExternalMetricSource struct {\n\t// Metric identifies the target metric by name and selector\n\tMetric MetricIdentifier\n\t// Target specifies the target value for the given metric\n\tTarget MetricTarget\n}\n\ntype V1ExternalMetricSource struct {\n\t// metricName is the name of the metric in question.\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// metricSelector is used to identify a specific time series\n\t// within a given metric.\n\tMetricSelector *Selector `json:\"metricSelector,omitempty\" protobuf:\"bytes,2,opt,name=metricSelector\"`\n\t// targetValue is the target value of the metric (as a quantity).\n\t// Mutually exclusive with TargetAverageValue.\n\tTargetValue *int64 `json:\"targetValue,omitempty\" protobuf:\"bytes,3,opt,name=targetValue\"`\n\t// targetAverageValue is the target per-pod value of global metric (as a quantity).\n\t// Mutually exclusive with TargetValue.\n\tTargetAverageValue *int64 `json:\"targetAverageValue,omitempty\" protobuf:\"bytes,4,opt,name=targetAverageValue\"`\n}\n\nfunc ToV1ExternalMetricSource(in InternalExternalMetricSource) V1ExternalMetricSource {\n\treturn decide.From[V1ExternalMetricSource](in)\n}",
			wantSubs: []string{"MetricName: in.Metric.Name", "MetricSelector: in.Metric.Selector", "TargetValue: in.Target.Value", "TargetAverageValue: in.Target.AverageValue"},
		},
		// 32. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:47 (Convert_v1_ExternalMetricSource_To_autoscaling (projection into MetricTarget))
		{
			id: 32, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:47",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L47",
			name:     "Convert_v1_ExternalMetricSource_To_autoscaling (projection into MetricTarget)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\n// MetricTarget defines the target value, average value, or average utilization of a specific metric\ntype MetricTarget struct {\n\t// Type represents whether the metric type is Utilization, Value, or AverageValue\n\tType string\n\t// Value is the target value of the metric (as a quantity).\n\tValue *int64\n\t// TargetAverageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tAverageValue *int64\n}\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\t// it is the string-encoded form of a standard kubernetes label selector\n\t// +optional\n\tSelector *Selector\n}\n\ntype V1ExternalMetricSource struct {\n\t// metricName is the name of the metric in question.\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// metricSelector is used to identify a specific time series\n\t// within a given metric.\n\tMetricSelector *Selector `json:\"metricSelector,omitempty\" protobuf:\"bytes,2,opt,name=metricSelector\"`\n\t// targetValue is the target value of the metric (as a quantity).\n\t// Mutually exclusive with TargetAverageValue.\n\tTargetValue *int64 `json:\"targetValue,omitempty\" protobuf:\"bytes,3,opt,name=targetValue\"`\n\t// targetAverageValue is the target per-pod value of global metric (as a quantity).\n\t// Mutually exclusive with TargetValue.\n\tTargetAverageValue *int64 `json:\"targetAverageValue,omitempty\" protobuf:\"bytes,4,opt,name=targetAverageValue\"`\n}\n\ntype InternalExternalMetricSource struct {\n\t// Metric identifies the target metric by name and selector\n\tMetric MetricIdentifier\n\t// Target specifies the target value for the given metric\n\tTarget MetricTarget\n}\n\nfunc FromV1ExternalMetricSource(in V1ExternalMetricSource) InternalExternalMetricSource {\n\treturn InternalExternalMetricSource{\n\t\tMetric: decide.From[MetricIdentifier](in),\n\t\tTarget: decide.From[MetricTarget](in, MetricTarget{\n\t\t\tType: \"AverageValue\",\n\t\t}),\n\t}\n}",
			wantSubs: []string{"Name: in.MetricName", "Selector: in.MetricSelector", "Value: in.TargetValue", "AverageValue: in.TargetAverageValue", "Type: \"AverageValue\""},
		},
		// 33. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:69 (Convert_autoscaling_ObjectMetricSource_To_v1 (nested Target & Metric))
		{
			id: 33, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:69",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L69",
			name:     "Convert_autoscaling_ObjectMetricSource_To_v1 (nested Target & Metric)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\ntype ObjectRef struct {\n\t// kind is the kind of the referent\n\tKind string `json:\"kind\" protobuf:\"bytes,1,opt,name=kind\"`\n\t// name is the name of the referent\n\tName string `json:\"name\" protobuf:\"bytes,2,opt,name=name\"`\n\t// apiVersion is the API version of the referent\n\tAPIVersion string `json:\"apiVersion,omitempty\" protobuf:\"bytes,3,opt,name=apiVersion\"`\n}\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\tSelector *Selector\n}\n\n// MetricTarget defines the target value, average value, or average utilization of a specific metric\ntype MetricTarget struct {\n\t// Value is the target value of the metric (as a quantity).\n\tValue *int64\n\t// TargetAverageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tAverageValue *int64\n}\n\ntype InternalObjectMetricSource struct {\n\t// DescribedObject is the described Kubernetes object.\n\tDescribedObject ObjectRef\n\t// Target specifies the target value for the given metric.\n\tTarget MetricTarget\n\t// Metric identifies the target metric by name and selector.\n\tMetric MetricIdentifier\n}\n\ntype V1ObjectMetricSource struct {\n\t// target is the described Kubernetes object.\n\tTarget ObjectRef `json:\"target\" protobuf:\"bytes,1,name=target\"`\n\t// metricName is the name of the metric in question.\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,2,name=metricName\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric.\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,4,name=selector\"`\n\t// targetValue is the target value of the metric (as a quantity).\n\tTargetValue int64 `json:\"targetValue\" protobuf:\"bytes,3,name=targetValue\"`\n\t// averageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tAverageValue *int64 `json:\"averageValue,omitempty\" protobuf:\"bytes,5,name=averageValue\"`\n}\n\nfunc ToV1ObjectMetricSource(in InternalObjectMetricSource) V1ObjectMetricSource {\n\treturn V1ObjectMetricSource{\n\t\tTarget:       decide.From[ObjectRef](in),\n\t\tMetricName:   decide.From[string](in),\n\t\tSelector:     decide.From[*Selector](in),\n\t\tTargetValue:  decide.From[int64](in),\n\t\tAverageValue: decide.From[*int64](in),\n\t}\n}",
			wantSubs: []string{"Target:       in.DescribedObject", "MetricName:   in.Metric.Name", "Selector:     in.Metric.Selector", "TargetValue:  *in.Target.Value", "AverageValue: in.Target.AverageValue"},
		},
		// 34. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:84 (Convert_v1_ObjectMetricSource_To_autoscaling (cross-nested ObjectRef + Metric))
		{
			id: 34, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:84",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L84",
			name:     "Convert_v1_ObjectMetricSource_To_autoscaling (cross-nested ObjectRef + Metric)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\ntype ObjectRef struct{ Kind, Name, APIVersion string }\n\n// V1ObjectMetricSource mirrors staging/src/k8s.io/api/autoscaling/v1.ObjectMetricSource.\ntype V1ObjectMetricSource struct {\n\t// target is the described Kubernetes object.\n\tTarget ObjectRef `json:\"target\" protobuf:\"bytes,1,name=target\"`\n\t// metricName is the name of the metric in question.\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,2,name=metricName\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric.\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,4,name=selector\"`\n\t// targetValue is the target value of the metric (as a quantity).\n\tTargetValue int64 `json:\"targetValue\" protobuf:\"bytes,3,name=targetValue\"`\n\t// averageValue is the target value of the average of the metric across all relevant pods (as a quantity).\n\tAverageValue *int64 `json:\"averageValue,omitempty\" protobuf:\"bytes,5,name=averageValue\"`\n}\n\n// MetricIdentifier mirrors staging/src/k8s.io/api/autoscaling/v2.MetricIdentifier.\ntype MetricIdentifier struct {\n\t// name is the name of the given metric.\n\tName string `json:\"name\" protobuf:\"bytes,1,name=name\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric.\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,2,name=selector\"`\n}\n\n// MetricTarget mirrors staging/src/k8s.io/api/autoscaling/v2.MetricTarget.\ntype MetricTarget struct {\n\t// type represents whether the metric type is Utilization, Value, or AverageValue.\n\tType string `json:\"type\" protobuf:\"bytes,1,name=type\"`\n\t// value is the target value of the metric (as a quantity).\n\tValue *int64 `json:\"value,omitempty\" protobuf:\"bytes,2,opt,name=value\"`\n\t// averageValue is the target value of the average of the metric across all relevant pods (as a quantity).\n\tAverageValue *int64 `json:\"averageValue,omitempty\" protobuf:\"bytes,3,opt,name=averageValue\"`\n}\n\ntype InternalObjectMetricSource struct {\n\tDescribedObject ObjectRef\n\tTarget          MetricTarget\n\tMetric          MetricIdentifier\n}\n\nfunc FromV1ObjectMetricSource(in V1ObjectMetricSource) InternalObjectMetricSource {\n\treturn InternalObjectMetricSource{\n\t\tDescribedObject: decide.From[ObjectRef](in),\n\t\tMetric:          decide.From[MetricIdentifier](in),\n\t\tTarget: decide.From[MetricTarget](in, MetricTarget{\n\t\t\tType: \"Value\",\n\t\t}),\n\t}\n}",
			wantSubs: []string{"DescribedObject: in.Target", "Name: in.MetricName", "Selector: in.Selector", "&_ptr", "AverageValue: in.AverageValue"},
		},
		// 35. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:116 (Convert_autoscaling_PodsMetricSource_To_v1 (pointer deref + Metric))
		{
			id: 35, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:116",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L116",
			name:     "Convert_autoscaling_PodsMetricSource_To_v1 (pointer deref + Metric)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\tSelector *Selector\n}\n\n// MetricTarget defines the target value, average value, or average utilization of a specific metric\ntype MetricTarget struct {\n\t// TargetAverageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tAverageValue *int64\n}\n\ntype InternalPodsMetricSource struct {\n\t// metric identifies the target metric by name and selector\n\tMetric MetricIdentifier\n\t// target specifies the target value for the given metric\n\tTarget MetricTarget\n}\n\ntype V1PodsMetricSource struct {\n\t// metricName is the name of the metric in question\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,3,name=selector\"`\n\t// targetAverageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tTargetAverageValue int64 `json:\"targetAverageValue\" protobuf:\"bytes,2,name=targetAverageValue\"`\n}\n\nfunc ToV1PodsMetricSource(in InternalPodsMetricSource) V1PodsMetricSource {\n\treturn decide.From[V1PodsMetricSource](in)\n}",
			wantSubs: []string{"MetricName: in.Metric.Name", "Selector: in.Metric.Selector", "TargetAverageValue: *in.Target.AverageValue"},
		},
		// 36. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:126 (Convert_v1_PodsMetricSource_To_autoscaling (addr wrap + nested Metric))
		{
			id: 36, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:126",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L126",
			name:     "Convert_v1_PodsMetricSource_To_autoscaling (addr wrap + nested Metric)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\ntype V1PodsMetricSource struct {\n\t// metricName is the name of the metric in question\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,3,name=selector\"`\n\t// targetAverageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tTargetAverageValue int64 `json:\"targetAverageValue\" protobuf:\"bytes,2,name=targetAverageValue\"`\n}\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\tSelector *Selector\n}\n\n// MetricTarget defines the target value, average value, or average utilization of a specific metric\ntype MetricTarget struct {\n\t// Type represents whether the metric type is Utilization, Value, or AverageValue\n\tType string\n\t// TargetAverageValue is the target value of the average of the\n\t// metric across all relevant pods (as a quantity)\n\tAverageValue *int64\n}\n\ntype InternalPodsMetricSource struct {\n\t// metric identifies the target metric by name and selector\n\tMetric MetricIdentifier\n\t// target specifies the target value for the given metric\n\tTarget MetricTarget\n}\n\nfunc FromV1PodsMetricSource(in V1PodsMetricSource) InternalPodsMetricSource {\n\treturn InternalPodsMetricSource{\n\t\tMetric: decide.From[MetricIdentifier](in),\n\t\tTarget: decide.From[MetricTarget](in, MetricTarget{\n\t\t\tType: \"AverageValue\",\n\t\t}),\n\t}\n}",
			wantSubs: []string{"Name: in.MetricName", "Selector: in.Selector", "&_ptr", "Type: \"AverageValue\""},
		},
		// 37. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:140 (Convert_autoscaling_ExternalMetricStatus_To_v1 (Current deref + Metric))
		{
			id: 37, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:140",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L140",
			name:     "Convert_autoscaling_ExternalMetricStatus_To_v1 (Current deref + Metric)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\tSelector *Selector\n}\n\n// MetricValueStatus indicates the current value of a metric.\ntype MetricValueStatus struct {\n\t// Value is the current value of the metric (as a quantity).\n\tValue *int64\n\t// AverageValue is the current value of the average of the metric across all relevant pods (as a quantity).\n\tAverageValue *int64\n}\n\ntype InternalExternalMetricStatus struct {\n\t// Metric identifies the metric by name and selector.\n\tMetric MetricIdentifier\n\t// Current indicates the current value of the metric.\n\tCurrent MetricValueStatus\n}\n\ntype V1ExternalMetricStatus struct {\n\t// metricName is the name of a metric used for autoscaling in metric system.\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// metricSelector is used to identify a specific time series within a given metric.\n\tMetricSelector *Selector `json:\"metricSelector,omitempty\" protobuf:\"bytes,2,opt,name=metricSelector\"`\n\t// currentValue is the current value of the metric (as a quantity)\n\tCurrentValue int64 `json:\"currentValue\" protobuf:\"bytes,3,name=currentValue\"`\n\t// currentAverageValue is the current value of metric averaged over autoscaled pods.\n\tCurrentAverageValue *int64 `json:\"currentAverageValue,omitempty\" protobuf:\"bytes,4,opt,name=currentAverageValue\"`\n}\n\nfunc ToV1ExternalMetricStatus(in InternalExternalMetricStatus) V1ExternalMetricStatus {\n\treturn decide.From[V1ExternalMetricStatus](in)\n}",
			wantSubs: []string{"MetricName: in.Metric.Name", "MetricSelector: in.Metric.Selector", "CurrentValue: *in.Current.Value", "CurrentAverageValue: in.Current.AverageValue"},
		},
		// 38. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:152 (Convert_v1_ExternalMetricStatus_To_autoscaling (split Metric + Current))
		{
			id: 38, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:152",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L152",
			name:     "Convert_v1_ExternalMetricStatus_To_autoscaling (split Metric + Current)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\n// V1ExternalMetricStatus mirrors staging/src/k8s.io/api/autoscaling/v1.ExternalMetricStatus.\ntype V1ExternalMetricStatus struct {\n\t// metricName is the name of a metric used for autoscaling in metric system.\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// metricSelector is used to identify a specific time series within a given metric.\n\tMetricSelector *Selector `json:\"metricSelector,omitempty\" protobuf:\"bytes,2,opt,name=metricSelector\"`\n\t// currentValue is the current value of the metric (as a quantity).\n\tCurrentValue int64 `json:\"currentValue\" protobuf:\"bytes,3,name=currentValue\"`\n\t// currentAverageValue is the current value of metric averaged over autoscaled pods.\n\tCurrentAverageValue *int64 `json:\"currentAverageValue,omitempty\" protobuf:\"bytes,4,opt,name=currentAverageValue\"`\n}\n\n// MetricValueStatus mirrors staging/src/k8s.io/api/autoscaling/v2.MetricValueStatus.\ntype MetricValueStatus struct {\n\t// value is the current value of the metric (as a quantity).\n\tValue *int64 `json:\"value,omitempty\" protobuf:\"bytes,1,opt,name=value\"`\n\t// averageValue is the current value of the average of the metric across all relevant pods (as a quantity).\n\tAverageValue *int64 `json:\"averageValue,omitempty\" protobuf:\"bytes,2,opt,name=averageValue\"`\n}\n\n// MetricIdentifier mirrors staging/src/k8s.io/api/autoscaling/v2.MetricIdentifier.\ntype MetricIdentifier struct {\n\t// name is the name of the given metric.\n\tName string `json:\"name\" protobuf:\"bytes,1,name=name\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric.\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,2,name=selector\"`\n}\n\ntype InternalExternalMetricStatus struct {\n\tMetric  MetricIdentifier\n\tCurrent MetricValueStatus\n}\n\nfunc FromV1ExternalMetricStatus(in V1ExternalMetricStatus) InternalExternalMetricStatus {\n\treturn InternalExternalMetricStatus{\n\t\tCurrent: decide.From[MetricValueStatus](in),\n\t\tMetric:  decide.From[MetricIdentifier](in),\n\t}\n}",
			wantSubs: []string{"_ptr1 := in.CurrentValue", "Value: &_ptr", "AverageValue: in.CurrentAverageValue", "Name: in.MetricName", "Selector: in.MetricSelector"},
		},
		// 39. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:166 (Convert_autoscaling_ObjectMetricStatus_To_v1 (nested DescribedObject + Current))
		{
			id: 39, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:166",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L166",
			name:     "Convert_autoscaling_ObjectMetricStatus_To_v1 (nested DescribedObject + Current)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\ntype ObjectRef struct {\n\t// kind is the kind of the referent\n\tKind string `json:\"kind\" protobuf:\"bytes,1,opt,name=kind\"`\n\t// name is the name of the referent\n\tName string `json:\"name\" protobuf:\"bytes,2,opt,name=name\"`\n\t// apiVersion is the API version of the referent\n\tAPIVersion string `json:\"apiVersion,omitempty\" protobuf:\"bytes,3,opt,name=apiVersion\"`\n}\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\tSelector *Selector\n}\n\n// MetricValueStatus indicates the current value of a metric.\ntype MetricValueStatus struct {\n\t// Value is the current value of the metric (as a quantity).\n\tValue *int64\n\t// AverageValue is the current value of the average of the metric across all relevant pods (as a quantity).\n\tAverageValue *int64\n}\n\ntype InternalObjectMetricStatus struct {\n\t// DescribedObject is the described Kubernetes object.\n\tDescribedObject ObjectRef\n\t// Metric identifies the metric by name and selector.\n\tMetric MetricIdentifier\n\t// Current indicates the current value of the metric.\n\tCurrent MetricValueStatus\n}\n\ntype V1ObjectMetricStatus struct {\n\t// target is the described Kubernetes object.\n\tTarget ObjectRef `json:\"target\" protobuf:\"bytes,1,name=target\"`\n\t// metricName is the name of the metric in question.\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,2,name=metricName\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric.\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,4,name=selector\"`\n\t// currentValue is the current value of the metric (as a quantity).\n\tCurrentValue int64 `json:\"currentValue\" protobuf:\"bytes,3,name=currentValue\"`\n\t// averageValue is the current value of the average of the metric across all relevant pods (as a quantity)\n\tAverageValue *int64 `json:\"averageValue,omitempty\" protobuf:\"bytes,5,name=averageValue\"`\n}\n\nfunc ToV1ObjectMetricStatus(in InternalObjectMetricStatus) V1ObjectMetricStatus {\n\treturn V1ObjectMetricStatus{\n\t\tTarget:       decide.From[ObjectRef](in),\n\t\tMetricName:   decide.From[string](in),\n\t\tSelector:     decide.From[*Selector](in),\n\t\tCurrentValue: decide.From[int64](in),\n\t\tAverageValue: decide.From[*int64](in),\n\t}\n}",
			wantSubs: []string{"Target:       in.DescribedObject", "MetricName:   in.Metric.Name", "Selector:     in.Metric.Selector", "CurrentValue: *in.Current.Value", "AverageValue: in.Current.AverageValue"},
		},
		// 40. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:201 (Convert_autoscaling_PodsMetricStatus_To_v1 (Current.AverageValue deref))
		{
			id: 40, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:201",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L201",
			name:     "Convert_autoscaling_PodsMetricStatus_To_v1 (Current.AverageValue deref)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\tSelector *Selector\n}\n\n// MetricValueStatus indicates the current value of a metric.\ntype MetricValueStatus struct {\n\t// AverageValue is the current value of the average of the metric across all relevant pods (as a quantity).\n\tAverageValue *int64\n}\n\ntype InternalPodsMetricStatus struct {\n\t// Metric identifies the metric by name and selector.\n\tMetric MetricIdentifier\n\t// Current indicates the current value of the metric.\n\tCurrent MetricValueStatus\n}\n\ntype V1PodsMetricStatus struct {\n\t// metricName is the name of the metric in question\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,3,name=selector\"`\n\t// currentAverageValue is the current value of the average of the metric across all relevant pods (as a quantity)\n\tCurrentAverageValue int64 `json:\"currentAverageValue\" protobuf:\"bytes,2,name=currentAverageValue\"`\n}\n\nfunc ToV1PodsMetricStatus(in InternalPodsMetricStatus) V1PodsMetricStatus {\n\treturn decide.From[V1PodsMetricStatus](in)\n}",
			wantSubs: []string{"MetricName: in.Metric.Name", "Selector: in.Metric.Selector", "CurrentAverageValue: *in.Current.AverageValue"},
		},
		// 41. kubernetes/kubernetes — pkg/apis/autoscaling/v1/conversion.go:210 (Convert_v1_PodsMetricStatus_To_autoscaling (addr AverageValue + Metric))
		{
			id: 41, repo: "kubernetes/kubernetes", source: "pkg/apis/autoscaling/v1/conversion.go:210",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/autoscaling/v1/conversion.go#L210",
			name:     "Convert_v1_PodsMetricStatus_To_autoscaling (addr AverageValue + Metric)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Selector struct{ Match string }\n\ntype V1PodsMetricStatus struct {\n\t// metricName is the name of the metric in question\n\tMetricName string `json:\"metricName\" protobuf:\"bytes,1,name=metricName\"`\n\t// selector is the string-encoded form of a standard kubernetes label selector for the given metric\n\tSelector *Selector `json:\"selector,omitempty\" protobuf:\"bytes,3,name=selector\"`\n\t// currentAverageValue is the current value of the average of the metric across all relevant pods (as a quantity)\n\tCurrentAverageValue int64 `json:\"currentAverageValue\" protobuf:\"bytes,2,name=currentAverageValue\"`\n}\n\n// MetricValueStatus indicates the current value of a metric.\ntype MetricValueStatus struct {\n\t// AverageValue is the current value of the average of the metric across all relevant pods (as a quantity).\n\tAverageValue *int64\n}\n\n// MetricIdentifier defines the name and optionally selector for a metric\ntype MetricIdentifier struct {\n\t// Name is the name of the given metric\n\tName string\n\t// Selector is the selector for the given metric\n\tSelector *Selector\n}\n\ntype InternalPodsMetricStatus struct {\n\t// Metric identifies the metric by name and selector.\n\tMetric MetricIdentifier\n\t// Current indicates the current value of the metric.\n\tCurrent MetricValueStatus\n}\n\nfunc FromV1PodsMetricStatus(in V1PodsMetricStatus) InternalPodsMetricStatus {\n\treturn InternalPodsMetricStatus{\n\t\tCurrent: decide.From[MetricValueStatus](in),\n\t\tMetric:  decide.From[MetricIdentifier](in),\n\t}\n}",
			wantSubs: []string{"AverageValue: &_ptr", "Name: in.MetricName", "Selector: in.Selector"},
		},
		// 42. goharbor/harbor — src/pkg/scan/postprocessors/report_converters.go:240 (toVulnerabilityRecord (CVEID/PackageVersion/Fix renames))
		{
			id: 42, repo: "goharbor/harbor", source: "src/pkg/scan/postprocessors/report_converters.go:240",
			url:      "https://github.com/goharbor/harbor/blob/main/src/pkg/scan/postprocessors/report_converters.go#L240",
			name:     "toVulnerabilityRecord (CVEID/PackageVersion/Fix renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// VulnerabilityItem represents one found vulnerability\ntype VulnerabilityItem struct {\n\t// The unique identifier of the vulnerability.\n\tID string `json:\"id\"`\n\t// Description of the vulnerability.\n\tDescription string `json:\"description\"`\n\t// An operating system or software dependency package containing the vulnerability.\n\tPackage string `json:\"package\"`\n\t// The version of the package containing the vulnerability.\n\tVersion string `json:\"version\"`\n\t// The version of the package containing the fix if available.\n\tFixVersion string `json:\"fix_version\"`\n\t// The status of the vulnerability.\n\tStatus string `json:\"status\"`\n}\n\ntype VulnerabilityRecord struct {\n\t// CVEID is the unique vulnerability identifier (e.g. CVE-2017-8283).\n\tCVEID          string `orm:\"column(cve_id)\"`\n\t// Description of the vulnerability.\n\tDescription    string `orm:\"column(description);null\"`\n\t// Package containing the vulnerability.\n\tPackage        string `orm:\"column(package)\"`\n\t// PackageVersion is the version of the affected package.\n\tPackageVersion string `orm:\"column(package_version)\"`\n\t// Fix is the version containing the fix if available.\n\tFix            string `orm:\"column(fixed_version);null\"`\n\t// Status of the vulnerability.\n\tStatus         string `orm:\"column(status)\"`\n}\n\nfunc toVulnerabilityRecord(item VulnerabilityItem) VulnerabilityRecord {\n\treturn decide.From[VulnerabilityRecord](item)\n}\n",
			wantSubs: []string{"CVEID: item.ID", "Description: item.Description", "Package: item.Package", "PackageVersion: item.Version", "Fix: item.FixVersion", "Status: item.Status"},
		},
		// 43. goharbor/harbor — src/pkg/scan/postprocessors/report_converters.go:283 (toVulnerabilityItem (reverse CVEID/PackageVersion/Fix renames))
		{
			id: 43, repo: "goharbor/harbor", source: "src/pkg/scan/postprocessors/report_converters.go:283",
			url:      "https://github.com/goharbor/harbor/blob/main/src/pkg/scan/postprocessors/report_converters.go#L283",
			name:     "toVulnerabilityItem (reverse CVEID/PackageVersion/Fix renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype VulnerabilityRecord struct {\n\t// CVEID is the unique vulnerability identifier (e.g. CVE-2017-8283).\n\tCVEID          string `orm:\"column(cve_id)\"`\n\t// Description of the vulnerability.\n\tDescription    string `orm:\"column(description);null\"`\n\t// Package containing the vulnerability.\n\tPackage        string `orm:\"column(package)\"`\n\t// PackageVersion is the version of the affected package.\n\tPackageVersion string `orm:\"column(package_version)\"`\n\t// Fix is the version containing the fix if available.\n\tFix            string `orm:\"column(fixed_version);null\"`\n\t// Status of the vulnerability.\n\tStatus         string `orm:\"column(status)\"`\n}\n\n// VulnerabilityItem represents one found vulnerability\ntype VulnerabilityItem struct {\n\t// The unique identifier of the vulnerability.\n\tID string `json:\"id\"`\n\t// Description of the vulnerability.\n\tDescription string `json:\"description\"`\n\t// An operating system or software dependency package containing the vulnerability.\n\tPackage string `json:\"package\"`\n\t// The version of the package containing the vulnerability.\n\tVersion string `json:\"version\"`\n\t// The version of the package containing the fix if available.\n\tFixVersion string `json:\"fix_version\"`\n\t// The status of the vulnerability.\n\tStatus string `json:\"status\"`\n}\n\nfunc toVulnerabilityItem(record VulnerabilityRecord) VulnerabilityItem {\n\treturn decide.From[VulnerabilityItem](record)\n}\n",
			wantSubs: []string{"ID: record.CVEID", "Description: record.Description", "Package: record.Package", "Version: record.PackageVersion", "FixVersion: record.Fix", "Status: record.Status"},
		},
		// 44. cilium/cilium — pkg/bgp/types/conversions.go:330 (toNeighborTimersV2 (BGP timer uint64 renames))
		{
			id: 44, repo: "cilium/cilium", source: "pkg/bgp/types/conversions.go:330",
			url:      "https://github.com/cilium/cilium/blob/main/pkg/bgp/types/conversions.go#L330",
			name:     "toNeighborTimersV2 (BGP timer uint64 renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype CiliumBGPTimers struct {\n\t// ConnectRetryTimeSeconds defines the initial value for the BGP ConnectRetryTimer (RFC 4271, Section 8).\n\t// If not specified, defaults to 120 seconds.\n\tConnectRetryTimeSeconds uint64 `json:\"connectRetryTimeSeconds,omitempty\"`\n\t// HoldTimeSeconds defines the initial value for the BGP HoldTimer (RFC 4271, Section 4.2).\n\t// If not specified, defaults to 90 seconds.\n\tHoldTimeSeconds uint64 `json:\"holdTimeSeconds,omitempty\"`\n\t// KeepaliveTimeSeconds defines the initial value for the BGP KeepaliveTimer (RFC 4271, Section 8).\n\t// If not specified, defaults to 30 seconds.\n\tKeepAliveTimeSeconds uint64 `json:\"keepAliveTimeSeconds,omitempty\"`\n}\n\ntype NeighborTimers struct {\n\t// ConnectRetry is the BGP ConnectRetryTimer value in seconds.\n\tConnectRetry uint64\n\t// HoldTime is the BGP HoldTimer value in seconds.\n\tHoldTime uint64\n\t// KeepaliveInterval is the BGP KeepaliveTimer interval in seconds.\n\tKeepaliveInterval uint64\n}\n\nfunc toNeighborTimersV2(apiTimers CiliumBGPTimers) NeighborTimers {\n\treturn decide.From[NeighborTimers](apiTimers)\n}\n",
			wantSubs: []string{"ConnectRetry: apiTimers.ConnectRetryTimeSeconds", "HoldTime: apiTimers.HoldTimeSeconds", "KeepaliveInterval: apiTimers.KeepAliveTimeSeconds"},
		},
		// 45. gogs/gogs — cmd/gogs/internal/api/v1/adapters.go:116 (toDeployKey (Key/Title from Content/Name))
		{
			id: 45, repo: "gogs/gogs", source: "cmd/gogs/internal/api/v1/adapters.go:116",
			url:      "https://github.com/gogs/gogs/blob/43bf2190ee540967c0564fddfd9ae8168a37d0c1/cmd/gogs/internal/api/v1/adapters.go#L116",
			name:     "toDeployKey (Key/Title from Content/Name)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\n// DeployKey represents deploy key information and its relation with repository.\ntype DeployKey struct {\n\tID      int64\n\tContent string    `json:\"-\" gorm:\"-\"` // SSH public key content (mapped to API Key)\n\tName    string    `gorm:\"size:255\"`   // Deploy key title in repository (mapped to API Title)\n\tCreated time.Time `json:\"-\" gorm:\"-\"`\n}\n\ntype RepositoryDeployKey struct {\n\tID      int64\n\tKey     string    // SSH public key content\n\tURL     string    // API URL for the deploy key\n\tTitle   string    // Deploy key name/title\n\tCreated time.Time\n}\n\nfunc toDeployKey(apiLink string, key DeployKey) RepositoryDeployKey {\n\treturn decide.From[RepositoryDeployKey](key, RepositoryDeployKey{\n\t\tURL: apiLink,\n\t})\n}\n",
			wantSubs: []string{"ID: key.ID", "Key: key.Content", "Title: key.Name", "URL: apiLink", "Created: key.Created"},
		},
		// 46. usememos/memos — server/api/user_service_access_tokens.go:37 (ListPersonalAccessTokens (slice timestamp renames))
		{
			id: 46, repo: "usememos/memos", source: "server/api/user_service_access_tokens.go:37",
			url:  "https://github.com/usememos/memos/blob/20bd5ea44d468a002331ece1389a3e77cad541e5/server/api/user_service_access_tokens.go#L37",
			name: "ListPersonalAccessTokens (slice timestamp renames)",
			src: `package p

import (
	"time"

	"gollm/decide"
)

type UserAccessToken struct {
	// Description of the user access token.
	Description string
	// ExpiresAt is the expiration time of the access token.
	ExpiresAt time.Time
	// CreatedAt is the creation time of the access token.
	CreatedAt time.Time
	// LastUsedAt is the time the access token was last used.
	LastUsedAt time.Time
}

type PersonalAccessToken struct {
	// Optional. The description of the token.
	Description string
	// Optional. The expiration time. Unset means the token never expires.
	ExpireTime time.Time
	// Output only. The creation time.
	CreateTime time.Time
	// Output only. The time the token was last used.
	LastUseTime time.Time
}

func convertTokens(tokens []UserAccessToken) []PersonalAccessToken {
	return decide.Slice[PersonalAccessToken](tokens)
}
`,
			wantSubs: []string{"Description: item.Description", "ExpireTime: item.ExpiresAt", "CreateTime: item.CreatedAt", "LastUseTime: item.LastUsedAt"},
		},
		// 47. mudler/LocalAI — core/http/endpoints/openresponses/durable.go:191 (rowFor (Background/Stream bool renames))
		{
			id: 47, repo: "mudler/LocalAI", source: "core/http/endpoints/openresponses/durable.go:191",
			url:      "https://github.com/mudler/LocalAI/blob/67aa2f31454af356e470d411fe5d56fa397aa1f5/core/http/endpoints/openresponses/durable.go#L191",
			name:     "rowFor (Background/Stream bool renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// StoredResponse contains a complete response with its input request and output items\ntype StoredResponse struct {\n\t// Owner is the identity (user ID) that created this response.\n\tOwner string\n\t// IsBackground indicates it was created with background=true.\n\tIsBackground bool\n\t// StreamEnabled indicates it was created with stream=true.\n\tStreamEnabled bool\n}\n\ntype responseRow struct {\n\tID         string `gorm:\"primaryKey;size:191\"`\n\tOwner      string `gorm:\"index;size:191\"`\n\tBackground bool   // Mirrors StoredResponse.IsBackground\n\tStream     bool   // Mirrors StoredResponse.StreamEnabled\n}\n\nfunc rowFor(id string, stored StoredResponse) responseRow {\n\treturn decide.From[responseRow](stored, responseRow{\n\t\tID: id,\n\t})\n}\n",
			wantSubs: []string{"ID: id", "Owner: stored.Owner", "Background: stored.IsBackground", "Stream: stored.StreamEnabled"},
		},
		// 48. mudler/LocalAI — core/http/endpoints/openresponses/durable.go:344 (rowToStored (reverse bool + OwnerReplica renames))
		{
			id: 48, repo: "mudler/LocalAI", source: "core/http/endpoints/openresponses/durable.go:344",
			url:      "https://github.com/mudler/LocalAI/blob/67aa2f31454af356e470d411fe5d56fa397aa1f5/core/http/endpoints/openresponses/durable.go#L344",
			name:     "rowToStored (reverse bool + OwnerReplica renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype responseRow struct {\n\tOwner          string `gorm:\"index;size:191\"`\n\tStream         bool   // Mirrors StoredResponse.StreamEnabled\n\tBackground     bool   // Mirrors StoredResponse.IsBackground\n\tOwnerInstance  string `gorm:\"size:191\"` // Names the replica owning the response (OwnerReplica)\n\tDroppedThrough int64\n}\n\n// StoredResponse contains a complete response with its input request and output items\ntype StoredResponse struct {\n\t// Owner is the identity (user ID) that created this response.\n\tOwner string\n\t// StreamEnabled indicates it was created with stream=true.\n\tStreamEnabled bool\n\t// IsBackground indicates it was created with background=true.\n\tIsBackground bool\n\t// Remote marks a read-only view materialised from another replica's replicated metadata.\n\tRemote bool\n\t// OwnerReplica names the replica that holds the live response.\n\tOwnerReplica   string\n\tdroppedThrough int64\n}\n\nfunc rowToStored(row responseRow) StoredResponse {\n\treturn decide.From[StoredResponse](row, StoredResponse{\n\t\tRemote: true,\n\t})\n}\n",
			wantSubs: []string{"Owner: row.Owner", "StreamEnabled: row.Stream", "IsBackground: row.Background", "OwnerReplica: row.OwnerInstance", "Remote: true"},
		},
		// 49. ai-openshell/console — backend/pkg/models/sdk_converters.go:825 (FromSDKServiceEndpoint (SandboxName/ServiceName renames))
		{
			id: 49, repo: "ai-openshell/console", source: "backend/pkg/models/sdk_converters.go:825",
			url:      "https://github.com/ai-openshell/console/blob/3c2e3283db3ffdfb8426eacbcc2820be5bf4898a/backend/pkg/models/sdk_converters.go#L825",
			name:     "FromSDKServiceEndpoint (SandboxName/ServiceName renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// SDKServiceEndpoint mirrors openshell.ServiceEndpoint passed into FromSDKServiceEndpoint.\ntype SDKServiceEndpoint struct {\n\tID         string // endpoint ID\n\tWorkspace  string // workspace that scopes the endpoint in a list spanning workspaces\n\tSandboxID  string // owning sandbox identifier\n\tSandbox    string // sandbox name (mapped to SandboxName in ServiceEndpoint)\n\tName       string // service name (empty for a sandbox's unnamed endpoint; mapped to ServiceName)\n\tTargetPort int    // target port exposed by the service\n\tDomain     string // domain flag/value\n\tURL        string // endpoint URL\n}\n\n// ServiceEndpoint mirrors backend/pkg/models/observability.go in ai-openshell/console.\ntype ServiceEndpoint struct {\n\tID          string `json:\"id,omitempty\"`\n\tWorkspace   string `json:\"workspace,omitempty\"`\n\tSandboxID   string `json:\"sandboxId,omitempty\"`\n\tSandboxName string `json:\"sandboxName\"`\n\tServiceName string `json:\"serviceName\"`\n\tTargetPort  int    `json:\"targetPort\"`\n\tDomain      string `json:\"domain\"`\n\tURL         string `json:\"url,omitempty\"`\n}\n\nfunc FromSDKServiceEndpoint(svc SDKServiceEndpoint) ServiceEndpoint {\n\treturn decide.From[ServiceEndpoint](svc)\n}\n",
			wantSubs: []string{"ID: svc.ID", "Workspace: svc.Workspace", "SandboxID: svc.SandboxID", "SandboxName: svc.Sandbox", "ServiceName: svc.Name", "TargetPort: svc.TargetPort", "Domain: svc.Domain", "URL: svc.URL"},
		},
		// 50. kubernetes/kubernetes — pkg/apis/extensions/v1beta1/conversion.go:175 (Convert_networking_IngressBackend_To_v1beta1_IngressBackend (flatten Service))
		{
			id: 50, repo: "kubernetes/kubernetes", source: "pkg/apis/extensions/v1beta1/conversion.go:175",
			url:      "https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/extensions/v1beta1/conversion.go#L175",
			name:     "Convert_networking_IngressBackend_To_v1beta1_IngressBackend (flatten Service)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ServiceBackendPort is the service port being referenced.\ntype IngressServicePort struct {\n\t// name is the name of the port on the Service.\n\t// This is a mutually exclusive setting with \"Number\".\n\tName string `json:\"name,omitempty\" protobuf:\"bytes,1,opt,name=name\"`\n\t// number is the numerical port number (e.g. 80) on the Service.\n\t// This is a mutually exclusive setting with \"Name\".\n\tNumber int32 `json:\"number,omitempty\" protobuf:\"varint,2,opt,name=number\"`\n}\n\n// IngressServiceBackend references a Kubernetes Service as a Backend.\ntype IngressServiceBackend struct {\n\t// name is the referenced service. The service must exist in\n\t// the same namespace as the Ingress object.\n\tName string `json:\"name\" protobuf:\"bytes,1,opt,name=name\"`\n\t// port of the referenced service. A port name or port number\n\t// is required for a IngressServiceBackend.\n\tPort IngressServicePort `json:\"port,omitempty\" protobuf:\"bytes,2,opt,name=port\"`\n}\n\ntype IngressBackend struct {\n\t// service references a service as a backend.\n\tService *IngressServiceBackend `json:\"service,omitempty\" protobuf:\"bytes,4,opt,name=service\"`\n}\n\ntype V1Beta1IngressBackend struct {\n\t// serviceName specifies the name of the referenced service.\n\tServiceName string `json:\"serviceName,omitempty\" protobuf:\"bytes,1,opt,name=serviceName\"`\n\t// PortName holds the string port name converted from in.Service.Port.Name.\n\tPortName string\n\t// servicePort specifies the port of the referenced service.\n\tServicePort int32 `json:\"servicePort,omitempty\" protobuf:\"bytes,2,opt,name=servicePort\"`\n}\n\nfunc ToV1Beta1IngressBackend(in IngressBackend) V1Beta1IngressBackend {\n\treturn decide.From[V1Beta1IngressBackend](in)\n}",
			wantSubs: []string{"ServiceName: in.Service.Name", "PortName: in.Service.Port.Name", "ServicePort: in.Service.Port.Number"},
		},
		// 51. go-gitea/gitea — services/convert/user.go:121 (User2UserSettings (KeepEmailPrivate/KeepActivityPrivate -> HideEmail/HideActivity))
		{
			id: 51, repo: "go-gitea/gitea", source: "services/convert/user.go:121",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/user.go#L121",
			name: "User2UserSettings (KeepEmailPrivate/KeepActivityPrivate -> HideEmail/HideActivity)",
			src: `package p

import "gollm/decide"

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

func User2UserSettings(u User) APIUserSettings { return decide.From[APIUserSettings](u) }`,
			wantSubs: []string{"FullName: u.FullName", "HideEmail: u.KeepEmailPrivate", "HideActivity: u.KeepActivityPrivate", "DiffViewStyle: u.DiffViewStyle"},
		},
		// 52. masterkeysrd/saturn — internal/transport/grpc/workflow/converters.go:307 (toProtoFlowStats (7d run counter renames))
		{
			id: 52, repo: "masterkeysrd/saturn", source: "internal/transport/grpc/workflow/converters.go:307",
			url:      "https://github.com/masterkeysrd/saturn/blob/18c59221014773a81da99748a01661c7759fa669/internal/transport/grpc/workflow/converters.go#L307",
			name:     "toProtoFlowStats (7d run counter renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype FlowStats struct {\n\tTotalRuns7d     int64  `json:\"total_runs_7d\"`\n\tCompletedRuns7d int64  `json:\"completed_runs_7d\"`\n\tFailedRuns7d    int64  `json:\"failed_runs_7d\"`\n\tFilteredRuns7d  int64  `json:\"filtered_runs_7d\"`\n\tLastRunStatus   string `json:\"last_run_status,omitempty\"`\n}\n\ntype FlowStatsProto struct {\n\t// Total number of runs in the last 7 days.\n\tTotalRuns_7D int64 `protobuf:\"varint,1,opt,name=total_runs_7d,json=totalRuns7d,proto3\" json:\"total_runs_7d,omitempty\"`\n\t// Completed runs in the last 7 days.\n\tCompletedRuns_7D int64 `protobuf:\"varint,2,opt,name=completed_runs_7d,json=completedRuns7d,proto3\" json:\"completed_runs_7d,omitempty\"`\n\t// Failed runs in the last 7 days.\n\tFailedRuns_7D int64 `protobuf:\"varint,3,opt,name=failed_runs_7d,json=failedRuns7d,proto3\" json:\"failed_runs_7d,omitempty\"`\n\t// Filtered runs in the last 7 days.\n\tFilteredRuns_7D int64 `protobuf:\"varint,4,opt,name=filtered_runs_7d,json=filteredRuns7d,proto3\" json:\"filtered_runs_7d,omitempty\"`\n\t// Status of the most recent run.\n\tLastRunStatus string `protobuf:\"bytes,6,opt,name=last_run_status,json=lastRunStatus,proto3,oneof\" json:\"last_run_status,omitempty\"`\n}\n\nfunc toProtoFlowStats(st FlowStats) FlowStatsProto {\n\treturn decide.From[FlowStatsProto](st)\n}",
			wantSubs: []string{"TotalRuns_7D: st.TotalRuns7d", "CompletedRuns_7D: st.CompletedRuns7d", "FailedRuns_7D: st.FailedRuns7d", "FilteredRuns_7D: st.FilteredRuns7d", "LastRunStatus: st.LastRunStatus"},
		},
		// 53. masterkeysrd/saturn — internal/transport/grpc/ai/converters.go:390 (toProtoAgent (agent stats 7d counter renames))
		{
			id: 53, repo: "masterkeysrd/saturn", source: "internal/transport/grpc/ai/converters.go:390",
			url:      "https://github.com/masterkeysrd/saturn/blob/18c59221014773a81da99748a01661c7759fa669/internal/transport/grpc/ai/converters.go#L390",
			name:     "toProtoAgent (agent stats 7d counter renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype AgentStats struct {\n\t// Total runs in the last 7 days (mapped to AgentStats.TotalRuns_7D).\n\tTotalRuns7d int64\n\t// Completed runs in the last 7 days (mapped to AgentStats.CompletedRuns_7D).\n\tCompletedRuns7d int64\n\t// Failed runs in the last 7 days (mapped to AgentStats.FailedRuns_7D).\n\tFailedRuns7d int64\n}\n\ntype AgentStatsProto struct {\n\t// Total runs in the last 7 days.\n\tTotalRuns_7D int64 `protobuf:\"varint,1,opt,name=total_runs_7d,json=totalRuns7d,proto3\" json:\"total_runs_7d,omitempty\"`\n\t// Completed runs in the last 7 days.\n\tCompletedRuns_7D int64 `protobuf:\"varint,2,opt,name=completed_runs_7d,json=completedRuns7d,proto3\" json:\"completed_runs_7d,omitempty\"`\n\t// Failed runs in the last 7 days.\n\tFailedRuns_7D int64 `protobuf:\"varint,3,opt,name=failed_runs_7d,json=failedRuns7d,proto3\" json:\"failed_runs_7d,omitempty\"`\n}\n\nfunc toProtoAgentStats(stats AgentStats) AgentStatsProto {\n\treturn decide.From[AgentStatsProto](stats)\n}",
			wantSubs: []string{"TotalRuns_7D: stats.TotalRuns7d", "CompletedRuns_7D: stats.CompletedRuns7d", "FailedRuns_7D: stats.FailedRuns7d"},
		},
		// 54. gogs/gogs — cmd/gogs/internal/api/v1/adapters.go:215 (toIssueMilestone (Title/Description/Num* renames))
		{
			id: 54, repo: "gogs/gogs", source: "cmd/gogs/internal/api/v1/adapters.go:215",
			url:      "https://github.com/gogs/gogs/blob/43bf2190ee540967c0564fddfd9ae8168a37d0c1/cmd/gogs/internal/api/v1/adapters.go#L215",
			name:     "toIssueMilestone (Title/Description/Num* renames)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype Milestone struct {\n\tID int64\n\t// Milestone title/name (mapped to IssueMilestone.Title).\n\tName            string\n\tContent         string `gorm:\"type:TEXT\"`\n\tNumOpenIssues   int    `json:\"-\" gorm:\"-\"`\n\t// Number of closed issues in this milestone (mapped to IssueMilestone.ClosedIssues).\n\tNumClosedIssues int\n}\n\ntype IssueMilestone struct {\n\tID           int64  `json:\"id\"`\n\tState        string `json:\"state\"`\n\tTitle        string `json:\"title\"`\n\tDescription  string `json:\"description\"`\n\tOpenIssues   int    `json:\"open_issues\"`\n\tClosedIssues int    `json:\"closed_issues\"`\n}\n\nfunc toIssueMilestone(m Milestone, state string) IssueMilestone {\n\treturn decide.From[IssueMilestone](m, IssueMilestone{\n\t\tState: state,\n\t})\n}",
			wantSubs: []string{"ID: m.ID", "State: state", "Title: m.Name", "Description: m.Content", "OpenIssues: m.NumOpenIssues", "ClosedIssues: m.NumClosedIssues"},
		},
		// 55. gogs/gogs — cmd/gogs/internal/api/v1/adapters.go:235 (toRelease (Target/Title/Note/IsDraft/IsPrerelease renames))
		{
			id: 55, repo: "gogs/gogs", source: "cmd/gogs/internal/api/v1/adapters.go:235",
			url:      "https://github.com/gogs/gogs/blob/43bf2190ee540967c0564fddfd9ae8168a37d0c1/cmd/gogs/internal/api/v1/adapters.go#L235",
			name:     "toRelease (Target/Title/Note/IsDraft/IsPrerelease renames)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\ntype Release struct {\n\tID      int64\n\tTagName string\n\t// Target git ref/commitish (mapped to RepositoryRelease.TargetCommitish).\n\tTarget string\n\t// Release title (mapped to RepositoryRelease.Name).\n\tTitle        string\n\tNote         string    `gorm:\"type:TEXT\"`\n\tIsDraft      bool      `gorm:\"not null;default:FALSE\"`\n\t// Whether this release is a prerelease (mapped to RepositoryRelease.Prerelease).\n\tIsPrerelease bool\n\tCreated      time.Time `json:\"-\" gorm:\"-\"`\n}\n\ntype RepositoryRelease struct {\n\tID              int64     `json:\"id\"`\n\tTagName         string    `json:\"tag_name\"`\n\tTargetCommitish string    `json:\"target_commitish\"`\n\tName            string    `json:\"name\"`\n\tBody            string    `json:\"body\"`\n\tDraft           bool      `json:\"draft\"`\n\tPrerelease      bool      `json:\"prerelease\"`\n\tCreated         time.Time `json:\"created_at\"`\n}\n\nfunc toRelease(r Release) RepositoryRelease {\n\treturn decide.From[RepositoryRelease](r)\n}",
			wantSubs: []string{"ID: r.ID", "TagName: r.TagName", "TargetCommitish: r.Target", "Name: r.Title", "Body: r.Note", "Draft: r.IsDraft", "Prerelease: r.IsPrerelease", "Created: r.Created"},
		},
		// 56. gogs/gogs — cmd/gogs/internal/api/v1/adapters.go:274 (toRepositoryWithoutParent (Is*/Num* bool+int renames))
		{
			id: 56, repo: "gogs/gogs", source: "cmd/gogs/internal/api/v1/adapters.go:274",
			url:      "https://github.com/gogs/gogs/blob/43bf2190ee540967c0564fddfd9ae8168a37d0c1/cmd/gogs/internal/api/v1/adapters.go#L274",
			name:     "toRepositoryWithoutParent (Is*/Num* bool+int renames)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\ntype Repository struct {\n\tID          int64  `gorm:\"primaryKey\"`\n\tName        string `gorm:\"index:IDX_repository_name;not null\"`\n\tDescription string `gorm:\"type:VARCHAR(512)\"`\n\t// Whether the repository is private (mapped to Private).\n\tIsPrivate bool\n\t// Whether the repository is a fork (mapped to Fork).\n\tIsFork bool\n\t// Stored as \"is_bare\" and encoded as \"IsBare\" to stay compatible with\n\t// existing databases and backup archives.\n\tIsEmpty       bool `gorm:\"column:is_bare\" json:\"IsBare\"`\n\t// Whether the repository is a mirror (mapped to Mirror).\n\tIsMirror      bool\n\tSize          int64 `gorm:\"not null;default:0\"`\n\tWebsite       string\n\t// Number of stars on the repository (mapped to Stars).\n\tNumStars      int\n\t// Number of forks of the repository (mapped to Forks).\n\tNumForks      int\n\t// Number of watchers on the repository (mapped to Watchers).\n\tNumWatches    int\n\tNumOpenIssues int `gorm:\"-\" json:\"-\"`\n\tDefaultBranch string\n\tCreated       time.Time\n\tUpdated       time.Time\n}\n\ntype APIRepository struct {\n\tID            int64     `json:\"id\"`\n\tName          string    `json:\"name\"`\n\tDescription   string    `json:\"description\"`\n\tPrivate       bool      `json:\"private\"`\n\tFork          bool      `json:\"fork\"`\n\tEmpty         bool      `json:\"empty\"`\n\tMirror        bool      `json:\"mirror\"`\n\tSize          int64     `json:\"size\"`\n\tWebsite       string    `json:\"website\"`\n\tStars         int       `json:\"stars_count\"`\n\tForks         int       `json:\"forks_count\"`\n\tWatchers      int       `json:\"watchers_count\"`\n\tOpenIssues    int       `json:\"open_issues_count\"`\n\tDefaultBranch string    `json:\"default_branch\"`\n\tCreated       time.Time `json:\"created_at\"`\n\tUpdated       time.Time `json:\"updated_at\"`\n}\n\nfunc toRepositoryWithoutParent(repo Repository) APIRepository {\n\treturn decide.From[APIRepository](repo)\n}",
			wantSubs: []string{"ID: repo.ID", "Name: repo.Name", "Description: repo.Description", "Private: repo.IsPrivate", "Fork: repo.IsFork", "Empty: repo.IsEmpty", "Mirror: repo.IsMirror", "Size: repo.Size", "Stars: repo.NumStars", "Forks: repo.NumForks", "Watchers: repo.NumWatches", "OpenIssues: repo.NumOpenIssues"},
		},
		// 57. gogs/gogs — cmd/gogs/internal/api/v1/adapters.go:28 (toUserEmail (Verified/Primary from IsActivated/IsPrimary))
		{
			id: 57, repo: "gogs/gogs", source: "cmd/gogs/internal/api/v1/adapters.go:28",
			url:      "https://github.com/gogs/gogs/blob/43bf2190ee540967c0564fddfd9ae8168a37d0c1/cmd/gogs/internal/api/v1/adapters.go#L28",
			name:     "toUserEmail (Verified/Primary from IsActivated/IsPrimary)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype EmailAddress struct {\n\tEmail       string `gorm:\"uniqueIndex:email_address_user_email_unique;not null;size:254\"`\n\tIsActivated bool   `gorm:\"not null;default:FALSE\"`\n\tIsPrimary   bool   `gorm:\"-\" json:\"-\"`\n}\n\ntype UserEmail struct {\n\tEmail    string `json:\"email\"`\n\tVerified bool   `json:\"verified\"`\n\tPrimary  bool   `json:\"primary\"`\n}\n\nfunc toUserEmail(email EmailAddress) UserEmail {\n\treturn decide.From[UserEmail](email)\n}",
			wantSubs: []string{"Email: email.Email", "Verified: email.IsActivated", "Primary: email.IsPrimary"},
		},
		// 58. gogs/gogs — cmd/gogs/internal/api/v1/adapters.go:79 (toUserPublicKey (Key/Title from Content/Name))
		{
			id: 58, repo: "gogs/gogs", source: "cmd/gogs/internal/api/v1/adapters.go:79",
			url:      "https://github.com/gogs/gogs/blob/43bf2190ee540967c0564fddfd9ae8168a37d0c1/cmd/gogs/internal/api/v1/adapters.go#L79",
			name:     "toUserPublicKey (Key/Title from Content/Name)",
			src:      "package p\n\nimport (\n\t\"time\"\n\n\t\"gollm/decide\"\n)\n\ntype PublicKey struct {\n\tID      int64     `gorm:\"primaryKey\"`\n\tContent string    `gorm:\"type:TEXT;not null\"`\n\tName    string    `gorm:\"size:255;not null\"`\n\tCreated time.Time `json:\"-\" gorm:\"-\"`\n}\n\ntype UserPublicKey struct {\n\tID      int64     `json:\"id\"`\n\tKey     string    `json:\"key\"`\n\tURL     string    `json:\"url,omitempty\"`\n\tTitle   string    `json:\"title,omitempty\"`\n\tCreated time.Time `json:\"created_at\"`\n}\n\nfunc toUserPublicKey(apiLink string, key PublicKey) UserPublicKey {\n\treturn decide.From[UserPublicKey](key, UserPublicKey{\n\t\tURL: apiLink,\n\t})\n}",
			wantSubs: []string{"ID: key.ID", "Key: key.Content", "Title: key.Name", "URL: apiLink", "Created: key.Created"},
		},
		// 59. argoproj/argo-cd — applicationset/services/pull_request/gitea.go:78 (GiteaService.List (slice PR Branch/TargetBranch/Author renames))
		{
			id: 59, repo: "argoproj/argo-cd", source: "applicationset/services/pull_request/gitea.go:78",
			url:  "https://github.com/argoproj/argo-cd/blob/13a3f2fac0e3eb72f53ef391bb396a64b277f671/applicationset/services/pull_request/gitea.go#L78",
			name: "GiteaService.List (slice PR Branch/TargetBranch/Author renames)",
			src: `package p

import "gollm/decide"

type GiteaPR struct {
	// Gitea pull request index number (mapped to PullRequest.Number).
	Index int64
	// Pull request title.
	Title string
	// Head branch ref (mapped to PullRequest.Branch).
	HeadRef string
	// Base branch ref (mapped to PullRequest.TargetBranch).
	BaseRef string
	// Head commit SHA (mapped to PullRequest.HeadSHA).
	HeadSHA string
	// Username of the pull request poster (mapped to PullRequest.Author).
	PosterName string
}

type PullRequest struct {
	// Number is a number that will be the ID of the pull request.
	Number int64
	// Title of the pull request.
	Title string
	// Branch is the name of the branch from which the pull request originated.
	Branch string
	// TargetBranch is the name of the target branch of the pull request.
	TargetBranch string
	// HeadSHA is the SHA of the HEAD from which the pull request originated.
	HeadSHA string
	// Author is the author of the pull request.
	Author string
}

func convertGiteaPRs(prs []GiteaPR) []PullRequest {
	return decide.Slice[PullRequest](prs)
}`,
			wantSubs: []string{"Number: item.Index", "Title: item.Title", "Branch: item.HeadRef", "TargetBranch: item.BaseRef", "HeadSHA: item.HeadSHA", "Author: item.PosterName"},
		},
		// 60. zitadel/zitadel — internal/api/grpc/user/v2/convert/human.go:25 (humanToPb (HumanProfile renamed name fields))
		{
			id: 60, repo: "zitadel/zitadel", source: "internal/api/grpc/user/v2/convert/human.go:25",
			url:      "https://github.com/zitadel/zitadel/blob/main/internal/api/grpc/user/v2/convert/human.go#L25",
			name:     "humanToPb (HumanProfile renamed name fields)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype QueryHuman struct {\n\tFirstName         string `json:\"first_name,omitempty\"`\n\tLastName          string `json:\"last_name,omitempty\"`\n\tNickName          string `json:\"nick_name,omitempty\"`\n\tDisplayName       string `json:\"display_name,omitempty\"`\n\tPreferredLanguage string `json:\"preferred_language,omitempty\"`\n\tAvatarKey         string `json:\"avatar_key,omitempty\"`\n}\n\ntype HumanProfile struct {\n\t// The given name is the first name of the user.\n\tGivenName string\n\t// The family name is the last name of the user.\n\tFamilyName  string\n\tNickName    string\n\tDisplayName string\n}\n\nfunc ConvertHumanProfile(userQ QueryHuman) HumanProfile {\n\treturn decide.From[HumanProfile](userQ)\n}",
			wantSubs: []string{"GivenName: userQ.FirstName", "FamilyName: userQ.LastName", "NickName: userQ.NickName", "DisplayName: userQ.DisplayName"},
		},
		// 61. zitadel/zitadel — internal/api/grpc/application/v2/convert/oidc_app.go:205 (appOIDCConfigToPb (OIDC boolean flags renamed))
		{
			id: 61, repo: "zitadel/zitadel", source: "internal/api/grpc/application/v2/convert/oidc_app.go:205",
			url:  "https://github.com/zitadel/zitadel/blob/main/internal/api/grpc/application/v2/convert/oidc_app.go#L205",
			name: "appOIDCConfigToPb (OIDC boolean flags renamed)",
			src: `package p

import "gollm/decide"

type QueryOIDCApp struct {
	// OAuth2/OIDC client ID (mapped to OIDCConfiguration.ClientId).
	ClientID string
	// Development mode flag (mapped to OIDCConfiguration.DevelopmentMode).
	IsDevMode bool
	// Include roles in access token (mapped to OIDCConfiguration.AccessTokenRoleAssertion).
	AssertAccessTokenRole bool
	// Include roles in ID token (mapped to OIDCConfiguration.IdTokenRoleAssertion).
	AssertIDTokenRole bool
	// Include userinfo in ID token (mapped to OIDCConfiguration.IdTokenUserinfoAssertion).
	AssertIDTokenUserinfo bool
	// Skip native app success page (mapped to OIDCConfiguration.SkipNativeAppSuccessPage).
	SkipNativeAppSuccessPage bool
	// OIDC back-channel logout URI (mapped to OIDCConfiguration.BackChannelLogoutUri).
	BackChannelLogoutURI string
}

type OIDCConfiguration struct {
	// The unique OAuth2/OIDC client_id used for authentication of the application.
	ClientId string
	// OIDC non-compliant and potentially insecure settings, such as HTTP redirect URIs.
	DevelopmentMode bool
	// Ensure that the access token is a JWT token and contains user roles.
	AccessTokenRoleAssertion bool
	// Ensure that roles are asserted in the ID token.
	IdTokenRoleAssertion bool
	// Assert userinfo claims in the ID token.
	IdTokenUserinfoAssertion bool
	// For native apps, skip the success page and open the application directly.
	SkipNativeAppSuccessPage bool
	// BackChannelLogoutURI notifies the application about terminated sessions.
	BackChannelLogoutUri string
}

func ConvertOIDCConfig(oidcApp QueryOIDCApp) OIDCConfiguration {
	return decide.From[OIDCConfiguration](oidcApp)
}`,
			wantSubs: []string{"ClientId: oidcApp.ClientID", "BackChannelLogoutUri: oidcApp.BackChannelLogoutURI", "DevelopmentMode: oidcApp.IsDevMode", "AccessTokenRoleAssertion: oidcApp.AssertAccessTokenRole", "IdTokenRoleAssertion: oidcApp.AssertIDTokenRole", "IdTokenUserinfoAssertion: oidcApp.AssertIDTokenUserinfo", "SkipNativeAppSuccessPage: oidcApp.SkipNativeAppSuccessPage"},
		},
		// 62. go-gitea/gitea — services/convert/project.go:199 (ToProjectWorkflow (WorkflowEvent/WorkflowFilters/Actions -> API))
		{
			id: 62, repo: "go-gitea/gitea", source: "services/convert/project.go:199",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/project.go#L199",
			name: "ToProjectWorkflow (WorkflowEvent/WorkflowFilters/Actions -> API)",
			src: `package p

import "gollm/decide"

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

func ToProjectWorkflow(wf ProjectWorkflow) APIProjectWorkflow {
	return decide.From[APIProjectWorkflow](wf)
}`,
			wantSubs: []string{"ID: wf.ID", "Event: wf.WorkflowEvent", "Enabled: wf.Enabled", "Filters: wf.WorkflowFilters", "Actions: wf.WorkflowActions", "Created: wf.CreatedUnix", "Updated: wf.UpdatedUnix"},
		},
		// 63. zitadel/zitadel — internal/api/grpc/application/v2/convert/convert.go:262 (ApplicationKeysToPb (slice with renamed IDs & dates))
		{
			id: 63, repo: "zitadel/zitadel", source: "internal/api/grpc/application/v2/convert/convert.go:262",
			url:  "https://github.com/zitadel/zitadel/blob/main/internal/api/grpc/application/v2/convert/convert.go#L262",
			name: "ApplicationKeysToPb (slice with renamed IDs & dates)",
			src: `package p

import (
	"gollm/decide"
	"time"
)

type AuthNKey struct {
	// Unique identifier of the key (mapped to ApplicationKey.KeyId).
	ID string
	// Application identifier (mapped to ApplicationKey.ApplicationId).
	ApplicationID string
	// Project aggregate identifier (mapped to ApplicationKey.ProjectId).
	AggregateID string
	// Organization resource owner identifier (mapped to ApplicationKey.OrganizationId).
	ResourceOwner string
	// Key creation timestamp.
	CreationDate time.Time
	// Key expiration timestamp (mapped to ApplicationKey.ExpirationDate).
	Expiration time.Time
}

type ApplicationKey struct {
	// The unique identifier of the application key.
	KeyId string
	// The identifier of the application this key belongs to.
	ApplicationId string
	// The identifier of the project this application belongs to.
	ProjectId string
	// The identifier of the organization this application belongs to.
	OrganizationId string
	// The timestamp of the key creation.
	CreationDate time.Time
	// The timestamp the key expires.
	ExpirationDate time.Time
}

func ApplicationKeysToPb(keys []AuthNKey) []ApplicationKey {
	return decide.Slice[ApplicationKey](keys)
}`,
			wantSubs: []string{"KeyId: item.ID", "ProjectId: item.AggregateID", "OrganizationId: item.ResourceOwner", "ApplicationId: item.ApplicationID", "ExpirationDate: item.Expiration"},
		},
		// 64. zitadel/zitadel — backend/v3/api/instance/v2/convert/instance.go:27 (DomainInstanceModelToGRPCBetaResponse (renamed timestamps))
		{
			id: 64, repo: "zitadel/zitadel", source: "backend/v3/api/instance/v2/convert/instance.go:27",
			url:      "https://github.com/zitadel/zitadel/blob/main/backend/v3/api/instance/v2/convert/instance.go#L27",
			name:     "DomainInstanceModelToGRPCBetaResponse (renamed timestamps)",
			src:      "package p\n\nimport (\n\t\"gollm/decide\"\n\t\"time\"\n)\n\ntype DomainInstance struct {\n\tID        string    `json:\"id,omitempty\" db:\"id\"`\n\tName      string    `json:\"name,omitempty\" db:\"name\"`\n\tCreatedAt time.Time `json:\"createdAt\" db:\"created_at\"`\n\tUpdatedAt time.Time `json:\"updatedAt\" db:\"updated_at\"`\n}\n\ntype InstanceResp struct {\n\tId   string\n\tName string\n\t// creation_date is the timestamp when the instance was created.\n\tCreationDate time.Time\n\t// change_date is the timestamp when the object was changed.\n\tChangeDate time.Time\n}\n\nfunc ToInstanceResp(inst DomainInstance) InstanceResp {\n\treturn decide.From[InstanceResp](inst)\n}",
			wantSubs: []string{"Id: inst.ID", "Name: inst.Name", "CreationDate: inst.CreatedAt", "ChangeDate: inst.UpdatedAt"},
		},
		// 65. zitadel/zitadel — backend/v3/api/session/v2/convert/session_list.go:107 (DomainSessionToGRPCResponse (3 renamed timestamps))
		{
			id: 65, repo: "zitadel/zitadel", source: "backend/v3/api/session/v2/convert/session_list.go:107",
			url:      "https://github.com/zitadel/zitadel/blob/main/backend/v3/api/session/v2/convert/session_list.go#L107",
			name:     "DomainSessionToGRPCResponse (3 renamed timestamps)",
			src:      "package p\n\nimport (\n\t\"gollm/decide\"\n\t\"time\"\n)\n\ntype DomainSession struct {\n\tID         string    `json:\"id,omitempty\" db:\"id\"`\n\tCreatedAt  time.Time `json:\"createdAt,omitzero\" db:\"created_at\"`\n\tUpdatedAt  time.Time `json:\"updatedAt,omitzero\" db:\"updated_at\"`\n\tExpiration time.Time `json:\"expiration,omitzero\" db:\"expiration\"`\n}\n\ntype SessionResp struct {\n\t// Unique identifier of the session.\n\tId string\n\t// The timestamp the session was created.\n\tCreationDate time.Time\n\t// The timestamp the session was last updated.\n\tChangeDate time.Time\n\t// The timestamp the session expires.\n\tExpirationDate time.Time\n}\n\nfunc ToSessionResp(session DomainSession) SessionResp {\n\treturn decide.From[SessionResp](session)\n}",
			wantSubs: []string{"Id: session.ID", "CreationDate: session.CreatedAt", "ChangeDate: session.UpdatedAt", "ExpirationDate: session.Expiration"},
		},
		// 66. zitadel/zitadel — backend/v3/api/org/v2/convert/org.go:146 (domainOrganizationModelToGRPCBetaResponse (org timestamps))
		{
			id: 66, repo: "zitadel/zitadel", source: "backend/v3/api/org/v2/convert/org.go:146",
			url:      "https://github.com/zitadel/zitadel/blob/main/backend/v3/api/org/v2/convert/org.go#L146",
			name:     "domainOrganizationModelToGRPCBetaResponse (org timestamps)",
			src:      "package p\n\nimport (\n\t\"gollm/decide\"\n\t\"time\"\n)\n\ntype DomainOrg struct {\n\tID        string    `json:\"id,omitempty\" db:\"id\"`\n\tName      string    `json:\"name,omitempty\" db:\"name\"`\n\tCreatedAt time.Time `json:\"createdAt,omitzero\" db:\"created_at\"`\n\tUpdatedAt time.Time `json:\"updatedAt,omitzero\" db:\"updated_at\"`\n}\n\ntype OrgBetaResp struct {\n\t// Unique identifier of the organization.\n\tId   string\n\tName string\n\t// The timestamp of the organization was created.\n\tCreationDate time.Time\n\t// The timestamp when the organization was last changed.\n\tChangedDate time.Time\n}\n\nfunc ToOrgBetaResp(org DomainOrg) OrgBetaResp {\n\treturn decide.From[OrgBetaResp](org)\n}",
			wantSubs: []string{"Id: org.ID", "Name: org.Name", "CreationDate: org.CreatedAt", "ChangedDate: org.UpdatedAt"},
		},
		// 67. go-gitea/gitea — services/convert/issue.go:299 (ToAPIMilestone (Milestone State<-Closed + Counters))
		{
			id: 67, repo: "go-gitea/gitea", source: "services/convert/issue.go:299",
			url:      "https://github.com/go-gitea/gitea/blob/main/services/convert/issue.go#L299",
			name:     "ToAPIMilestone (Milestone State<-Closed + Counters)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// Milestone mirrors models/issues.Milestone in go-gitea/gitea.\ntype Milestone struct {\n\tID         int64  `xorm:\"pk autoincr\"`\n\tName       string // milestone title\n\tContent    string `xorm:\"TEXT\"` // milestone description text\n\tNumOpen    int    `xorm:\"-\"`    // number of open issues in this milestone\n\tNumClosed  int    // number of closed issues in this milestone\n\tClosedDate string // timestamp when milestone was closed\n}\n\n// APIMilestone mirrors modules/structs.Milestone in go-gitea/gitea.\ntype APIMilestone struct {\n\t// ID is the unique identifier for the milestone\n\tID int64 `json:\"id\"`\n\t// Title is the title of the milestone\n\tTitle string `json:\"title\"`\n\t// Description provides details about the milestone\n\tDescription string `json:\"description\"`\n\t// OpenIssues is the number of open issues in this milestone\n\tOpenIssues int `json:\"open_issues\"`\n\t// ClosedIssues is the number of closed issues in this milestone\n\tClosedIssues int `json:\"closed_issues\"`\n\t// Closed timestamp when milestone was closed\n\tClosed string `json:\"closed_at\"`\n\t// State indicates if the milestone is open or closed\n\tState string `json:\"state\"`\n}\n\nfunc ToAPIMilestone(m Milestone) APIMilestone {\n\treturn decide.From[APIMilestone](m, APIMilestone{\n\t\tState: \"open\",\n\t})\n}",
			wantSubs: []string{"ID: m.ID", "Title: m.Name", "Description: m.Content", "OpenIssues: m.NumOpen", "ClosedIssues: m.NumClosed", "Closed: m.ClosedDate", "State: \"open\""},
		},
		// 68. zitadel/zitadel — backend/v3/api/instance/v2/convert/domain.go:16 (DomainInstanceDomainListModelToGRPCBetaResponse (bool flags))
		{
			id: 68, repo: "zitadel/zitadel", source: "backend/v3/api/instance/v2/convert/domain.go:16",
			url:      "https://github.com/zitadel/zitadel/blob/main/backend/v3/api/instance/v2/convert/domain.go#L16",
			name:     "DomainInstanceDomainListModelToGRPCBetaResponse (bool flags)",
			src:      "package p\n\nimport (\n\t\"gollm/decide\"\n\t\"time\"\n)\n\n// InstanceDomain mirrors backend/v3/domain.InstanceDomain in zitadel/zitadel.\ntype InstanceDomain struct {\n\tInstanceID string    `json:\"instanceId,omitempty\" db:\"instance_id\"`\n\tCreatedAt  time.Time `json:\"createdAt,omitzero\" db:\"created_at\"`\n\tDomain     string    `json:\"domain,omitempty\" db:\"domain\"`\n\t// IsPrimary indicates if the domain is the primary domain of the instance.\n\tIsPrimary bool `json:\"isPrimary,omitempty\" db:\"is_primary\"`\n\t// IsGenerated indicates if the domain is a generated domain.\n\tIsGenerated bool `json:\"isGenerated,omitempty\" db:\"is_generated\"`\n}\n\ntype DomainResp struct {\n\tInstanceId   string\n\tCreationDate time.Time\n\tDomain       string\n\tPrimary      bool\n\tGenerated    bool\n}\n\nfunc ToDomainList(dms []InstanceDomain) []DomainResp {\n\treturn decide.Slice[DomainResp](dms)\n}",
			wantSubs: []string{"InstanceId: item.InstanceID", "CreationDate: item.CreatedAt", "Primary: item.IsPrimary", "Generated: item.IsGenerated"},
		},
		// 69. zitadel/zitadel — backend/v3/api/session/v2/convert/session_list.go:130 (domainFactorsToGRPC (UserFactor renamed strings))
		{
			id: 69, repo: "zitadel/zitadel", source: "backend/v3/api/session/v2/convert/session_list.go:130",
			url:      "https://github.com/zitadel/zitadel/blob/main/backend/v3/api/session/v2/convert/session_list.go#L130",
			name:     "domainFactorsToGRPC (UserFactor renamed strings)",
			src:      "package p\n\nimport (\n\t\"gollm/decide\"\n\t\"time\"\n)\n\ntype SessionUser struct {\n\tUserID                 string    `json:\"userId,omitempty\" db:\"user_id\"`\n\t// Preferred login name of the verified user (mapped to UserFactor.LoginName).\n\tUserPreferredLoginName string\n\tUserOrganizationID     string    `json:\"organizationId,omitempty\" db:\"organization_id\"`\n\tUserDisplayName        string    `json:\"display_name\" db:\"display_name\"`\n\tLastVerifiedAt         time.Time `json:\"lastVerifiedAt,omitzero\" db:\"last_verified_at\"`\n}\n\ntype UserFactor struct {\n\t// The unique identifier of the user that was verified.\n\tId string\n\t// The login name of the user that was verified.\n\tLoginName string\n\t// The id of the organization the user belongs to.\n\tOrganizationId string\n\t// The display name of the user that was verified.\n\tDisplayName string\n\t// The timestamp when the user was last verified.\n\tVerifiedAt time.Time\n}\n\nfunc ToUserFactor(s SessionUser) UserFactor {\n\treturn decide.From[UserFactor](s)\n}",
			wantSubs: []string{"Id: s.UserID", "LoginName: s.UserPreferredLoginName", "OrganizationId: s.UserOrganizationID", "DisplayName: s.UserDisplayName", "VerifiedAt: s.LastVerifiedAt"},
		},
		// 70. cockroachdb/cockroach — pkg/sql/bulksst/manifest_conversion.go:22 (SSTFileToManifest (Key/EndKey/RowSample byte slices))
		{
			id: 70, repo: "cockroachdb/cockroach", source: "pkg/sql/bulksst/manifest_conversion.go:22",
			url:      "https://github.com/cockroachdb/cockroach/blob/master/pkg/sql/bulksst/manifest_conversion.go#L22",
			name:     "SSTFileToManifest (Key/EndKey/RowSample byte slices)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// SSTFileInfo mirrors cockroach.sql.bulksst.SSTFileInfo in pkg/sql/bulksst/sst_info.proto.\ntype SSTFileInfo struct {\n\tURI       string `protobuf:\"bytes,1,req,name=uri\"`                        // SST file URI\n\tStartKey  []byte `protobuf:\"bytes,2,req,name=start_key,json=startKey\"`    // start key of the SST key range (mapped to Span.Key)\n\tEndKey    []byte `protobuf:\"bytes,3,req,name=end_key,json=endKey\"`        // end key of the SST key range (mapped to Span.EndKey)\n\tRowSample []byte `protobuf:\"bytes,5,opt,name=row_sample,json=rowSample\"`  // optional sample row key\n\tFileSize  int64  `protobuf:\"varint,4,req,name=file_size,json=fileSize\"`   // file size in bytes\n\tKeyCount  int64  `protobuf:\"varint,6,opt,name=key_count,json=keyCount\"`   // optional count of keys\n}\n\n// Span mirrors roachpb.Span in pkg/roachpb/data.proto.\ntype Span struct {\n\t// The start key of the key range.\n\tKey []byte\n\t// The end key of the key range.\n\tEndKey []byte\n}\n\ntype BulkSSTManifest struct {\n\tURI       string\n\tSpan      Span\n\tRowSample []byte\n\tFileSize  int64\n\tKeyCount  int64\n}\n\nfunc SSTFileToManifest(f SSTFileInfo) BulkSSTManifest {\n\treturn BulkSSTManifest{\n\t\tURI:       f.URI,\n\t\tSpan:      decide.From[Span](f),\n\t\tRowSample: f.RowSample,\n\t\tFileSize:  f.FileSize,\n\t\tKeyCount:  f.KeyCount,\n\t}\n}",
			wantSubs: []string{"Key: f.StartKey", "EndKey: f.EndKey"},
		},
		// 71. cockroachdb/cockroach — pkg/sql/bulksst/manifest_conversion.go:88 (ManifestsToSSTFiles (slice with nested Span keys))
		{
			id: 71, repo: "cockroachdb/cockroach", source: "pkg/sql/bulksst/manifest_conversion.go:88",
			url:  "https://github.com/cockroachdb/cockroach/blob/master/pkg/sql/bulksst/manifest_conversion.go#L88",
			name: "ManifestsToSSTFiles (slice with nested Span keys)",
			src: `package p

import "gollm/decide"

type Span struct {
	// The start key of the key range.
	Key []byte
	// The end key of the key range.
	EndKey []byte
}

// BulkSSTManifest describes an SST produced by bulk operations (backfill, import).
type BulkSSTManifest struct {
	// URI of the SST file.
	URI string
	// Key span covered by the SST file.
	Span Span
	// Sample row key from the SST file.
	RowSample []byte
	// Size of the SST file in bytes.
	FileSize int64
	// Number of keys in the SST file.
	KeyCount int64
}

type SSTFileInfo struct {
	// URI of the SST file.
	URI string
	// Start key of the SST file (from manifest.Span.Key).
	StartKey []byte
	// End key of the SST file (from manifest.Span.EndKey).
	EndKey []byte
	// Sample row key from the SST file.
	RowSample []byte
	// Size of the SST file in bytes.
	FileSize int64
	// Number of keys in the SST file.
	KeyCount int64
}

func ManifestsToSSTFiles(manifests []BulkSSTManifest) []SSTFileInfo {
	return decide.Slice[SSTFileInfo](manifests)
}`,
			wantSubs: []string{"StartKey: item.Span.Key", "EndKey: item.Span.EndKey", "RowSample: item.RowSample"},
		},
		// 72. go-gitea/gitea — services/convert/merge_queue.go:80 (ToMergeQueueEntry (GroupHeadSHA/GroupRef -> MergeGroupHead*))
		{
			id: 72, repo: "go-gitea/gitea", source: "services/convert/merge_queue.go:80",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/merge_queue.go#L80",
			name: "ToMergeQueueEntry (GroupHeadSHA/GroupRef -> MergeGroupHead*)",
			src: `package p

import "gollm/decide"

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
	return decide.From[APIMergeQueueEntry](e, APIMergeQueueEntry{
		Position: pos,
	})
}`,
			wantSubs: []string{"State: e.State", "BaseBranch: e.BaseBranch", "HeadSHA: e.HeadSHA", "MergeGroupHeadSHA: e.GroupHeadSHA", "MergeGroupHeadRef: e.GroupRef", "Position: pos"},
		},
		// 73. istio/istio — pilot/pkg/serviceregistry/serviceentry/conversion.go:147 (ServiceToServiceEntry (Meta from Service attributes))
		{
			id: 73, repo: "istio/istio", source: "pilot/pkg/serviceregistry/serviceentry/conversion.go:147",
			url:      "https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/serviceentry/conversion.go#L147",
			name:     "ServiceToServiceEntry (Meta from Service attributes)",
			src:      "package p\n\nimport (\n\t\"gollm/decide\"\n\t\"time\"\n)\n\n// ServiceAttributes mirrors pilot/pkg/model.ServiceAttributes in istio/istio.\ntype ServiceAttributes struct {\n\t// Name is \"destination.service.name\" attribute\n\tName string\n\t// Namespace is \"destination.service.namespace\" attribute\n\tNamespace string\n}\n\n// IstioService mirrors pilot/pkg/model.Service in istio/istio.\ntype IstioService struct {\n\t// Name of the service, e.g. \"catalog.mystore.com\"\n\tHostname string `json:\"hostname\"`\n\t// DefaultAddress specifies the default service IP of the load balancer.\n\tDefaultAddress  string `json:\"defaultAddress,omitempty\"`\n\tResourceVersion string\n\t// CreationTime records the time this service was created, if available.\n\tCreationTime time.Time `json:\"creationTime,omitempty\"`\n\t// Attributes contains additional attributes associated with the service\n\tAttributes ServiceAttributes\n}\n\ntype ConfigMeta struct {\n\tName              string\n\tNamespace         string\n\tResourceVersion   string\n\tCreationTimestamp time.Time\n}\n\nfunc ToConfigMeta(svc IstioService) ConfigMeta {\n\treturn decide.From[ConfigMeta](svc)\n}",
			wantSubs: []string{"Name: svc.Attributes.Name", "Namespace: svc.Attributes.Namespace", "CreationTimestamp: svc.CreationTime", "ResourceVersion: svc.ResourceVersion"},
		},
		// 74. go-gitea/gitea — services/convert/issue_comment.go:18 (ToAPIComment (Comment Content -> Body + Created/Updated))
		{
			id: 74, repo: "go-gitea/gitea", source: "services/convert/issue_comment.go:18",
			url:  "https://github.com/go-gitea/gitea/blob/main/services/convert/issue_comment.go#L18",
			name: "ToAPIComment (Comment Content -> Body + Created/Updated)",
			src: `package p

import "gollm/decide"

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

func ToAPIComment(c Comment) APIComment { return decide.From[APIComment](c) }`,
			wantSubs: []string{"ID: c.ID", "Body: c.Content", "Created: c.CreatedUnix", "Updated: c.UpdatedUnix"},
		},
		// 75. istio/istio — pilot/pkg/serviceregistry/kube/conversion.go:108 (ConvertService (ServiceAttributes labels & selectors))
		{
			id: 75, repo: "istio/istio", source: "pilot/pkg/serviceregistry/kube/conversion.go:108",
			url:      "https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/kube/conversion.go#L108",
			name:     "ConvertService (ServiceAttributes labels & selectors)",
			src:      "package p\n\nimport \"gollm/decide\"\n\ntype K8sServiceSpec struct {\n\t// selector routes service traffic to pods with label keys and values matching this selector.\n\tSelector map[string]string `json:\"selector,omitempty\" protobuf:\"bytes,2,rep,name=selector\"`\n}\n\ntype K8sService struct {\n\t// Name must be unique within a namespace.\n\tName string `json:\"name,omitempty\" protobuf:\"bytes,1,opt,name=name\"`\n\t// Namespace defines the space within which each name must be unique.\n\tNamespace string `json:\"namespace,omitempty\" protobuf:\"bytes,3,opt,name=namespace\"`\n\t// Map of string keys and values that can be used to organize and categorize objects.\n\tLabels map[string]string `json:\"labels,omitempty\" protobuf:\"bytes,11,rep,name=labels\"`\n\t// Annotations is an unstructured key value map stored with a resource.\n\tAnnotations map[string]string `json:\"annotations,omitempty\" protobuf:\"bytes,12,rep,name=annotations\"`\n\t// spec defines the behavior of a service.\n\tSpec K8sServiceSpec `json:\"spec,omitempty\" protobuf:\"bytes,2,opt,name=spec\"`\n}\n\ntype ServiceAttributes struct {\n\t// Name is \"destination.service.name\" attribute.\n\tName string\n\t// Namespace is \"destination.service.namespace\" attribute.\n\tNamespace string\n\t// Labels applied to the service.\n\tLabels map[string]string\n\t// LabelSelectors are the labels used by the service to select workloads.\n\tLabelSelectors map[string]string\n}\n\nfunc ToServiceAttrs(svc K8sService) ServiceAttributes {\n\treturn decide.From[ServiceAttributes](svc)\n}",
			wantSubs: []string{"Name: svc.Name", "Namespace: svc.Namespace", "Labels: svc.Labels", "LabelSelectors: svc.Spec.Selector"},
		},
		// 76. istio/istio — pilot/pkg/serviceregistry/serviceentry/conversion.go:515 (convertWorkloadEntryToWorkloadInstance (IstioEndpoint))
		{
			id: 76, repo: "istio/istio", source: "pilot/pkg/serviceregistry/serviceentry/conversion.go:515",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/serviceentry/conversion.go#L515",
			name: "convertWorkloadEntryToWorkloadInstance (IstioEndpoint)",
			src: `package p

import "gollm/decide"

type WorkloadInput struct {
	// Workload entry config name used as workload name.
	Name string
	// The locality associated with the endpoint.
	Locality string
	// Namespace of the workload entry.
	Namespace string
	// Service account associated with the workload.
	ServiceAccount string
	// Network enables Istio to group endpoints resident in the same L3 domain/network.
	Network string
	// The load balancing weight associated with the endpoint.
	Weight uint32
}

type IstioEndpoint struct {
	// Workload entry config name used as workload name.
	WorkloadName string
	// The locality label where the endpoint is present.
	LocalityLabel string
	// Namespace of the endpoint.
	Namespace string
	// ServiceAccount holds the associated service account.
	ServiceAccount string
	// Network holds the network where this endpoint is present.
	Network string
	// The load balancing weight associated with this endpoint.
	LbWeight uint32
}

func ToEndpoint(we WorkloadInput) IstioEndpoint {
	return decide.From[IstioEndpoint](we)
}`,
			wantSubs: []string{"WorkloadName: we.Name", "Namespace: we.Namespace", "ServiceAccount: we.ServiceAccount", "Network: we.Network", "LocalityLabel: we.Locality", "LbWeight: we.Weight"},
		},
		// 77. istio/istio — pilot/pkg/serviceregistry/serviceentry/conversion.go:54 (convertPort (ServicePort Number/TargetPort -> Port))
		{
			id: 77, repo: "istio/istio", source: "pilot/pkg/serviceregistry/serviceentry/conversion.go:54",
			url:      "https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/serviceentry/conversion.go#L54",
			name:     "convertPort (ServicePort Number/TargetPort -> Port)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ServicePort from istio/api networking/v1alpha3/service_entry.proto.\ntype ServicePort struct {\n\t// Label assigned to the port.\n\tName string `json:\"name,omitempty\"`\n\t// A valid non-negative integer port number.\n\tNumber int `json:\"number\"`\n\tNodePort int `json:\"nodePort,omitempty\"`\n\t// The port number on the endpoint where the traffic will be received. If unset, default to number.\n\tTargetPort int `json:\"targetPort,omitempty\"`\n\t// The protocol exposed on the port (HTTP|HTTPS|GRPC|HTTP2|MONGO|TCP|TLS).\n\tProtocol string `json:\"protocol,omitempty\"`\n}\n\n// ModelPort from istio/istio pilot/pkg/model/service.go (type Port).\ntype ModelPort struct {\n\t// Name ascribes a human readable name for the port object.\n\tName string `json:\"name,omitempty\"`\n\t// Port number where the service can be reached.\n\tPort int `json:\"port\"`\n\t// TargetPort is the declared target port number or name, or zero if unspecified.\n\tTargetPort int `json:\"targetPort,omitzero\"`\n\t// Protocol to be used for the port.\n\tProtocol string `json:\"protocol,omitempty\"`\n}\n\nfunc ConvertPort(p ServicePort) ModelPort {\n\treturn decide.From[ModelPort](p)\n}",
			wantSubs: []string{"Name: p.Name", "Port: p.Number", "TargetPort: p.TargetPort", "Protocol: p.Protocol"},
		},
		// 78. zitadel/zitadel — internal/api/grpc/application/v2/convert/convert.go:19 (AppToPb (renamed ApplicationId, ProjectId, dates))
		{
			id: 78, repo: "zitadel/zitadel", source: "internal/api/grpc/application/v2/convert/convert.go:19",
			url:  "https://github.com/zitadel/zitadel/blob/main/internal/api/grpc/application/v2/convert/convert.go#L19",
			name: "AppToPb (renamed ApplicationId, ProjectId, dates)",
			src: `package p

import (
	"gollm/decide"
	"time"
)

// QueryApp mirrors internal/query.App in zitadel/zitadel.
type QueryApp struct {
	// ID is the unique identifier of the application (mapped to ApplicationId).
	ID string
	// ProjectID represents the ID of the project the application belongs to.
	ProjectID string
	// Name is the display name of the application.
	Name string
	// CreationDate is the timestamp of the application creation.
	CreationDate time.Time
	// ChangeDate is the timestamp of the last update to the application.
	ChangeDate time.Time
}

// Application mirrors zitadel.application.v2.Application in proto/zitadel/application/v2/application.proto.
type Application struct {
	// The unique identifier of the application.
	ApplicationId string
	// The ProjectID represents the ID of the project the application belongs to.
	ProjectId string
	// The name of the application. This can be displayed to users.
	Name string
	// The timestamp of the application creation.
	CreationDate time.Time
	// The timestamp of the last update to the application.
	ChangeDate time.Time
}

func AppToPb(queryApp QueryApp) Application {
	return decide.From[Application](queryApp)
}`,
			wantSubs: []string{"ApplicationId: queryApp.ID", "ProjectId: queryApp.ProjectID", "Name: queryApp.Name"},
		},
		// 79. zitadel/zitadel — internal/api/grpc/application/v2/convert/oidc_app.go:20 (CreateOIDCAppRequestToDomain (DevMode & RoleAssertions))
		{
			id: 79, repo: "zitadel/zitadel", source: "internal/api/grpc/application/v2/convert/oidc_app.go:20",
			url:      "https://github.com/zitadel/zitadel/blob/main/internal/api/grpc/application/v2/convert/oidc_app.go#L20",
			name:     "CreateOIDCAppRequestToDomain (DevMode & RoleAssertions)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// CreateOIDCReq from zitadel/zitadel proto/zitadel/application/v2/application_service.proto.\ntype CreateOIDCReq struct {\n\t// DevelopmentMode allows the use of OIDC non-compliant and potentially insecure settings.\n\tDevelopmentMode bool `json:\"development_mode,omitempty\"`\n\t// If AccessTokenRoleAssertion is enabled, the roles of the user are added to the access token.\n\tAccessTokenRoleAssertion bool `json:\"access_token_role_assertion,omitempty\"`\n\t// If IDTokenRoleAssertion is enabled, the roles of the user are added to the id token.\n\tIdTokenRoleAssertion bool `json:\"id_token_role_assertion,omitempty\"`\n\t// Prevents leaking of personal information in the id token by asserting userinfo claims.\n\tIdTokenUserinfoAssertion bool `json:\"id_token_userinfo_assertion,omitempty\"`\n\t// SkipNativeAppSuccessPage skips the success page for native apps and opens the application directly.\n\tSkipNativeAppSuccessPage bool `json:\"skip_native_app_success_page,omitempty\"`\n\t// BackChannelLogoutURI notifies the application about terminated sessions per OIDC Back-Channel Logout.\n\tBackChannelLogoutUri string `json:\"back_channel_logout_uri,omitempty\"`\n}\n\n// DomainOIDCApp from zitadel/zitadel internal/domain/application_oidc.go (type OIDCApp).\ntype DomainOIDCApp struct {\n\tDevMode                  bool\n\tAccessTokenRoleAssertion bool\n\tIDTokenRoleAssertion     bool\n\tIDTokenUserinfoAssertion bool\n\tSkipNativeAppSuccessPage bool\n\tBackChannelLogoutURI     string\n}\n\nfunc ToDomainOIDCApp(req CreateOIDCReq) DomainOIDCApp {\n\treturn decide.From[DomainOIDCApp](req)\n}",
			wantSubs: []string{"DevMode: req.DevelopmentMode", "AccessTokenRoleAssertion: req.AccessTokenRoleAssertion", "IDTokenRoleAssertion: req.IdTokenRoleAssertion", "IDTokenUserinfoAssertion: req.IdTokenUserinfoAssertion", "BackChannelLogoutURI: req.BackChannelLogoutUri"},
		},
		// 80. istio/istio — pilot/pkg/config/kube/agentgateway/parentref.go:267 (FilteredReferences (slice projection RouteParentReference -> names))
		{
			id: 80, repo: "istio/istio", source: "pilot/pkg/config/kube/agentgateway/parentref.go:267",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/agentgateway/parentref.go#L267",
			name: "FilteredReferences (slice projection RouteParentReference -> names)",
			src: `package p

import "gollm/decide"

// RouteParentReference holds information about a route's parent reference.
type RouteParentReference struct {
	// InternalName refers to the internal name of the parent we can reference it by. For example "my-ns/my-gateway".
	InternalName string
	// DeniedReason, if present, indicates why the reference was not valid.
	DeniedReason string
}

func RefNames(parents []RouteParentReference) []string {
	names := decide.Slice[string](parents)
	return names
}`,
			wantSubs: []string{"make([]string, len(parents))", "item.InternalName"},
		},
		// 81. go-gitea/gitea — services/convert/pull_review.go:107 (ToPullReviewComment (renamed comment fields))
		{
			id: 81, repo: "go-gitea/gitea", source: "services/convert/pull_review.go:107",
			url:      "https://github.com/go-gitea/gitea/blob/main/services/convert/pull_review.go#L107",
			name:     "ToPullReviewComment (renamed comment fields)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ModelComment from go-gitea/gitea models/issues/comment.go (type Comment).\ntype ModelComment struct {\n\tID        int64  `xorm:\"pk autoincr\"`\n\tReviewID  int64  `xorm:\"INDEX\"`\n\tContent   string `xorm:\"LONGTEXT\"`\n\tTreePath  string `xorm:\"VARCHAR(4000)\"`\n\t// Reference issue in commit message.\n\tCommitSHA string `xorm:\"VARCHAR(64)\"`\n\tOldRef    string\n\t// Patch represents the lines of code cemented by this comment.\n\tPatch     string `xorm:\"-\"`\n}\n\n// APIPullReviewComment from go-gitea/gitea modules/structs/pull_review.go (type PullReviewComment).\ntype APIPullReviewComment struct {\n\tID           int64  `json:\"id\"`\n\tReviewID     int64  `json:\"pull_request_review_id\"`\n\tBody         string `json:\"body\"`\n\tPath         string `json:\"path\"`\n\tCommitID     string `json:\"commit_id\"`\n\tOrigCommitID string `json:\"original_commit_id\"`\n\tDiffHunk     string `json:\"diff_hunk\"`\n}\n\nfunc ToPullReviewComment(comment ModelComment) APIPullReviewComment {\n\treturn decide.From[APIPullReviewComment](comment)\n}\n",
			wantSubs: []string{"ID: comment.ID", "ReviewID: comment.ReviewID", "Body: comment.Content", "Path: comment.TreePath", "CommitID: comment.CommitSHA", "OrigCommitID: comment.OldRef", "DiffHunk: comment.Patch"},
		},
		// 82. go-gitea/gitea — services/convert/issue.go:55 (toIssue (renamed body/comments/time fields))
		{
			id: 82, repo: "go-gitea/gitea", source: "services/convert/issue.go:55",
			url:      "https://github.com/go-gitea/gitea/blob/main/services/convert/issue.go#L55",
			name:     "toIssue (renamed body/comments/time fields)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ModelIssue from go-gitea/gitea models/issues/issue.go (type Issue).\ntype ModelIssue struct {\n\t// Unique database ID of the issue.\n\tID             int64  `xorm:\"pk autoincr\"`\n\t// Index number of the issue in one repository.\n\tIndex          int64  `xorm:\"UNIQUE(repo_index)\"`\n\t// Issue title.\n\tTitle          string `xorm:\"name\"`\n\t// Issue markdown content/body text.\n\tContent        string `xorm:\"LONGTEXT\"`\n\t// Original author name for migrated issues.\n\tOriginalAuthor string\n\t// Associated branch or tag reference.\n\tRef            string\n\t// Whether the issue is locked for comments.\n\tIsLocked       bool   `xorm:\"NOT NULL DEFAULT false\"`\n\t// Number of comments on the issue.\n\tNumComments    int\n\t// Time estimate in seconds.\n\tTimeEstimate   int64  `xorm:\"NOT NULL DEFAULT 0\"`\n\t// Content version for optimistic locking.\n\tContentVersion int    `xorm:\"NOT NULL DEFAULT 0\"`\n}\n\n// APIIssue from go-gitea/gitea modules/structs/issue.go (type Issue).\ntype APIIssue struct {\n\tID             int64  `json:\"id\"`\n\tIndex          int64  `json:\"number\"`\n\tTitle          string `json:\"title\"`\n\tBody           string `json:\"body\"`\n\tRef            string `json:\"ref\"`\n\tIsLocked       bool   `json:\"is_locked\"`\n\tComments       int    `json:\"comments\"`\n\tTimeEstimate   int64  `json:\"time_estimate\"`\n\t// The version of the issue content for optimistic locking.\n\tContentVersion int    `json:\"content_version\"`\n}\n\nfunc toIssue(issue ModelIssue) APIIssue {\n\treturn decide.From[APIIssue](issue)\n}\n",
			wantSubs: []string{"ID: issue.ID", "Title: issue.Title", "Body: issue.Content", "Comments: issue.NumComments"},
		},
		// 83. go-gitea/gitea — services/convert/repository.go:202 (innerToRepo (renamed bool flags & counters))
		{
			id: 83, repo: "go-gitea/gitea", source: "services/convert/repository.go:202",
			url:      "https://github.com/go-gitea/gitea/blob/main/services/convert/repository.go#L202",
			name:     "innerToRepo (renamed bool flags & counters)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ModelRepo from go-gitea/gitea models/repo/repo.go (type Repository).\ntype ModelRepo struct {\n\tID            int64  `xorm:\"pk autoincr\"`\n\tName          string `xorm:\"INDEX NOT NULL\"`\n\tDescription   string `xorm:\"TEXT\"`\n\t// Whether the repository is private.\n\tIsPrivate     bool   `xorm:\"INDEX\"`\n\t// Whether the repository is a template repository.\n\tIsTemplate    bool   `xorm:\"INDEX NOT NULL DEFAULT false\"`\n\t// Whether the repository has no commits yet.\n\tIsEmpty       bool   `xorm:\"INDEX\"`\n\t// Whether the repository is archived (read-only).\n\tIsArchived    bool   `xorm:\"INDEX\"`\n\t// Whether the repository is a fork of another repository.\n\tIsFork        bool   `xorm:\"INDEX NOT NULL DEFAULT false\"`\n\t// Whether the repository is a mirror.\n\tIsMirror      bool   `xorm:\"INDEX\"`\n\t// Total number of stars on the repository.\n\tNumStars      int\n\t// Total number of forks of the repository.\n\tNumForks      int\n\t// Total number of watchers on the repository.\n\tNumWatches    int\n\t// Number of open issues.\n\tNumOpenIssues int    `xorm:\"-\"`\n\t// Number of open pull requests.\n\tNumOpenPulls  int    `xorm:\"-\"`\n\tDefaultBranch string\n}\n\n// APIRepo from go-gitea/gitea modules/structs/repo.go (type Repository).\ntype APIRepo struct {\n\tID            int64  `json:\"id\"`\n\tName          string `json:\"name\"`\n\tDescription   string `json:\"description\"`\n\tPrivate       bool   `json:\"private\"`\n\tTemplate      bool   `json:\"template\"`\n\tEmpty         bool   `json:\"empty\"`\n\tArchived      bool   `json:\"archived\"`\n\tFork          bool   `json:\"fork\"`\n\tMirror        bool   `json:\"mirror\"`\n\tStars         int    `json:\"stars_count\"`\n\tForks         int    `json:\"forks_count\"`\n\tWatchers      int    `json:\"watchers_count\"`\n\tOpenIssues    int    `json:\"open_issues_count\"`\n\tOpenPulls     int    `json:\"open_pr_counter\"`\n\tDefaultBranch string `json:\"default_branch\"`\n}\n\nfunc innerToRepo(repo ModelRepo) APIRepo {\n\treturn decide.From[APIRepo](repo)\n}\n",
			wantSubs: []string{"Private: repo.IsPrivate", "Template: repo.IsTemplate", "Empty: repo.IsEmpty", "Archived: repo.IsArchived", "Fork: repo.IsFork", "Mirror: repo.IsMirror", "Stars: repo.NumStars", "Forks: repo.NumForks", "Watchers: repo.NumWatches", "OpenIssues: repo.NumOpenIssues", "OpenPulls: repo.NumOpenPulls"},
		},
		// 84. grafana/grafana — pkg/services/dashboards/service/dashboard_service.go:1932 (folderNames map index (Folder -> map[string]FolderRes by UID))
		{
			id: 84, repo: "grafana/grafana", source: "pkg/services/dashboards/service/dashboard_service.go:1932",
			url:      "https://github.com/grafana/grafana/blob/main/pkg/services/dashboards/service/dashboard_service.go#L1932",
			name:     "folderNames map index (Folder -> map[string]FolderRes by UID)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// Folder represents a parent folder returned by SearchFolders in grafana/grafana.\ntype Folder struct {\n\t// Unique identifier used to key folderNames map.\n\tUID   string `xorm:\"uid\"`\n\t// Folder display title.\n\tTitle string\n\t// Numeric folder ID.\n\tID    int64  `xorm:\"pk autoincr 'id'\"`\n}\n\n// FolderRes from grafana/grafana pkg/services/dashboards/service/dashboard_service.go (type folderRes).\ntype FolderRes struct {\n\tTitle string\n\tID    int64\n}\n\nfunc IndexFolders(folders []Folder) map[string]FolderRes {\n\tfolderNames := decide.From[map[string]FolderRes](folders)\n\treturn folderNames\n}",
			wantSubs: []string{"make(map[string]FolderRes, len(folders))", "[item.UID] = FolderRes{", "Title: item.Title", "ID: item.ID"},
		},
		// 85. grafana/grafana — pkg/services/dashboards/models.go:445 (Dashboard struct field projection (Dashboard -> UIDs))
		{
			id: 85, repo: "grafana/grafana", source: "pkg/services/dashboards/models.go:445",
			url:      "https://github.com/grafana/grafana/blob/main/pkg/services/dashboards/models.go#L445",
			name:     "Dashboard struct field projection (Dashboard -> UIDs)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// Dashboard model from grafana/grafana pkg/services/dashboards/models.go.\ntype Dashboard struct {\n\t// Unique dashboard identifier (UID).\n\tUID   string `xorm:\"uid\"`\n\t// URL-friendly slug derived from the title.\n\tSlug  string\n\t// Display title of the dashboard.\n\tTitle string\n\t// Organization ID owning the dashboard.\n\tOrgID int64  `xorm:\"org_id\"`\n}\n\nfunc DashboardUIDs(ds []Dashboard) []string {\n\tuids := decide.Slice[string](ds)\n\treturn uids\n}",
			wantSubs: []string{"make([]string, len(ds))", "item.UID"},
		},
		// 86. grafana/grafana — pkg/api/user.go:131 (GetUserByLoginOrEmail (User -> UserProfileDTO))
		{
			id: 86, repo: "grafana/grafana", source: "pkg/api/user.go:131",
			url:      "https://github.com/grafana/grafana/blob/main/pkg/api/user.go#L131",
			name:     "GetUserByLoginOrEmail (User -> UserProfileDTO)",
			src:      "package p\n\nimport (\n\t\"gollm/decide\"\n\t\"time\"\n)\n\n// UserModel mirrors pkg/services/user.User in grafana/grafana.\ntype UserModel struct {\n\tID         int64  `xorm:\"pk autoincr 'id'\"`\n\tUID        string `json:\"uid\" xorm:\"uid\"`\n\tName       string\n\tEmail      string\n\tLogin      string\n\tTheme      string\n\tIsAdmin    bool\n\tIsDisabled bool\n\tOrgID      int64 `xorm:\"org_id\"`\n\tCreated    time.Time // creation timestamp (mapped to UserProfileDTO.CreatedAt)\n\tUpdated    time.Time // last update timestamp (mapped to UserProfileDTO.UpdatedAt)\n}\n\n// UserProfileDTO mirrors pkg/services/user.UserProfileDTO in grafana/grafana.\ntype UserProfileDTO struct {\n\tID             int64     `json:\"id\"`\n\tUID            string    `json:\"uid\"`\n\tName           string    `json:\"name\"`\n\tEmail          string    `json:\"email\"`\n\tLogin          string    `json:\"login\"`\n\tTheme          string    `json:\"theme\"`\n\tIsGrafanaAdmin bool      `json:\"isGrafanaAdmin\"`\n\tIsDisabled     bool      `json:\"isDisabled\"`\n\tOrgID          int64     `json:\"orgId,omitempty\"`\n\tCreatedAt      time.Time `json:\"createdAt\"`\n\tUpdatedAt      time.Time `json:\"updatedAt\"`\n}\n\nfunc toUserProfileDTO(usr UserModel) UserProfileDTO {\n\treturn decide.From[UserProfileDTO](usr)\n}\n",
			wantSubs: []string{"ID: usr.ID", "Email: usr.Email", "IsGrafanaAdmin: usr.IsAdmin", "CreatedAt: usr.Created", "UpdatedAt: usr.Updated"},
		},
		// 87. grafana/grafana — pkg/api/dashboard.go:821 (GetDashboardVersions (Dashboard -> ListDashboardVersionsQuery))
		{
			id: 87, repo: "grafana/grafana", source: "pkg/api/dashboard.go:821",
			url:      "https://github.com/grafana/grafana/blob/main/pkg/api/dashboard.go#L821",
			name:     "GetDashboardVersions (Dashboard -> ListDashboardVersionsQuery)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// Dashboard mirrors pkg/services/dashboards.Dashboard in grafana/grafana.\ntype Dashboard struct {\n\tID    int64  `xorm:\"pk autoincr 'id'\"` // dashboard numeric ID (mapped to DashboardID)\n\tOrgID int64  `xorm:\"org_id\"`           // owning organization ID\n\tUID   string `xorm:\"uid\"`              // dashboard UID (mapped to DashboardUID)\n\tSlug  string // URL slug derived from title\n\tTitle string // dashboard display title\n\t// Deprecated: use FolderUID instead\n\tFolderID int64 `xorm:\"folder_id\"`\n}\n\ntype ListDashboardVersionsQuery struct {\n\tOrgID        int64\n\tDashboardID  int64\n\tDashboardUID string\n\tLimit        int\n\tStart        int\n}\n\nfunc buildVersionsQuery(dash Dashboard, limit, start int) ListDashboardVersionsQuery {\n\treturn decide.From[ListDashboardVersionsQuery](dash, ListDashboardVersionsQuery{\n\t\tLimit: limit,\n\t\tStart: start,\n\t})\n}\n",
			wantSubs: []string{"OrgID: dash.OrgID", "DashboardID: dash.ID", "DashboardUID: dash.UID"},
		},
		// 88. prometheus/prometheus — storage/remote/codec.go:112 (ToQuery (SelectHints -> ReadHints proto))
		{
			id: 88, repo: "prometheus/prometheus", source: "storage/remote/codec.go:112",
			url:      "https://github.com/prometheus/prometheus/blob/main/storage/remote/codec.go#L112",
			name:     "ToQuery (SelectHints -> ReadHints proto)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// SelectHints specifies hints passed for data selections.\ntype SelectHints struct {\n\tStart    int64    // Start time in milliseconds for this select.\n\tEnd      int64    // End time in milliseconds for this select.\n\tStep     int64    // Query step size in milliseconds.\n\tRange    int64    // Range vector selector range in milliseconds.\n\tFunc     string   // String representation of surrounding function or aggregation.\n\tGrouping []string // List of label names used in aggregation.\n\tBy       bool     // Indicate whether it is without or by.\n}\n\n// ReadHints from prometheus/prometheus prompb/types.pb.go.\ntype ReadHints struct {\n\tStartMs  int64    `protobuf:\"varint,3,opt,name=start_ms,json=startMs,proto3\" json:\"start_ms,omitempty\"`\n\tEndMs    int64    `protobuf:\"varint,4,opt,name=end_ms,json=endMs,proto3\" json:\"end_ms,omitempty\"`\n\tStepMs   int64    `protobuf:\"varint,1,opt,name=step_ms,json=stepMs,proto3\" json:\"step_ms,omitempty\"`\n\tRangeMs  int64    `protobuf:\"varint,7,opt,name=range_ms,json=rangeMs,proto3\" json:\"range_ms,omitempty\"`\n\tFunc     string   `protobuf:\"bytes,2,opt,name=func,proto3\" json:\"func,omitempty\"`\n\tGrouping []string `protobuf:\"bytes,5,rep,name=grouping,proto3\" json:\"grouping,omitempty\"`\n\tBy       bool     `protobuf:\"varint,6,opt,name=by,proto3\" json:\"by,omitempty\"`\n}\n\nfunc toReadHints(hints SelectHints) ReadHints {\n\treturn decide.From[ReadHints](hints)\n}\n",
			wantSubs: []string{"StartMs: hints.Start", "EndMs: hints.End", "StepMs: hints.Step", "RangeMs: hints.Range", "Func: hints.Func"},
		},
		// 89. prometheus/prometheus — storage/remote/codec.go:273 (StreamChunkedReadResponses (chunk Meta -> prompb.Chunk))
		{
			id: 89, repo: "prometheus/prometheus", source: "storage/remote/codec.go:273",
			url:      "https://github.com/prometheus/prometheus/blob/main/storage/remote/codec.go#L273",
			name:     "StreamChunkedReadResponses (chunk Meta -> prompb.Chunk)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ChunkMeta from prometheus/prometheus tsdb/chunks/chunks.go (type Meta).\ntype ChunkMeta struct {\n\t// Ref holds a reference that can be used to retrieve chunk data.\n\tRef     uint64\n\t// Time range the data covers (start timestamp in ms).\n\tMinTime int64\n\t// Time range the data covers (end timestamp in ms). When MaxTime == math.MaxInt64 the chunk is still open.\n\tMaxTime int64\n\tCount   int64\n}\n\n// ProtoChunk from prometheus/prometheus prompb/types.pb.go (type Chunk).\ntype ProtoChunk struct {\n\tMinTimeMs int64 `protobuf:\"varint,1,opt,name=min_time_ms,json=minTimeMs,proto3\" json:\"min_time_ms,omitempty\"`\n\tMaxTimeMs int64 `protobuf:\"varint,2,opt,name=max_time_ms,json=maxTimeMs,proto3\" json:\"max_time_ms,omitempty\"`\n}\n\nfunc toProtoChunk(chk ChunkMeta) ProtoChunk {\n\treturn decide.From[ProtoChunk](chk)\n}\n",
			wantSubs: []string{"MinTimeMs: chk.MinTime", "MaxTimeMs: chk.MaxTime"},
		},
		// 90. istio/istio — pilot/pkg/config/kube/gateway/conversion.go:862 (extractParentReferenceInfo (parentRef -> routeParentReference))
		{
			id: 90, repo: "istio/istio", source: "pilot/pkg/config/kube/gateway/conversion.go:862",
			url:  "https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/gateway/conversion.go#L862",
			name: "extractParentReferenceInfo (parentRef -> routeParentReference)",
			src: `package p

import "gollm/decide"

// ParentRefInfo from istio/istio pilot/pkg/config/kube/gateway/conversion.go (type parentInfo).
type ParentRefInfo struct {
	// InternalName refers to the internal name we can reference it by. For example, "mesh" or "my-ns/my-gateway".
	InternalName string
	Namespace    string
	// OriginalHostname is the unprocessed form of Hostnames; how it appeared in users' config.
	OriginalHostname string
	// SectionName of the parent listener.
	SectionName string
	// Kind of the parent resource.
	Kind string
}

// RouteParentReference holds information about a route's parent reference.
type RouteParentReference struct {
	// InternalName refers to the internal name we can reference it by.
	InternalName string
	// InternalKind is the Group/Kind of the parent.
	InternalKind string
	// Hostname is the hostname match of the parent, if any.
	Hostname string
	// ParentSection is the section name of the parent listener.
	ParentSection string
}

func toRouteParentRef(pr ParentRefInfo) RouteParentReference {
	return decide.From[RouteParentReference](pr)
}
`,
			wantSubs: []string{"InternalName: pr.InternalName", "InternalKind: pr.Kind", "Hostname: pr.OriginalHostname", "ParentSection: pr.SectionName"},
		},
		// 91. syncthing/syncthing — lib/model/folder.go:683 (scanSubdirsChangedAndNew (folder -> scanner.Config))
		{
			id: 91, repo: "syncthing/syncthing", source: "lib/model/folder.go:683",
			url:      "https://github.com/syncthing/syncthing/blob/main/lib/model/folder.go#L683",
			name:     "scanSubdirsChangedAndNew (folder -> scanner.Config)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// Folder from syncthing/syncthing lib/config/folderconfiguration.go (type FolderConfiguration).\ntype Folder struct {\n\tID                    string `json:\"id\" xml:\"id,attr\" nodefault:\"true\"`\n\tLabel                 string `json:\"label\" xml:\"label,attr\" restart:\"false\"`\n\tPath                  string `json:\"path\" xml:\"path,attr\"`\n\tIgnorePerms           bool   `json:\"ignorePerms\" xml:\"ignorePerms,attr\"`\n\tAutoNormalize         bool   `json:\"autoNormalize\" xml:\"autoNormalize,attr\" default:\"true\"`\n\tScanProgressIntervalS int    `json:\"scanProgressIntervalS\" xml:\"scanProgressIntervalS\"`\n\tOrder                 int    `json:\"order\" xml:\"order\"`\n\tRescanIntervalS       int    `json:\"rescanIntervalS\" xml:\"rescanIntervalS,attr\" default:\"3600\"`\n}\n\n// ScannerConfig from syncthing/syncthing lib/scanner/walk.go (type Config).\ntype ScannerConfig struct {\n\t// Folder for which the walker has been created.\n\tFolder string\n\t// IgnorePerms controls whether permission changes are detected.\n\tIgnorePerms bool\n\t// AutoNormalize controls whether UTF-8 normalization form will be corrected.\n\tAutoNormalize bool\n\t// ProgressTickIntervalS controls how often progress events are emitted.\n\tProgressTickIntervalS int\n}\n\nfunc toScannerConfig(f Folder) ScannerConfig {\n\treturn decide.From[ScannerConfig](f)\n}\n",
			wantSubs: []string{"Folder: f.ID", "IgnorePerms: f.IgnorePerms", "AutoNormalize: f.AutoNormalize", "ProgressTickIntervalS: f.ScanProgressIntervalS"},
		},
		// 92. syncthing/syncthing — lib/protocol/bep_fileinfo.go:177 (FileInfo.ToWire (RawBlockSize -> BlockSize))
		{
			id: 92, repo: "syncthing/syncthing", source: "lib/protocol/bep_fileinfo.go:177",
			url:      "https://github.com/syncthing/syncthing/blob/main/lib/protocol/bep_fileinfo.go#L177",
			name:     "FileInfo.ToWire (RawBlockSize -> BlockSize)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// FileInfo from syncthing/syncthing lib/protocol/bep_fileinfo.go.\ntype FileInfo struct {\n\tName       string\n\tSize       int64\n\tModifiedS  int64\n\tSequence   int64\n\tModifiedNs int32\n\t// RawBlockSize is the wire block size stored on FileInfo.\n\tRawBlockSize int32\n\t// The size of the data appended to the encrypted file on disk. This is host-local, not sent over the wire.\n\tEncryptionTrailerSize int32\n\tPermissions           uint32\n\tDeleted               bool\n\tNoPermissions         bool\n}\n\n// WireFileInfo represents the protobuf bep.FileInfo message returned by ToWire.\ntype WireFileInfo struct {\n\tName          string `protobuf:\"bytes,1,opt,name=name,proto3\" json:\"name,omitempty\"`\n\tSize          int64  `protobuf:\"varint,3,opt,name=size,proto3\" json:\"size,omitempty\"`\n\tModifiedS     int64  `protobuf:\"varint,5,opt,name=modified_s,json=modifiedS,proto3\" json:\"modified_s,omitempty\"`\n\tSequence      int64  `protobuf:\"varint,10,opt,name=sequence,proto3\" json:\"sequence,omitempty\"`\n\tModifiedNs    int32  `protobuf:\"varint,11,opt,name=modified_ns,json=modifiedNs,proto3\" json:\"modified_ns,omitempty\"`\n\tBlockSize     int32  `protobuf:\"varint,13,opt,name=block_size,json=blockSize,proto3\" json:\"block_size,omitempty\"`\n\tPermissions   uint32 `protobuf:\"varint,4,opt,name=permissions,proto3\" json:\"permissions,omitempty\"`\n\tDeleted       bool   `protobuf:\"varint,6,opt,name=deleted,proto3\" json:\"deleted,omitempty\"`\n\tNoPermissions bool   `protobuf:\"varint,7,opt,name=no_permissions,json=noPermissions,proto3\" json:\"no_permissions,omitempty\"`\n}\n\nfunc toWire(f FileInfo) WireFileInfo {\n\treturn decide.From[WireFileInfo](f)\n}\n",
			wantSubs: []string{"Name: f.Name", "Size: f.Size", "ModifiedNs: f.ModifiedNs", "BlockSize: f.RawBlockSize"},
		},
		// 93. argoproj/argo-cd — util/argo/argo.go:987 (verifyGenerateManifests (source -> ManifestRequest))
		{
			id: 93, repo: "argoproj/argo-cd", source: "util/argo/argo.go:987",
			url:      "https://github.com/argoproj/argo-cd/blob/master/util/argo/argo.go#L987",
			name:     "verifyGenerateManifests (source -> ManifestRequest)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ApplicationSource from argoproj/argo-cd pkg/apis/application/v1alpha1/types.go.\ntype ApplicationSource struct {\n\t// RepoURL is the URL to the repository (Git or Helm) that contains the application manifests.\n\tRepoURL string `json:\"repoURL\" protobuf:\"bytes,1,opt,name=repoURL\"`\n\t// Path is a directory path within the Git repository, and is only valid for applications sourced from Git.\n\tPath string `json:\"path,omitempty\" protobuf:\"bytes,2,opt,name=path\"`\n\t// TargetRevision defines the revision of the source to sync the application to (or Chart version for Helm).\n\tTargetRevision string `json:\"targetRevision,omitempty\" protobuf:\"bytes,4,opt,name=targetRevision\"`\n\t// Chart is a Helm chart name, and must be specified for applications sourced from a Helm repo.\n\tChart string `json:\"chart,omitempty\" protobuf:\"bytes,12,opt,name=chart\"`\n\t// Name is used to refer to a source and is displayed in the UI. It is used in multi-source Applications.\n\tName string `json:\"name,omitempty\" protobuf:\"bytes,14,opt,name=name\"`\n}\n\n// ManifestRequest from argoproj/argo-cd reposerver/apiclient/repository.pb.go.\ntype ManifestRequest struct {\n\t// revision, potentially un-resolved.\n\tRevision string `protobuf:\"bytes,2,opt,name=revision,proto3\" json:\"revision,omitempty\"`\n\t// Name of the application for which the request is triggered.\n\tAppName  string `protobuf:\"bytes,5,opt,name=appName,proto3\" json:\"appName,omitempty\"`\n}\n\nfunc toManifestRequest(source ApplicationSource) ManifestRequest {\n\treturn decide.From[ManifestRequest](source)\n}\n",
			wantSubs: []string{"Revision: source.TargetRevision", "AppName: source.Name"},
		},
		// 94. k3s-io/k3s — pkg/agent/config/config.go:545 (agent config get (ControlConfig -> Flannel))
		{
			id: 94, repo: "k3s-io/k3s", source: "pkg/agent/config/config.go:545",
			url:      "https://github.com/k3s-io/k3s/blob/main/pkg/agent/config/config.go#L545",
			name:     "agent config get (ControlConfig -> Flannel)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// ControlConfig from k3s-io/k3s pkg/daemons/config/types.go (CriticalControlArgs/Control).\ntype ControlConfig struct {\n\t// Cluster DNS domain name.\n\tClusterDomain     string `cli:\"cluster-domain\"`\n\t// Flannel networking backend (e.g. vxlan, host-gw, none).\n\tFlannelBackend    string `cli:\"flannel-backend\"`\n\t// Extra environment variables for the Flannel backend.\n\tFlannelBackendEnv string\n\t// Enable IPv6 masquerading for Flannel.\n\tFlannelIPv6Masq   bool   `cli:\"flannel-ipv6-masq\"`\n\t// Use node external IP for Flannel traffic.\n\tFlannelExternalIP bool   `cli:\"flannel-external-ip\"`\n\t// Disable the built-in kube-proxy.\n\tDisableKubeProxy  bool\n}\n\n// Flannel from k3s-io/k3s pkg/daemons/config/types.go.\ntype Flannel struct {\n\tBackend    string\n\tBackendEnv string\n\tIPv6Masq   bool\n\tExternalIP bool\n}\n\nfunc toFlannel(controlConfig ControlConfig) Flannel {\n\treturn decide.From[Flannel](controlConfig)\n}\n",
			wantSubs: []string{"Backend: controlConfig.FlannelBackend", "BackendEnv: controlConfig.FlannelBackendEnv", "IPv6Masq: controlConfig.FlannelIPv6Masq", "ExternalIP: controlConfig.FlannelExternalIP"},
		},
		// 95. vitessio/vitess — go/vt/vtctl/grpcvtctldserver/server.go:3446 (PlannedReparentShard (req -> PlannedReparentOptions))
		{
			id: 95, repo: "vitessio/vitess", source: "go/vt/vtctl/grpcvtctldserver/server.go:3446",
			url:      "https://github.com/vitessio/vitess/blob/main/go/vt/vtctl/grpcvtctldserver/server.go#L3446",
			name:     "PlannedReparentShard (req -> PlannedReparentOptions)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// PlannedReparentRequest from vitessio/vitess proto/vtctldata.proto (PlannedReparentShardRequest).\ntype PlannedReparentRequest struct {\n\t// Keyspace is the name of the keyspace to perform the Planned Reparent in.\n\tKeyspace string `json:\"keyspace,omitempty\"`\n\t// Shard is the name of the shard to perform the Planned Reparent in.\n\tShard string `json:\"shard,omitempty\"`\n\t// AvoidPrimary is the alias of the tablet to demote.\n\tAvoidPrimary string `json:\"avoid_primary,omitempty\"`\n\t// NewPrimary is the alias of the tablet to promote to shard primary.\n\tNewPrimary string `json:\"new_primary,omitempty\"`\n\t// ExpectedPrimary is the optional alias we expect to be the current primary.\n\tExpectedPrimary string `json:\"expected_primary,omitempty\"`\n\t// AllowCrossCellPromotion allows cross cell promotion.\n\tAllowCrossCellPromotion bool `json:\"allow_cross_cell_promotion,omitempty\"`\n}\n\n// PlannedReparentOptions from vitessio/vitess go/vt/vtctl/reparentutil/planned_reparenter.go.\ntype PlannedReparentOptions struct {\n\tAvoidPrimaryAlias       string\n\tNewPrimaryAlias         string\n\tExpectedPrimaryAlias    string\n\tAllowCrossCellPromotion bool\n}\n\nfunc toPlannedReparentOptions(req PlannedReparentRequest) PlannedReparentOptions {\n\treturn decide.From[PlannedReparentOptions](req)\n}\n",
			wantSubs: []string{"AvoidPrimaryAlias: req.AvoidPrimary", "NewPrimaryAlias: req.NewPrimary", "ExpectedPrimaryAlias: req.ExpectedPrimary", "AllowCrossCellPromotion: req.AllowCrossCellPromotion"},
		},
		// 96. vitessio/vitess — go/vt/vtctl/grpcvtctldserver/server.go:1387 (EmergencyReparentShard (req -> EmergencyReparentOptions))
		{
			id: 96, repo: "vitessio/vitess", source: "go/vt/vtctl/grpcvtctldserver/server.go:1387",
			url:      "https://github.com/vitessio/vitess/blob/main/go/vt/vtctl/grpcvtctldserver/server.go#L1387",
			name:     "EmergencyReparentShard (req -> EmergencyReparentOptions)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// EmergencyReparentRequest from vitessio/vitess proto/vtctldata.proto (EmergencyReparentShardRequest).\ntype EmergencyReparentRequest struct {\n\t// Keyspace is the name of the keyspace to perform the Emergency Reparent in.\n\tKeyspace string `json:\"keyspace,omitempty\"`\n\t// Shard is the name of the shard to perform the Emergency Reparent in.\n\tShard string `json:\"shard,omitempty\"`\n\t// NewPrimary is the alias of the tablet to promote to shard primary.\n\tNewPrimary string `json:\"new_primary,omitempty\"`\n\t// ExpectedPrimary is the optional alias we expect to be the current primary.\n\tExpectedPrimary string `json:\"expected_primary,omitempty\"`\n\t// WaitForAllTablets makes ERS wait for a response from all the tablets before proceeding.\n\tWaitForAllTablets bool `json:\"wait_for_all_tablets,omitempty\"`\n\t// AllowSplitBrainPromotion permits promoting NewPrimary when divergent GTID histories are detected.\n\tAllowSplitBrainPromotion bool `json:\"allow_split_brain_promotion,omitempty\"`\n\t// PreventCrossCellPromotion is used to only promote the new primary from the same cell as the failed primary.\n\tPreventCrossCellPromotion bool `json:\"prevent_cross_cell_promotion,omitempty\"`\n}\n\n// EmergencyReparentOptions from vitessio/vitess go/vt/vtctl/reparentutil/emergency_reparenter.go.\ntype EmergencyReparentOptions struct {\n\tNewPrimaryAlias string\n\tExpectedPrimaryAlias string\n\t// WaitAllTablets specifies whether ERS should wait for all the tablets to return.\n\tWaitAllTablets bool\n\tAllowSplitBrainPromotion bool\n\tPreventCrossCellPromotion bool\n}\n\nfunc toEmergencyReparentOptions(req EmergencyReparentRequest) EmergencyReparentOptions {\n\treturn decide.From[EmergencyReparentOptions](req)\n}\n",
			wantSubs: []string{"NewPrimaryAlias: req.NewPrimary", "ExpectedPrimaryAlias: req.ExpectedPrimary", "WaitAllTablets: req.WaitForAllTablets", "AllowSplitBrainPromotion: req.AllowSplitBrainPromotion", "PreventCrossCellPromotion: req.PreventCrossCellPromotion"},
		},
		// 97. hashicorp/vault — api/client.go:332 (configureTLS (TLSConfig -> rootcerts.Config))
		{
			id: 97, repo: "hashicorp/vault", source: "api/client.go:332",
			url:  "https://github.com/hashicorp/vault/blob/main/api/client.go#L332",
			name: "configureTLS (TLSConfig -> rootcerts.Config)",
			src: `package p

import "gollm/decide"

// TLSConfig mirrors api.TLSConfig in hashicorp/vault.
type TLSConfig struct {
	// CACert is the path to a PEM-encoded CA cert file to use to verify the
	// Vault server SSL certificate. It takes precedence over CACertBytes
	// and CAPath.
	CACert string

	// CAPath is the path to a directory of PEM-encoded CA cert files to verify
	// the Vault server SSL certificate.
	CAPath string

	// ClientCert is the path to the certificate for Vault communication
	ClientCert string

	// ClientKey is the path to the private key for Vault communication
	ClientKey string

	// TLSServerName, if set, is used to set the SNI host when connecting via
	// TLS.
	TLSServerName string

	// CACertBytes is a PEM-encoded certificate or bundle. It takes precedence
	// over CAPath.
	CACertBytes []byte
}

type RootCertsConfig struct {
	CAFile        string
	CAPath        string
	CACertificate []byte
}

func toRootCertsConfig(t TLSConfig) RootCertsConfig {
	return decide.From[RootCertsConfig](t)
}
`,
			wantSubs: []string{"CAFile: t.CACert", "CAPath: t.CAPath", "CACertificate: t.CACertBytes"},
		},
		// 98. go-gitea/gitea — services/convert/issue.go:222 (ToStopWatches (issue/repo -> api.StopWatch))
		{
			id: 98, repo: "go-gitea/gitea", source: "services/convert/issue.go:222",
			url:      "https://github.com/go-gitea/gitea/blob/main/services/convert/issue.go#L222",
			name:     "ToStopWatches (issue/repo -> api.StopWatch)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// StopWatchSource combines issue (models/issues/issue.go) and repo (models/repo/repo.go) fields in go-gitea/gitea.\ntype StopWatchSource struct {\n\t// Issue index in one repository.\n\tIndex     int64  `xorm:\"UNIQUE(repo_index)\"`\n\t// Title of the associated issue.\n\tTitle     string `xorm:\"name\"`\n\t// Name of the repository owner.\n\tOwnerName string `xorm:\"INDEX\"`\n\t// Name of the repository.\n\tName      string `xorm:\"INDEX NOT NULL\"`\n}\n\n// StopWatch from go-gitea/gitea modules/structs/issue_stopwatch.go.\ntype StopWatch struct {\n\t// IssueIndex is the index number of the associated issue.\n\tIssueIndex int64 `json:\"issue_index\"`\n\t// IssueTitle is the title of the associated issue.\n\tIssueTitle string `json:\"issue_title\"`\n\t// RepoOwnerName is the name of the repository owner.\n\tRepoOwnerName string `json:\"repo_owner_name\"`\n\t// RepoName is the name of the repository.\n\tRepoName string `json:\"repo_name\"`\n}\n\nfunc toStopWatches(items []StopWatchSource) []StopWatch {\n\treturn decide.Slice[StopWatch](items)\n}\n",
			wantSubs: []string{"IssueIndex: item.Index", "IssueTitle: item.Title", "RepoOwnerName: item.OwnerName", "RepoName: item.Name"},
		},
		// 99. tailscale/tailscale — ipn/auditlog/auditlog.go:390 (deduplicateAndSort (transaction slice -> map by EventID))
		{
			id: 99, repo: "tailscale/tailscale", source: "ipn/auditlog/auditlog.go:390",
			url:      "https://github.com/tailscale/tailscale/blob/main/ipn/auditlog/auditlog.go#L390",
			name:     "deduplicateAndSort (transaction slice -> map by EventID)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// transaction from tailscale/tailscale ipn/auditlog/auditlog.go.\ntype Transaction struct {\n\t// EventID is the unique identifier for the event being logged.\n\tEventID string `json:\",omitempty\"`\n\t// Action is the action to be logged. It must correspond to a known action in the control plane.\n\tAction string `json:\",omitempty\"`\n}\n\nfunc IndexTransactions(txns []Transaction) map[string]Transaction {\n\tbyEventID := decide.From[map[string]Transaction](txns)\n\treturn byEventID\n}",
			wantSubs: []string{"make(map[string]Transaction, len(txns))", "[item.EventID] = item"},
		},
		// 100. temporalio/temporal — common/archiver/history_iterator.go:115 (historyIterator.Next (event -> HistoryBlobHeader))
		{
			id: 100, repo: "temporalio/temporal", source: "common/archiver/history_iterator.go:115",
			url:      "https://github.com/temporalio/temporal/blob/main/common/archiver/history_iterator.go#L115",
			name:     "historyIterator.Next (event -> HistoryBlobHeader)",
			src:      "package p\n\nimport \"gollm/decide\"\n\n// HistoryEvent from temporalio/temporal common/archiver/history_iterator.go (historypb.HistoryEvent).\ntype HistoryEvent struct {\n\t// Failover version of the history event.\n\tVersion int64 `json:\"version,omitempty\"`\n\t// Unique event ID within the workflow history.\n\tEventId int64 `json:\"event_id,omitempty\"`\n\t// Task ID associated with the history event.\n\tTaskId int64 `json:\"task_id,omitempty\"`\n}\n\n// HistoryBlobHeader from temporalio/temporal proto/internal/temporal/server/api/archiver/v1/message.proto.\ntype HistoryBlobHeader struct {\n\tFirstFailoverVersion int64 `json:\"first_failover_version,omitempty\"`\n\tFirstEventId         int64 `json:\"first_event_id,omitempty\"`\n}\n\nfunc toBlobHeader(firstEvent HistoryEvent) HistoryBlobHeader {\n\treturn decide.From[HistoryBlobHeader](firstEvent)\n}\n",
			wantSubs: []string{"FirstFailoverVersion: firstEvent.Version", "FirstEventId: firstEvent.EventId"},
		},
	}
}
