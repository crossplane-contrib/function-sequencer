// Package v1beta1 contains the input type for this Function
// +kubebuilder:object:generate=true
// +groupName=sequencer.fn.crossplane.io
// +versionName=v1beta1
package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/crossplane/function-sdk-go/resource"
)

// This isn't a custom resource, in the sense that we never install its CRD.
// It is a KRM-like object, so we generate a CRD to describe its schema.

// SequencingRule is a rule that describes a sequence of resources.
// +kubebuilder:validation:XValidation:rule="!(self.createOnly && self.deleteOnly)",message="createOnly and deleteOnly are mutually exclusive"
type SequencingRule struct {
	// TODO: Should we add a way to infer sequencing from usages? e.g. InferFromUsages: true
	// InferFromUsages bool            `json:"inferFromUsages,omitempty"`

	// Condition is a CEL expression evaluated against the function request state.
	// When set and evaluates to false, the entire sequence is skipped for creation
	// sequencing. Available variables: observed, desired, context (matching function-cel-filter conventions).
	// Example: observed.composite.resource.spec.enableFeatureX == true
	// +optional
	Condition string `json:"condition,omitempty"`

	// CreateOnly skips deletion sequencing for this rule.
	// Creation ordering is still enforced, but no Usage/ClusterUsage resources are generated even when enableDeletionSequencing is true.
	// Mutually exclusive with DeleteOnly.
	// +optional
	CreateOnly bool `json:"createOnly,omitempty"`

	// DeleteOnly skips creation sequencing for this rule.
	// Resources are not blocked from creation; only deletion ordering (via Usage/ClusterUsage) is enforced when enableDeletionSequencing is true.
	// Mutually exclusive with CreateOnly.
	// +optional
	DeleteOnly bool `json:"deleteOnly,omitempty"`

	// Sequence is a list of composition resource names.
	Sequence []resource.Name `json:"sequence,omitempty"`
}

// UsageVersion defines the version of the Usage resource.
type UsageVersion string

const (
	// UsageV1 indicates that Crossplane v1 apiextensions Usage should be used.
	UsageV1 UsageVersion = "v1"

	// UsageV2 indicates that Crossplane v2 protection Usage should be user.
	UsageV2 UsageVersion = "v2"
)

// DeletionMode defines how the function enforces deletion order.
type DeletionMode string

const (
	// DeletionModeUsage generates Usage/ClusterUsage resources that block the deletion of a resource
	// while the next one in its sequence exists.
	DeletionModeUsage DeletionMode = "Usage"

	// DeletionModePipeline generates no Usages. While the composite resource is being deleted,
	// the function removes resources from the desired state in the reverse order of their sequence,
	// waiting for each step to be gone before releasing the previous one.
	DeletionModePipeline DeletionMode = "Pipeline"
)

// Input can be used to provide input to this Function.
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:resource:categories=crossplane
type Input struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// CacheTTL sets the time-to-live for the Function response.
	// Function response caching is an alpha feature in Crossplane and can
	// change in future releases.
	// +optional
	// +kubebuilder:default:="1m"
	CacheTTL string `json:"cacheTTL,omitempty"`

	// EnableDeletionSequencing controls the automatic creation of Usage/ClusterUsage resources from the dependency tree
	// defined by the rule sequences.
	// +kubebuilder:object:default=false
	EnableDeletionSequencing bool `json:"enableDeletionSequencing,omitempty"`
	// ReplayDeletion sets the Usage/ClusterUsage replayDeletion attribute.
	// +kubebuilder:object:default=true
	ReplayDeletion bool `json:"replayDeletion,omitempty"`
	// UsageVersion specifies the version of Usage/ClusterUsage resource to be created.
	// +kubebuilder:object:default="v2"
	UsageVersion UsageVersion `json:"usageVersion,omitempty"`
	// DeletionMode selects how deletion order is enforced when enableDeletionSequencing is true.
	// Usage (the default) composes Usage/ClusterUsage resources.
	// Pipeline relies on Crossplane's function-controlled deletion instead: it needs Crossplane running with
	// --enable-function-controlled-deletion and a Composition with deletionPolicy: Pipeline.
	// The function checks the deletion policy the composite resource recorded in status.crossplane.deletionPolicy,
	// and falls back to Usage, with a warning, when it isn't Pipeline.
	// +optional
	// +kubebuilder:validation:Enum=Usage;Pipeline
	// +kubebuilder:default:="Usage"
	DeletionMode DeletionMode `json:"deletionMode,omitempty"`

	// ResetCompositeReadiness sets the composite ready state to false if desired resources are removed from the request.
	// +kubebuilder:object:default=false
	ResetCompositeReadiness bool `json:"resetCompositeReadiness,omitempty"`
	// Rules is a list of rules that describe sequences of resources.
	Rules []SequencingRule `json:"rules"`
}
