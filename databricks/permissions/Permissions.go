// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package permissions

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/permissions/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/permissions | databricks_permissions}.
type Permissions interface {
	cdktn.TerraformResource
	AccessControl() PermissionsAccessControlList
	AccessControlInput() interface{}
	AlertV2Id() *string
	SetAlertV2Id(val *string)
	AlertV2IdInput() *string
	AppName() *string
	SetAppName(val *string)
	AppNameInput() *string
	AppSpaceId() *string
	SetAppSpaceId(val *string)
	AppSpaceIdInput() *string
	Authorization() *string
	SetAuthorization(val *string)
	AuthorizationInput() *string
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	ClusterId() *string
	SetClusterId(val *string)
	ClusterIdInput() *string
	ClusterPolicyId() *string
	SetClusterPolicyId(val *string)
	ClusterPolicyIdInput() *string
	ComputePolicyId() *string
	SetComputePolicyId(val *string)
	ComputePolicyIdInput() *string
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
	DashboardId() *string
	SetDashboardId(val *string)
	DashboardIdInput() *string
	DatabaseInstanceName() *string
	SetDatabaseInstanceName(val *string)
	DatabaseInstanceNameInput() *string
	DatabaseProjectName() *string
	SetDatabaseProjectName(val *string)
	DatabaseProjectNameInput() *string
	DefaultComputePolicy() *string
	SetDefaultComputePolicy(val *string)
	DefaultComputePolicyInput() *string
	DefaultServerlessCompute() *string
	SetDefaultServerlessCompute(val *string)
	DefaultServerlessComputeInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DirectoryId() *string
	SetDirectoryId(val *string)
	DirectoryIdInput() *string
	DirectoryPath() *string
	SetDirectoryPath(val *string)
	DirectoryPathInput() *string
	ExperimentId() *string
	SetExperimentId(val *string)
	ExperimentIdInput() *string
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	Id() *string
	SetId(val *string)
	IdInput() *string
	InstancePoolId() *string
	SetInstancePoolId(val *string)
	InstancePoolIdInput() *string
	JobId() *string
	SetJobId(val *string)
	JobIdInput() *string
	KnowledgeAssistantId() *string
	SetKnowledgeAssistantId(val *string)
	KnowledgeAssistantIdInput() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	// The tree node.
	Node() constructs.Node
	NotebookId() *string
	SetNotebookId(val *string)
	NotebookIdInput() *string
	NotebookPath() *string
	SetNotebookPath(val *string)
	NotebookPathInput() *string
	ObjectType() *string
	SetObjectType(val *string)
	ObjectTypeInput() *string
	PipelineId() *string
	SetPipelineId(val *string)
	PipelineIdInput() *string
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	ProviderConfig() PermissionsProviderConfigOutputReference
	ProviderConfigInput() *PermissionsProviderConfig
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	RegisteredModelId() *string
	SetRegisteredModelId(val *string)
	RegisteredModelIdInput() *string
	RepoId() *string
	SetRepoId(val *string)
	RepoIdInput() *string
	RepoPath() *string
	SetRepoPath(val *string)
	RepoPathInput() *string
	ServerlessComputeId() *string
	SetServerlessComputeId(val *string)
	ServerlessComputeIdInput() *string
	ServingEndpointId() *string
	SetServingEndpointId(val *string)
	ServingEndpointIdInput() *string
	SqlAlertId() *string
	SetSqlAlertId(val *string)
	SqlAlertIdInput() *string
	SqlDashboardId() *string
	SetSqlDashboardId(val *string)
	SqlDashboardIdInput() *string
	SqlEndpointId() *string
	SetSqlEndpointId(val *string)
	SqlEndpointIdInput() *string
	SqlQueryId() *string
	SetSqlQueryId(val *string)
	SqlQueryIdInput() *string
	SupervisorAgentId() *string
	SetSupervisorAgentId(val *string)
	SupervisorAgentIdInput() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	VectorSearchEndpointId() *string
	SetVectorSearchEndpointId(val *string)
	VectorSearchEndpointIdInput() *string
	WorkspaceFileId() *string
	SetWorkspaceFileId(val *string)
	WorkspaceFileIdInput() *string
	WorkspaceFilePath() *string
	SetWorkspaceFilePath(val *string)
	WorkspaceFilePathInput() *string
	ZeroOpsAgentId() *string
	SetZeroOpsAgentId(val *string)
	ZeroOpsAgentIdInput() *string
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
	PutAccessControl(value interface{})
	PutProviderConfig(value *PermissionsProviderConfig)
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
	ResetAlertV2Id()
	ResetAppName()
	ResetAppSpaceId()
	ResetAuthorization()
	ResetClusterId()
	ResetClusterPolicyId()
	ResetComputePolicyId()
	ResetDashboardId()
	ResetDatabaseInstanceName()
	ResetDatabaseProjectName()
	ResetDefaultComputePolicy()
	ResetDefaultServerlessCompute()
	ResetDirectoryId()
	ResetDirectoryPath()
	ResetExperimentId()
	ResetId()
	ResetInstancePoolId()
	ResetJobId()
	ResetKnowledgeAssistantId()
	ResetNotebookId()
	ResetNotebookPath()
	ResetObjectType()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetPipelineId()
	ResetProviderConfig()
	ResetRegisteredModelId()
	ResetRepoId()
	ResetRepoPath()
	ResetServerlessComputeId()
	ResetServingEndpointId()
	ResetSqlAlertId()
	ResetSqlDashboardId()
	ResetSqlEndpointId()
	ResetSqlQueryId()
	ResetSupervisorAgentId()
	ResetVectorSearchEndpointId()
	ResetWorkspaceFileId()
	ResetWorkspaceFilePath()
	ResetZeroOpsAgentId()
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

// The jsii proxy struct for Permissions
type jsiiProxy_Permissions struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_Permissions) AccessControl() PermissionsAccessControlList {
	var returns PermissionsAccessControlList
	_jsii_.Get(
		j,
		"accessControl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AccessControlInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"accessControlInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AlertV2Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"alertV2Id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AlertV2IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"alertV2IdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AppName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"appName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AppNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"appNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AppSpaceId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"appSpaceId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AppSpaceIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"appSpaceIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Authorization() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authorization",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) AuthorizationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authorizationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ClusterId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ClusterIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ClusterPolicyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterPolicyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ClusterPolicyIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterPolicyIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ComputePolicyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computePolicyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ComputePolicyIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computePolicyIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DashboardId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dashboardId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DashboardIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dashboardIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DatabaseInstanceName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"databaseInstanceName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DatabaseInstanceNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"databaseInstanceNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DatabaseProjectName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"databaseProjectName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DatabaseProjectNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"databaseProjectNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DefaultComputePolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultComputePolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DefaultComputePolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultComputePolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DefaultServerlessCompute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultServerlessCompute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DefaultServerlessComputeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultServerlessComputeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DirectoryId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"directoryId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DirectoryIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"directoryIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DirectoryPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"directoryPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) DirectoryPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"directoryPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ExperimentId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"experimentId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ExperimentIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"experimentIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) InstancePoolId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instancePoolId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) InstancePoolIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instancePoolIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) JobId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) JobIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) KnowledgeAssistantId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"knowledgeAssistantId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) KnowledgeAssistantIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"knowledgeAssistantIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) NotebookId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"notebookId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) NotebookIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"notebookIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) NotebookPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"notebookPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) NotebookPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"notebookPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ObjectType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"objectType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ObjectTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"objectTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) PipelineId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pipelineId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) PipelineIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pipelineIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ProviderConfig() PermissionsProviderConfigOutputReference {
	var returns PermissionsProviderConfigOutputReference
	_jsii_.Get(
		j,
		"providerConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ProviderConfigInput() *PermissionsProviderConfig {
	var returns *PermissionsProviderConfig
	_jsii_.Get(
		j,
		"providerConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) RegisteredModelId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"registeredModelId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) RegisteredModelIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"registeredModelIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) RepoId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repoId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) RepoIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repoIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) RepoPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repoPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) RepoPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repoPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ServerlessComputeId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverlessComputeId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ServerlessComputeIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverlessComputeIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ServingEndpointId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"servingEndpointId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ServingEndpointIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"servingEndpointIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlAlertId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlAlertId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlAlertIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlAlertIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlDashboardId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlDashboardId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlDashboardIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlDashboardIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlEndpointId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlEndpointId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlEndpointIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlEndpointIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlQueryId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlQueryId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SqlQueryIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlQueryIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SupervisorAgentId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"supervisorAgentId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) SupervisorAgentIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"supervisorAgentIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) VectorSearchEndpointId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vectorSearchEndpointId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) VectorSearchEndpointIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vectorSearchEndpointIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) WorkspaceFileId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workspaceFileId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) WorkspaceFileIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workspaceFileIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) WorkspaceFilePath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workspaceFilePath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) WorkspaceFilePathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workspaceFilePathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ZeroOpsAgentId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"zeroOpsAgentId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Permissions) ZeroOpsAgentIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"zeroOpsAgentIdInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/permissions | databricks_permissions} Resource.
func NewPermissions(scope constructs.Construct, id *string, config *PermissionsConfig) Permissions {
	_init_.Initialize()

	if err := validateNewPermissionsParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_Permissions{}

	_jsii_.Create(
		"@cdktn/provider-databricks.permissions.Permissions",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/permissions | databricks_permissions} Resource.
func NewPermissions_Override(p Permissions, scope constructs.Construct, id *string, config *PermissionsConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.permissions.Permissions",
		[]interface{}{scope, id, config},
		p,
	)
}

func (j *jsiiProxy_Permissions)SetAlertV2Id(val *string) {
	if err := j.validateSetAlertV2IdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"alertV2Id",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetAppName(val *string) {
	if err := j.validateSetAppNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"appName",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetAppSpaceId(val *string) {
	if err := j.validateSetAppSpaceIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"appSpaceId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetAuthorization(val *string) {
	if err := j.validateSetAuthorizationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"authorization",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetClusterId(val *string) {
	if err := j.validateSetClusterIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"clusterId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetClusterPolicyId(val *string) {
	if err := j.validateSetClusterPolicyIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"clusterPolicyId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetComputePolicyId(val *string) {
	if err := j.validateSetComputePolicyIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"computePolicyId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDashboardId(val *string) {
	if err := j.validateSetDashboardIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dashboardId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDatabaseInstanceName(val *string) {
	if err := j.validateSetDatabaseInstanceNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"databaseInstanceName",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDatabaseProjectName(val *string) {
	if err := j.validateSetDatabaseProjectNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"databaseProjectName",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDefaultComputePolicy(val *string) {
	if err := j.validateSetDefaultComputePolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"defaultComputePolicy",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDefaultServerlessCompute(val *string) {
	if err := j.validateSetDefaultServerlessComputeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"defaultServerlessCompute",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDirectoryId(val *string) {
	if err := j.validateSetDirectoryIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"directoryId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetDirectoryPath(val *string) {
	if err := j.validateSetDirectoryPathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"directoryPath",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetExperimentId(val *string) {
	if err := j.validateSetExperimentIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"experimentId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetInstancePoolId(val *string) {
	if err := j.validateSetInstancePoolIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"instancePoolId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetJobId(val *string) {
	if err := j.validateSetJobIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"jobId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetKnowledgeAssistantId(val *string) {
	if err := j.validateSetKnowledgeAssistantIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"knowledgeAssistantId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetNotebookId(val *string) {
	if err := j.validateSetNotebookIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"notebookId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetNotebookPath(val *string) {
	if err := j.validateSetNotebookPathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"notebookPath",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetObjectType(val *string) {
	if err := j.validateSetObjectTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"objectType",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetPipelineId(val *string) {
	if err := j.validateSetPipelineIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"pipelineId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetRegisteredModelId(val *string) {
	if err := j.validateSetRegisteredModelIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"registeredModelId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetRepoId(val *string) {
	if err := j.validateSetRepoIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"repoId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetRepoPath(val *string) {
	if err := j.validateSetRepoPathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"repoPath",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetServerlessComputeId(val *string) {
	if err := j.validateSetServerlessComputeIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serverlessComputeId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetServingEndpointId(val *string) {
	if err := j.validateSetServingEndpointIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"servingEndpointId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetSqlAlertId(val *string) {
	if err := j.validateSetSqlAlertIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sqlAlertId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetSqlDashboardId(val *string) {
	if err := j.validateSetSqlDashboardIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sqlDashboardId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetSqlEndpointId(val *string) {
	if err := j.validateSetSqlEndpointIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sqlEndpointId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetSqlQueryId(val *string) {
	if err := j.validateSetSqlQueryIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sqlQueryId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetSupervisorAgentId(val *string) {
	if err := j.validateSetSupervisorAgentIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"supervisorAgentId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetVectorSearchEndpointId(val *string) {
	if err := j.validateSetVectorSearchEndpointIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"vectorSearchEndpointId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetWorkspaceFileId(val *string) {
	if err := j.validateSetWorkspaceFileIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"workspaceFileId",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetWorkspaceFilePath(val *string) {
	if err := j.validateSetWorkspaceFilePathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"workspaceFilePath",
		val,
	)
}

func (j *jsiiProxy_Permissions)SetZeroOpsAgentId(val *string) {
	if err := j.validateSetZeroOpsAgentIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"zeroOpsAgentId",
		val,
	)
}

// Generates CDKTN code for importing a Permissions resource upon running "cdktn plan <stack-name>".
func Permissions_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validatePermissions_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.permissions.Permissions",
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
func Permissions_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validatePermissions_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.permissions.Permissions",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func Permissions_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validatePermissions_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.permissions.Permissions",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func Permissions_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validatePermissions_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.permissions.Permissions",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func Permissions_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-databricks.permissions.Permissions",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (p *jsiiProxy_Permissions) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := p.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (p *jsiiProxy_Permissions) AddMoveTarget(moveTarget *string) {
	if err := p.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (p *jsiiProxy_Permissions) AddOverride(path *string, value interface{}) {
	if err := p.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (p *jsiiProxy_Permissions) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := p.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		p,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := p.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := p.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		p,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := p.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		p,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := p.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		p,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := p.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		p,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := p.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		p,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetStringAttribute(terraformAttribute *string) *string {
	if err := p.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		p,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := p.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		p,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		p,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := p.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (p *jsiiProxy_Permissions) InstanceFqn(key interface{}) *string {
	if err := p.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		p,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := p.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := p.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		p,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) MoveFromId(id *string) {
	if err := p.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"moveFromId",
		[]interface{}{id},
	)
}

func (p *jsiiProxy_Permissions) MoveTo(moveTarget *string, index interface{}) {
	if err := p.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (p *jsiiProxy_Permissions) MoveToId(id *string) {
	if err := p.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"moveToId",
		[]interface{}{id},
	)
}

func (p *jsiiProxy_Permissions) OverrideLogicalId(newLogicalId *string) {
	if err := p.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (p *jsiiProxy_Permissions) PutAccessControl(value interface{}) {
	if err := p.validatePutAccessControlParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putAccessControl",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_Permissions) PutProviderConfig(value *PermissionsProviderConfig) {
	if err := p.validatePutProviderConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putProviderConfig",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_Permissions) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := p.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (p *jsiiProxy_Permissions) ResetAlertV2Id() {
	_jsii_.InvokeVoid(
		p,
		"resetAlertV2Id",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetAppName() {
	_jsii_.InvokeVoid(
		p,
		"resetAppName",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetAppSpaceId() {
	_jsii_.InvokeVoid(
		p,
		"resetAppSpaceId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetAuthorization() {
	_jsii_.InvokeVoid(
		p,
		"resetAuthorization",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetClusterId() {
	_jsii_.InvokeVoid(
		p,
		"resetClusterId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetClusterPolicyId() {
	_jsii_.InvokeVoid(
		p,
		"resetClusterPolicyId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetComputePolicyId() {
	_jsii_.InvokeVoid(
		p,
		"resetComputePolicyId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetDashboardId() {
	_jsii_.InvokeVoid(
		p,
		"resetDashboardId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetDatabaseInstanceName() {
	_jsii_.InvokeVoid(
		p,
		"resetDatabaseInstanceName",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetDatabaseProjectName() {
	_jsii_.InvokeVoid(
		p,
		"resetDatabaseProjectName",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetDefaultComputePolicy() {
	_jsii_.InvokeVoid(
		p,
		"resetDefaultComputePolicy",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetDefaultServerlessCompute() {
	_jsii_.InvokeVoid(
		p,
		"resetDefaultServerlessCompute",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetDirectoryId() {
	_jsii_.InvokeVoid(
		p,
		"resetDirectoryId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetDirectoryPath() {
	_jsii_.InvokeVoid(
		p,
		"resetDirectoryPath",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetExperimentId() {
	_jsii_.InvokeVoid(
		p,
		"resetExperimentId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetId() {
	_jsii_.InvokeVoid(
		p,
		"resetId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetInstancePoolId() {
	_jsii_.InvokeVoid(
		p,
		"resetInstancePoolId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetJobId() {
	_jsii_.InvokeVoid(
		p,
		"resetJobId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetKnowledgeAssistantId() {
	_jsii_.InvokeVoid(
		p,
		"resetKnowledgeAssistantId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetNotebookId() {
	_jsii_.InvokeVoid(
		p,
		"resetNotebookId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetNotebookPath() {
	_jsii_.InvokeVoid(
		p,
		"resetNotebookPath",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetObjectType() {
	_jsii_.InvokeVoid(
		p,
		"resetObjectType",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		p,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetPipelineId() {
	_jsii_.InvokeVoid(
		p,
		"resetPipelineId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetProviderConfig() {
	_jsii_.InvokeVoid(
		p,
		"resetProviderConfig",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetRegisteredModelId() {
	_jsii_.InvokeVoid(
		p,
		"resetRegisteredModelId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetRepoId() {
	_jsii_.InvokeVoid(
		p,
		"resetRepoId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetRepoPath() {
	_jsii_.InvokeVoid(
		p,
		"resetRepoPath",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetServerlessComputeId() {
	_jsii_.InvokeVoid(
		p,
		"resetServerlessComputeId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetServingEndpointId() {
	_jsii_.InvokeVoid(
		p,
		"resetServingEndpointId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetSqlAlertId() {
	_jsii_.InvokeVoid(
		p,
		"resetSqlAlertId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetSqlDashboardId() {
	_jsii_.InvokeVoid(
		p,
		"resetSqlDashboardId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetSqlEndpointId() {
	_jsii_.InvokeVoid(
		p,
		"resetSqlEndpointId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetSqlQueryId() {
	_jsii_.InvokeVoid(
		p,
		"resetSqlQueryId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetSupervisorAgentId() {
	_jsii_.InvokeVoid(
		p,
		"resetSupervisorAgentId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetVectorSearchEndpointId() {
	_jsii_.InvokeVoid(
		p,
		"resetVectorSearchEndpointId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetWorkspaceFileId() {
	_jsii_.InvokeVoid(
		p,
		"resetWorkspaceFileId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetWorkspaceFilePath() {
	_jsii_.InvokeVoid(
		p,
		"resetWorkspaceFilePath",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) ResetZeroOpsAgentId() {
	_jsii_.InvokeVoid(
		p,
		"resetZeroOpsAgentId",
		nil, // no parameters
	)
}

func (p *jsiiProxy_Permissions) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		p,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		p,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		p,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		p,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		p,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		p,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_Permissions) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		p,
		"with",
		args,
		&returns,
	)

	return returns
}

