// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package accountsettingv2

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/accountsettingv2/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_setting_v2 | databricks_account_setting_v2}.
type AccountSettingV2 interface {
	cdktn.TerraformResource
	AibiDashboardEmbeddingAccessPolicy() AccountSettingV2AibiDashboardEmbeddingAccessPolicyOutputReference
	AibiDashboardEmbeddingAccessPolicyInput() interface{}
	AibiDashboardEmbeddingApprovedDomains() AccountSettingV2AibiDashboardEmbeddingApprovedDomainsOutputReference
	AibiDashboardEmbeddingApprovedDomainsInput() interface{}
	AllowedAppsUserApiScopes() AccountSettingV2AllowedAppsUserApiScopesOutputReference
	AllowedAppsUserApiScopesInput() interface{}
	AutomaticClusterUpdateWorkspace() AccountSettingV2AutomaticClusterUpdateWorkspaceOutputReference
	AutomaticClusterUpdateWorkspaceInput() interface{}
	BooleanVal() AccountSettingV2BooleanValOutputReference
	BooleanValInput() interface{}
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	CollaborationPlatformConnectivity() AccountSettingV2CollaborationPlatformConnectivityOutputReference
	CollaborationPlatformConnectivityInput() interface{}
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	EffectiveAibiDashboardEmbeddingAccessPolicy() AccountSettingV2EffectiveAibiDashboardEmbeddingAccessPolicyOutputReference
	EffectiveAibiDashboardEmbeddingAccessPolicyInput() interface{}
	EffectiveAibiDashboardEmbeddingApprovedDomains() AccountSettingV2EffectiveAibiDashboardEmbeddingApprovedDomainsOutputReference
	EffectiveAibiDashboardEmbeddingApprovedDomainsInput() interface{}
	EffectiveAllowedAppsUserApiScopes() AccountSettingV2EffectiveAllowedAppsUserApiScopesOutputReference
	EffectiveAutomaticClusterUpdateWorkspace() AccountSettingV2EffectiveAutomaticClusterUpdateWorkspaceOutputReference
	EffectiveAutomaticClusterUpdateWorkspaceInput() interface{}
	EffectiveBooleanVal() AccountSettingV2EffectiveBooleanValOutputReference
	EffectiveCollaborationPlatformConnectivity() AccountSettingV2EffectiveCollaborationPlatformConnectivityOutputReference
	EffectiveIntegerVal() AccountSettingV2EffectiveIntegerValOutputReference
	EffectiveOperationalEmailCustomRecipient() AccountSettingV2EffectiveOperationalEmailCustomRecipientOutputReference
	EffectivePersonalCompute() AccountSettingV2EffectivePersonalComputeOutputReference
	EffectivePersonalComputeInput() interface{}
	EffectiveRepoAllowlistPermission() AccountSettingV2EffectiveRepoAllowlistPermissionOutputReference
	EffectiveRestrictWorkspaceAdmins() AccountSettingV2EffectiveRestrictWorkspaceAdminsOutputReference
	EffectiveRestrictWorkspaceAdminsInput() interface{}
	EffectiveStringVal() AccountSettingV2EffectiveStringValOutputReference
	EffectiveWorkspaceDashboardTheme() AccountSettingV2EffectiveWorkspaceDashboardThemeOutputReference
	EffectiveWorkspaceLabel() AccountSettingV2EffectiveWorkspaceLabelOutputReference
	EffectiveWorkspaceLabelInput() interface{}
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	IntegerVal() AccountSettingV2IntegerValOutputReference
	IntegerValInput() interface{}
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Name() *string
	SetName(val *string)
	NameInput() *string
	// The tree node.
	Node() constructs.Node
	OperationalEmailCustomRecipient() AccountSettingV2OperationalEmailCustomRecipientOutputReference
	OperationalEmailCustomRecipientInput() interface{}
	PersonalCompute() AccountSettingV2PersonalComputeOutputReference
	PersonalComputeInput() interface{}
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	RepoAllowlistPermission() AccountSettingV2RepoAllowlistPermissionOutputReference
	RepoAllowlistPermissionInput() interface{}
	RestrictWorkspaceAdmins() AccountSettingV2RestrictWorkspaceAdminsOutputReference
	RestrictWorkspaceAdminsInput() interface{}
	StringVal() AccountSettingV2StringValOutputReference
	StringValInput() interface{}
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	WorkspaceDashboardTheme() AccountSettingV2WorkspaceDashboardThemeOutputReference
	WorkspaceDashboardThemeInput() interface{}
	WorkspaceLabel() AccountSettingV2WorkspaceLabelOutputReference
	WorkspaceLabelInput() interface{}
	// Adds a dependency on another element, rendered in `depends_on` after the existing entries of `dependsOn`.
	// Experimental.
	AddDependsOn(dependency cdktn.ITerraformDependable)
	// Adds a user defined moveTarget string to this resource to be later used in .moveTo(moveTarget) to resolve the location of the move.
	// Experimental.
	AddMoveTarget(moveTarget *string)
	// Experimental.
	AddOverride(path *string, value interface{})
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	HasResourceMove() interface{}
	// Experimental.
	ImportFrom(id *string, provider cdktn.TerraformProvider)
	// Address of one instance of this resource when it was created with `forEach` or `count`, usable wherever an `fqn` is, e.g. to reach an attribute of that instance with `Fn.lookupNested(res.instanceFqn("key"), ["attr"])`, which renders `type.id["key"].attr`. `Fn.lookupNested(res.fqn, ["key", "attr"])` would render `type.id.key.attr`, which Terraform rejects for `for_each`.
	// Experimental.
	InstanceFqn(key interface{}) *string
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Wraps a write-only attribute's already-mapped value so that `ProviderFeature.WRITE_ONLY_ATTRIBUTES` usage is registered at *resolve* time instead of at mutation time (setter/constructor). Called by generated bindings from `synthesizeAttributes()` and `synthesizeHclAttributes()`, e.g. `secret_key_wo: this.markWriteOnlyAttribute(cdktn.stringToTerraform(this._secretKeyWo))`; not intended to be called directly.
	//
	// `undefined` passes through completely unchanged, so the existing
	// undefined-filtering that omits unset attributes from synthesized
	// output (see `resolve()` in `tokens/private/resolve.ts`, and the
	// `value.value !== undefined` filter in generated
	// `synthesizeHclAttributes()`) keeps working untouched. `null` is also
	// passed through unchanged: it already renders as an explicit
	// null-out and must not arm the validation either.
	//
	// Any other value - including one that will itself resolve to nothing
	// (e.g. a `Lazy`/`IResolvable` producer with no value to contribute) -
	// is wrapped in a token whose `resolve()` defers to the real resolver
	// first and registers usage only if what comes back is not
	// `null`/`undefined`; the resolved value is then returned unchanged,
	// so what actually renders is untouched by this wrapper. A producer
	// that resolves to `undefined` therefore neither registers usage nor
	// leaves anything behind in the synthesized attribute - the omission
	// behaves exactly as if the attribute had never been set.
	//
	// Registration goes through `_registerResolveDiscoveredProviderFeatureUsage`
	// rather than `registerProviderFeatureUsage`: usage here is only known at
	// resolve time, and a given element can be resolved across many
	// synthesis passes over its lifetime (repeated `app.synth()` calls,
	// tests reusing a construct tree), so it must represent only the CURRENT
	// pass rather than accumulate forever. Every validation-enabled entry
	// point (`App.synth`; `Testing.synth`/`synthHcl` with validations;
	// `StackSynthesizer.synthesize`) runs a prepare step that deactivates any
	// stale registration and then resolves every element's `toTerraform()`
	// before that same entry point's validations run - see
	// `TerraformStack._runPreparingResolve` - so whatever this closure
	// (re-)registers during that prepare step is always visible to the
	// validation that reads it afterwards, and nothing left over from an
	// earlier pass leaks into the current one.
	// Experimental.
	MarkWriteOnlyAttribute(value interface{}) interface{}
	// Move the resource corresponding to "id" to this resource.
	//
	// Note that the resource being moved from must be marked as moved using its instance function.
	// Experimental.
	MoveFromId(id *string)
	// Moves this resource to the target resource given by moveTarget.
	// Experimental.
	MoveTo(moveTarget *string, index interface{})
	// Moves this resource to the resource corresponding to "id".
	// Experimental.
	MoveToId(id *string)
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	PutAibiDashboardEmbeddingAccessPolicy(value *AccountSettingV2AibiDashboardEmbeddingAccessPolicy)
	PutAibiDashboardEmbeddingApprovedDomains(value *AccountSettingV2AibiDashboardEmbeddingApprovedDomains)
	PutAllowedAppsUserApiScopes(value *AccountSettingV2AllowedAppsUserApiScopes)
	PutAutomaticClusterUpdateWorkspace(value *AccountSettingV2AutomaticClusterUpdateWorkspace)
	PutBooleanVal(value *AccountSettingV2BooleanVal)
	PutCollaborationPlatformConnectivity(value *AccountSettingV2CollaborationPlatformConnectivity)
	PutEffectiveAibiDashboardEmbeddingAccessPolicy(value *AccountSettingV2EffectiveAibiDashboardEmbeddingAccessPolicy)
	PutEffectiveAibiDashboardEmbeddingApprovedDomains(value *AccountSettingV2EffectiveAibiDashboardEmbeddingApprovedDomains)
	PutEffectiveAutomaticClusterUpdateWorkspace(value *AccountSettingV2EffectiveAutomaticClusterUpdateWorkspace)
	PutEffectivePersonalCompute(value *AccountSettingV2EffectivePersonalCompute)
	PutEffectiveRestrictWorkspaceAdmins(value *AccountSettingV2EffectiveRestrictWorkspaceAdmins)
	PutEffectiveWorkspaceLabel(value *AccountSettingV2EffectiveWorkspaceLabel)
	PutIntegerVal(value *AccountSettingV2IntegerVal)
	PutOperationalEmailCustomRecipient(value *AccountSettingV2OperationalEmailCustomRecipient)
	PutPersonalCompute(value *AccountSettingV2PersonalCompute)
	PutRepoAllowlistPermission(value *AccountSettingV2RepoAllowlistPermission)
	PutRestrictWorkspaceAdmins(value *AccountSettingV2RestrictWorkspaceAdmins)
	PutStringVal(value *AccountSettingV2StringVal)
	PutWorkspaceDashboardTheme(value *AccountSettingV2WorkspaceDashboardTheme)
	PutWorkspaceLabel(value *AccountSettingV2WorkspaceLabel)
	// Registers a synth-time validation that the project's declared targetVersions admit the given provider-protocol feature family.
	//
	// Called by generated provider bindings when a versioned feature is
	// structurally in use - the element's existence in the construct tree
	// already implies the feature is used, e.g. constructing a
	// `TerraformEphemeralResource` at all - so, unlike
	// `_registerResolveDiscoveredProviderFeatureUsage`, this registration is
	// never deactivated by `_resetResolveDiscoveredProviderFeatureUsage`. Not
	// intended to be called directly by user code. Lives on `TerraformElement`
	// (rather than `TerraformResource`) so it covers any element subclass
	// that needs it.
	// Experimental.
	RegisterProviderFeatureUsage(feature cdktn.ProviderFeature)
	ResetAibiDashboardEmbeddingAccessPolicy()
	ResetAibiDashboardEmbeddingApprovedDomains()
	ResetAllowedAppsUserApiScopes()
	ResetAutomaticClusterUpdateWorkspace()
	ResetBooleanVal()
	ResetCollaborationPlatformConnectivity()
	ResetEffectiveAibiDashboardEmbeddingAccessPolicy()
	ResetEffectiveAibiDashboardEmbeddingApprovedDomains()
	ResetEffectiveAutomaticClusterUpdateWorkspace()
	ResetEffectivePersonalCompute()
	ResetEffectiveRestrictWorkspaceAdmins()
	ResetEffectiveWorkspaceLabel()
	ResetIntegerVal()
	ResetName()
	ResetOperationalEmailCustomRecipient()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetPersonalCompute()
	ResetRepoAllowlistPermission()
	ResetRestrictWorkspaceAdmins()
	ResetStringVal()
	ResetWorkspaceDashboardTheme()
	ResetWorkspaceLabel()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for AccountSettingV2
type jsiiProxy_AccountSettingV2 struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_AccountSettingV2) AibiDashboardEmbeddingAccessPolicy() AccountSettingV2AibiDashboardEmbeddingAccessPolicyOutputReference {
	var returns AccountSettingV2AibiDashboardEmbeddingAccessPolicyOutputReference
	_jsii_.Get(
		j,
		"aibiDashboardEmbeddingAccessPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) AibiDashboardEmbeddingAccessPolicyInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"aibiDashboardEmbeddingAccessPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) AibiDashboardEmbeddingApprovedDomains() AccountSettingV2AibiDashboardEmbeddingApprovedDomainsOutputReference {
	var returns AccountSettingV2AibiDashboardEmbeddingApprovedDomainsOutputReference
	_jsii_.Get(
		j,
		"aibiDashboardEmbeddingApprovedDomains",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) AibiDashboardEmbeddingApprovedDomainsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"aibiDashboardEmbeddingApprovedDomainsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) AllowedAppsUserApiScopes() AccountSettingV2AllowedAppsUserApiScopesOutputReference {
	var returns AccountSettingV2AllowedAppsUserApiScopesOutputReference
	_jsii_.Get(
		j,
		"allowedAppsUserApiScopes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) AllowedAppsUserApiScopesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allowedAppsUserApiScopesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) AutomaticClusterUpdateWorkspace() AccountSettingV2AutomaticClusterUpdateWorkspaceOutputReference {
	var returns AccountSettingV2AutomaticClusterUpdateWorkspaceOutputReference
	_jsii_.Get(
		j,
		"automaticClusterUpdateWorkspace",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) AutomaticClusterUpdateWorkspaceInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"automaticClusterUpdateWorkspaceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) BooleanVal() AccountSettingV2BooleanValOutputReference {
	var returns AccountSettingV2BooleanValOutputReference
	_jsii_.Get(
		j,
		"booleanVal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) BooleanValInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"booleanValInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) CollaborationPlatformConnectivity() AccountSettingV2CollaborationPlatformConnectivityOutputReference {
	var returns AccountSettingV2CollaborationPlatformConnectivityOutputReference
	_jsii_.Get(
		j,
		"collaborationPlatformConnectivity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) CollaborationPlatformConnectivityInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"collaborationPlatformConnectivityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveAibiDashboardEmbeddingAccessPolicy() AccountSettingV2EffectiveAibiDashboardEmbeddingAccessPolicyOutputReference {
	var returns AccountSettingV2EffectiveAibiDashboardEmbeddingAccessPolicyOutputReference
	_jsii_.Get(
		j,
		"effectiveAibiDashboardEmbeddingAccessPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveAibiDashboardEmbeddingAccessPolicyInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"effectiveAibiDashboardEmbeddingAccessPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveAibiDashboardEmbeddingApprovedDomains() AccountSettingV2EffectiveAibiDashboardEmbeddingApprovedDomainsOutputReference {
	var returns AccountSettingV2EffectiveAibiDashboardEmbeddingApprovedDomainsOutputReference
	_jsii_.Get(
		j,
		"effectiveAibiDashboardEmbeddingApprovedDomains",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveAibiDashboardEmbeddingApprovedDomainsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"effectiveAibiDashboardEmbeddingApprovedDomainsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveAllowedAppsUserApiScopes() AccountSettingV2EffectiveAllowedAppsUserApiScopesOutputReference {
	var returns AccountSettingV2EffectiveAllowedAppsUserApiScopesOutputReference
	_jsii_.Get(
		j,
		"effectiveAllowedAppsUserApiScopes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveAutomaticClusterUpdateWorkspace() AccountSettingV2EffectiveAutomaticClusterUpdateWorkspaceOutputReference {
	var returns AccountSettingV2EffectiveAutomaticClusterUpdateWorkspaceOutputReference
	_jsii_.Get(
		j,
		"effectiveAutomaticClusterUpdateWorkspace",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveAutomaticClusterUpdateWorkspaceInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"effectiveAutomaticClusterUpdateWorkspaceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveBooleanVal() AccountSettingV2EffectiveBooleanValOutputReference {
	var returns AccountSettingV2EffectiveBooleanValOutputReference
	_jsii_.Get(
		j,
		"effectiveBooleanVal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveCollaborationPlatformConnectivity() AccountSettingV2EffectiveCollaborationPlatformConnectivityOutputReference {
	var returns AccountSettingV2EffectiveCollaborationPlatformConnectivityOutputReference
	_jsii_.Get(
		j,
		"effectiveCollaborationPlatformConnectivity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveIntegerVal() AccountSettingV2EffectiveIntegerValOutputReference {
	var returns AccountSettingV2EffectiveIntegerValOutputReference
	_jsii_.Get(
		j,
		"effectiveIntegerVal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveOperationalEmailCustomRecipient() AccountSettingV2EffectiveOperationalEmailCustomRecipientOutputReference {
	var returns AccountSettingV2EffectiveOperationalEmailCustomRecipientOutputReference
	_jsii_.Get(
		j,
		"effectiveOperationalEmailCustomRecipient",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectivePersonalCompute() AccountSettingV2EffectivePersonalComputeOutputReference {
	var returns AccountSettingV2EffectivePersonalComputeOutputReference
	_jsii_.Get(
		j,
		"effectivePersonalCompute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectivePersonalComputeInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"effectivePersonalComputeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveRepoAllowlistPermission() AccountSettingV2EffectiveRepoAllowlistPermissionOutputReference {
	var returns AccountSettingV2EffectiveRepoAllowlistPermissionOutputReference
	_jsii_.Get(
		j,
		"effectiveRepoAllowlistPermission",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveRestrictWorkspaceAdmins() AccountSettingV2EffectiveRestrictWorkspaceAdminsOutputReference {
	var returns AccountSettingV2EffectiveRestrictWorkspaceAdminsOutputReference
	_jsii_.Get(
		j,
		"effectiveRestrictWorkspaceAdmins",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveRestrictWorkspaceAdminsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"effectiveRestrictWorkspaceAdminsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveStringVal() AccountSettingV2EffectiveStringValOutputReference {
	var returns AccountSettingV2EffectiveStringValOutputReference
	_jsii_.Get(
		j,
		"effectiveStringVal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveWorkspaceDashboardTheme() AccountSettingV2EffectiveWorkspaceDashboardThemeOutputReference {
	var returns AccountSettingV2EffectiveWorkspaceDashboardThemeOutputReference
	_jsii_.Get(
		j,
		"effectiveWorkspaceDashboardTheme",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveWorkspaceLabel() AccountSettingV2EffectiveWorkspaceLabelOutputReference {
	var returns AccountSettingV2EffectiveWorkspaceLabelOutputReference
	_jsii_.Get(
		j,
		"effectiveWorkspaceLabel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) EffectiveWorkspaceLabelInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"effectiveWorkspaceLabelInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) IntegerVal() AccountSettingV2IntegerValOutputReference {
	var returns AccountSettingV2IntegerValOutputReference
	_jsii_.Get(
		j,
		"integerVal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) IntegerValInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"integerValInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) OperationalEmailCustomRecipient() AccountSettingV2OperationalEmailCustomRecipientOutputReference {
	var returns AccountSettingV2OperationalEmailCustomRecipientOutputReference
	_jsii_.Get(
		j,
		"operationalEmailCustomRecipient",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) OperationalEmailCustomRecipientInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"operationalEmailCustomRecipientInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) PersonalCompute() AccountSettingV2PersonalComputeOutputReference {
	var returns AccountSettingV2PersonalComputeOutputReference
	_jsii_.Get(
		j,
		"personalCompute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) PersonalComputeInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"personalComputeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) RepoAllowlistPermission() AccountSettingV2RepoAllowlistPermissionOutputReference {
	var returns AccountSettingV2RepoAllowlistPermissionOutputReference
	_jsii_.Get(
		j,
		"repoAllowlistPermission",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) RepoAllowlistPermissionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"repoAllowlistPermissionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) RestrictWorkspaceAdmins() AccountSettingV2RestrictWorkspaceAdminsOutputReference {
	var returns AccountSettingV2RestrictWorkspaceAdminsOutputReference
	_jsii_.Get(
		j,
		"restrictWorkspaceAdmins",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) RestrictWorkspaceAdminsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"restrictWorkspaceAdminsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) StringVal() AccountSettingV2StringValOutputReference {
	var returns AccountSettingV2StringValOutputReference
	_jsii_.Get(
		j,
		"stringVal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) StringValInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"stringValInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) WorkspaceDashboardTheme() AccountSettingV2WorkspaceDashboardThemeOutputReference {
	var returns AccountSettingV2WorkspaceDashboardThemeOutputReference
	_jsii_.Get(
		j,
		"workspaceDashboardTheme",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) WorkspaceDashboardThemeInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"workspaceDashboardThemeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) WorkspaceLabel() AccountSettingV2WorkspaceLabelOutputReference {
	var returns AccountSettingV2WorkspaceLabelOutputReference
	_jsii_.Get(
		j,
		"workspaceLabel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountSettingV2) WorkspaceLabelInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"workspaceLabelInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_setting_v2 | databricks_account_setting_v2} Resource.
func NewAccountSettingV2(scope constructs.Construct, id *string, config *AccountSettingV2Config) AccountSettingV2 {
	_init_.Initialize()

	if err := validateNewAccountSettingV2Parameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_AccountSettingV2{}

	_jsii_.Create(
		"@cdktn/provider-databricks.accountSettingV2.AccountSettingV2",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_setting_v2 | databricks_account_setting_v2} Resource.
func NewAccountSettingV2_Override(a AccountSettingV2, scope constructs.Construct, id *string, config *AccountSettingV2Config) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.accountSettingV2.AccountSettingV2",
		[]interface{}{scope, id, config},
		a,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_AccountSettingV2)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

// Generates CDKTN code for importing a AccountSettingV2 resource upon running "cdktn plan <stack-name>".
func AccountSettingV2_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateAccountSettingV2_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.accountSettingV2.AccountSettingV2",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func AccountSettingV2_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateAccountSettingV2_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.accountSettingV2.AccountSettingV2",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func AccountSettingV2_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateAccountSettingV2_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.accountSettingV2.AccountSettingV2",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func AccountSettingV2_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateAccountSettingV2_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.accountSettingV2.AccountSettingV2",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func AccountSettingV2_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-databricks.accountSettingV2.AccountSettingV2",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (a *jsiiProxy_AccountSettingV2) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := a.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (a *jsiiProxy_AccountSettingV2) AddMoveTarget(moveTarget *string) {
	if err := a.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (a *jsiiProxy_AccountSettingV2) AddOverride(path *string, value interface{}) {
	if err := a.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (a *jsiiProxy_AccountSettingV2) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := a.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := a.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		a,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := a.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		a,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := a.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		a,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := a.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		a,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := a.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		a,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetStringAttribute(terraformAttribute *string) *string {
	if err := a.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := a.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		a,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		a,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := a.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (a *jsiiProxy_AccountSettingV2) InstanceFqn(key interface{}) *string {
	if err := a.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := a.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		a,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) MoveFromId(id *string) {
	if err := a.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"moveFromId",
		[]interface{}{id},
	)
}

func (a *jsiiProxy_AccountSettingV2) MoveTo(moveTarget *string, index interface{}) {
	if err := a.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (a *jsiiProxy_AccountSettingV2) MoveToId(id *string) {
	if err := a.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"moveToId",
		[]interface{}{id},
	)
}

func (a *jsiiProxy_AccountSettingV2) OverrideLogicalId(newLogicalId *string) {
	if err := a.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutAibiDashboardEmbeddingAccessPolicy(value *AccountSettingV2AibiDashboardEmbeddingAccessPolicy) {
	if err := a.validatePutAibiDashboardEmbeddingAccessPolicyParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAibiDashboardEmbeddingAccessPolicy",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutAibiDashboardEmbeddingApprovedDomains(value *AccountSettingV2AibiDashboardEmbeddingApprovedDomains) {
	if err := a.validatePutAibiDashboardEmbeddingApprovedDomainsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAibiDashboardEmbeddingApprovedDomains",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutAllowedAppsUserApiScopes(value *AccountSettingV2AllowedAppsUserApiScopes) {
	if err := a.validatePutAllowedAppsUserApiScopesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAllowedAppsUserApiScopes",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutAutomaticClusterUpdateWorkspace(value *AccountSettingV2AutomaticClusterUpdateWorkspace) {
	if err := a.validatePutAutomaticClusterUpdateWorkspaceParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAutomaticClusterUpdateWorkspace",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutBooleanVal(value *AccountSettingV2BooleanVal) {
	if err := a.validatePutBooleanValParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putBooleanVal",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutCollaborationPlatformConnectivity(value *AccountSettingV2CollaborationPlatformConnectivity) {
	if err := a.validatePutCollaborationPlatformConnectivityParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putCollaborationPlatformConnectivity",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutEffectiveAibiDashboardEmbeddingAccessPolicy(value *AccountSettingV2EffectiveAibiDashboardEmbeddingAccessPolicy) {
	if err := a.validatePutEffectiveAibiDashboardEmbeddingAccessPolicyParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putEffectiveAibiDashboardEmbeddingAccessPolicy",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutEffectiveAibiDashboardEmbeddingApprovedDomains(value *AccountSettingV2EffectiveAibiDashboardEmbeddingApprovedDomains) {
	if err := a.validatePutEffectiveAibiDashboardEmbeddingApprovedDomainsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putEffectiveAibiDashboardEmbeddingApprovedDomains",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutEffectiveAutomaticClusterUpdateWorkspace(value *AccountSettingV2EffectiveAutomaticClusterUpdateWorkspace) {
	if err := a.validatePutEffectiveAutomaticClusterUpdateWorkspaceParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putEffectiveAutomaticClusterUpdateWorkspace",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutEffectivePersonalCompute(value *AccountSettingV2EffectivePersonalCompute) {
	if err := a.validatePutEffectivePersonalComputeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putEffectivePersonalCompute",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutEffectiveRestrictWorkspaceAdmins(value *AccountSettingV2EffectiveRestrictWorkspaceAdmins) {
	if err := a.validatePutEffectiveRestrictWorkspaceAdminsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putEffectiveRestrictWorkspaceAdmins",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutEffectiveWorkspaceLabel(value *AccountSettingV2EffectiveWorkspaceLabel) {
	if err := a.validatePutEffectiveWorkspaceLabelParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putEffectiveWorkspaceLabel",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutIntegerVal(value *AccountSettingV2IntegerVal) {
	if err := a.validatePutIntegerValParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putIntegerVal",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutOperationalEmailCustomRecipient(value *AccountSettingV2OperationalEmailCustomRecipient) {
	if err := a.validatePutOperationalEmailCustomRecipientParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putOperationalEmailCustomRecipient",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutPersonalCompute(value *AccountSettingV2PersonalCompute) {
	if err := a.validatePutPersonalComputeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putPersonalCompute",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutRepoAllowlistPermission(value *AccountSettingV2RepoAllowlistPermission) {
	if err := a.validatePutRepoAllowlistPermissionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putRepoAllowlistPermission",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutRestrictWorkspaceAdmins(value *AccountSettingV2RestrictWorkspaceAdmins) {
	if err := a.validatePutRestrictWorkspaceAdminsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putRestrictWorkspaceAdmins",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutStringVal(value *AccountSettingV2StringVal) {
	if err := a.validatePutStringValParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putStringVal",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutWorkspaceDashboardTheme(value *AccountSettingV2WorkspaceDashboardTheme) {
	if err := a.validatePutWorkspaceDashboardThemeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putWorkspaceDashboardTheme",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) PutWorkspaceLabel(value *AccountSettingV2WorkspaceLabel) {
	if err := a.validatePutWorkspaceLabelParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putWorkspaceLabel",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountSettingV2) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := a.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetAibiDashboardEmbeddingAccessPolicy() {
	_jsii_.InvokeVoid(
		a,
		"resetAibiDashboardEmbeddingAccessPolicy",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetAibiDashboardEmbeddingApprovedDomains() {
	_jsii_.InvokeVoid(
		a,
		"resetAibiDashboardEmbeddingApprovedDomains",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetAllowedAppsUserApiScopes() {
	_jsii_.InvokeVoid(
		a,
		"resetAllowedAppsUserApiScopes",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetAutomaticClusterUpdateWorkspace() {
	_jsii_.InvokeVoid(
		a,
		"resetAutomaticClusterUpdateWorkspace",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetBooleanVal() {
	_jsii_.InvokeVoid(
		a,
		"resetBooleanVal",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetCollaborationPlatformConnectivity() {
	_jsii_.InvokeVoid(
		a,
		"resetCollaborationPlatformConnectivity",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetEffectiveAibiDashboardEmbeddingAccessPolicy() {
	_jsii_.InvokeVoid(
		a,
		"resetEffectiveAibiDashboardEmbeddingAccessPolicy",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetEffectiveAibiDashboardEmbeddingApprovedDomains() {
	_jsii_.InvokeVoid(
		a,
		"resetEffectiveAibiDashboardEmbeddingApprovedDomains",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetEffectiveAutomaticClusterUpdateWorkspace() {
	_jsii_.InvokeVoid(
		a,
		"resetEffectiveAutomaticClusterUpdateWorkspace",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetEffectivePersonalCompute() {
	_jsii_.InvokeVoid(
		a,
		"resetEffectivePersonalCompute",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetEffectiveRestrictWorkspaceAdmins() {
	_jsii_.InvokeVoid(
		a,
		"resetEffectiveRestrictWorkspaceAdmins",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetEffectiveWorkspaceLabel() {
	_jsii_.InvokeVoid(
		a,
		"resetEffectiveWorkspaceLabel",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetIntegerVal() {
	_jsii_.InvokeVoid(
		a,
		"resetIntegerVal",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetName() {
	_jsii_.InvokeVoid(
		a,
		"resetName",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetOperationalEmailCustomRecipient() {
	_jsii_.InvokeVoid(
		a,
		"resetOperationalEmailCustomRecipient",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		a,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetPersonalCompute() {
	_jsii_.InvokeVoid(
		a,
		"resetPersonalCompute",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetRepoAllowlistPermission() {
	_jsii_.InvokeVoid(
		a,
		"resetRepoAllowlistPermission",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetRestrictWorkspaceAdmins() {
	_jsii_.InvokeVoid(
		a,
		"resetRestrictWorkspaceAdmins",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetStringVal() {
	_jsii_.InvokeVoid(
		a,
		"resetStringVal",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetWorkspaceDashboardTheme() {
	_jsii_.InvokeVoid(
		a,
		"resetWorkspaceDashboardTheme",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) ResetWorkspaceLabel() {
	_jsii_.InvokeVoid(
		a,
		"resetWorkspaceLabel",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountSettingV2) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		a,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		a,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		a,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountSettingV2) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		a,
		"with",
		args,
		&returns,
	)

	return returns
}

