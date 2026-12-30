// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/lakewatchdatasource/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource | databricks_lakewatch_datasource}.
type LakewatchDatasource interface {
	cdktn.TerraformResource
	Annotations() *map[string]*string
	SetAnnotations(val *map[string]*string)
	AnnotationsInput() *map[string]*string
	Autoloader() LakewatchDatasourceAutoloaderOutputReference
	AutoloaderInput() interface{}
	CatalogName() *string
	SetCatalogName(val *string)
	CatalogNameInput() *string
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	ComputeMode() *string
	SetComputeMode(val *string)
	ComputeModeInput() *string
	ComputeWorkspaceId() *string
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
	CreatedBy() LakewatchDatasourceCreatedByOutputReference
	CreateTime() *string
	DatasourceId() *string
	DatasourceName() *string
	SetDatasourceName(val *string)
	DatasourceNameInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	Description() *string
	SetDescription(val *string)
	DescriptionInput() *string
	EffectiveCatalogName() *string
	EffectiveDatasourceName() *string
	EffectiveEventRecoveryQueue() LakewatchDatasourceEffectiveEventRecoveryQueueOutputReference
	EffectiveHealthChecks() LakewatchDatasourceEffectiveHealthChecksOutputReference
	EffectiveRunAsPrincipal() *string
	EffectiveSchemaName() *string
	Etag() *string
	EventRecoveryQueue() LakewatchDatasourceEventRecoveryQueueOutputReference
	EventRecoveryQueueInput() interface{}
	ExistingTable() LakewatchDatasourceExistingTableOutputReference
	ExistingTableInput() interface{}
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	HealthChecks() LakewatchDatasourceHealthChecksOutputReference
	HealthChecksInput() interface{}
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Name() *string
	// The tree node.
	Node() constructs.Node
	Owner() LakewatchDatasourceOwnerOutputReference
	Parsers() LakewatchDatasourceParsersList
	ParsersInput() interface{}
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	ProviderConfig() LakewatchDatasourceProviderConfigOutputReference
	ProviderConfigInput() interface{}
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	RunAsPrincipal() *string
	SetRunAsPrincipal(val *string)
	RunAsPrincipalInput() *string
	Schedule() LakewatchDatasourceScheduleOutputReference
	ScheduleInput() interface{}
	SchemaName() *string
	SetSchemaName(val *string)
	SchemaNameInput() *string
	Status() LakewatchDatasourceStatusOutputReference
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	UnityCatalogConnection() LakewatchDatasourceUnityCatalogConnectionOutputReference
	UnityCatalogConnectionInput() interface{}
	UpdatedBy() LakewatchDatasourceUpdatedByOutputReference
	UpdateTime() *string
	Version() *float64
	WarehouseId() *string
	SetWarehouseId(val *string)
	WarehouseIdInput() *string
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
	PutAutoloader(value *LakewatchDatasourceAutoloader)
	PutEventRecoveryQueue(value *LakewatchDatasourceEventRecoveryQueue)
	PutExistingTable(value *LakewatchDatasourceExistingTable)
	PutHealthChecks(value *LakewatchDatasourceHealthChecks)
	PutParsers(value interface{})
	PutProviderConfig(value *LakewatchDatasourceProviderConfig)
	PutSchedule(value *LakewatchDatasourceSchedule)
	PutUnityCatalogConnection(value *LakewatchDatasourceUnityCatalogConnection)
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
	ResetAnnotations()
	ResetAutoloader()
	ResetComputeMode()
	ResetDescription()
	ResetEventRecoveryQueue()
	ResetExistingTable()
	ResetHealthChecks()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetParsers()
	ResetProviderConfig()
	ResetRunAsPrincipal()
	ResetUnityCatalogConnection()
	ResetWarehouseId()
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

// The jsii proxy struct for LakewatchDatasource
type jsiiProxy_LakewatchDatasource struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_LakewatchDatasource) Annotations() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"annotations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) AnnotationsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"annotationsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Autoloader() LakewatchDatasourceAutoloaderOutputReference {
	var returns LakewatchDatasourceAutoloaderOutputReference
	_jsii_.Get(
		j,
		"autoloader",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) AutoloaderInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"autoloaderInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) CatalogName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"catalogName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) CatalogNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"catalogNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ComputeMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computeMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ComputeModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computeModeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ComputeWorkspaceId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computeWorkspaceId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) CreatedBy() LakewatchDatasourceCreatedByOutputReference {
	var returns LakewatchDatasourceCreatedByOutputReference
	_jsii_.Get(
		j,
		"createdBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) DatasourceId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"datasourceId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) DatasourceName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"datasourceName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) DatasourceNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"datasourceNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) DescriptionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"descriptionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EffectiveCatalogName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveCatalogName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EffectiveDatasourceName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveDatasourceName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EffectiveEventRecoveryQueue() LakewatchDatasourceEffectiveEventRecoveryQueueOutputReference {
	var returns LakewatchDatasourceEffectiveEventRecoveryQueueOutputReference
	_jsii_.Get(
		j,
		"effectiveEventRecoveryQueue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EffectiveHealthChecks() LakewatchDatasourceEffectiveHealthChecksOutputReference {
	var returns LakewatchDatasourceEffectiveHealthChecksOutputReference
	_jsii_.Get(
		j,
		"effectiveHealthChecks",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EffectiveRunAsPrincipal() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveRunAsPrincipal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EffectiveSchemaName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveSchemaName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Etag() *string {
	var returns *string
	_jsii_.Get(
		j,
		"etag",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EventRecoveryQueue() LakewatchDatasourceEventRecoveryQueueOutputReference {
	var returns LakewatchDatasourceEventRecoveryQueueOutputReference
	_jsii_.Get(
		j,
		"eventRecoveryQueue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) EventRecoveryQueueInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventRecoveryQueueInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ExistingTable() LakewatchDatasourceExistingTableOutputReference {
	var returns LakewatchDatasourceExistingTableOutputReference
	_jsii_.Get(
		j,
		"existingTable",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ExistingTableInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"existingTableInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) HealthChecks() LakewatchDatasourceHealthChecksOutputReference {
	var returns LakewatchDatasourceHealthChecksOutputReference
	_jsii_.Get(
		j,
		"healthChecks",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) HealthChecksInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"healthChecksInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Owner() LakewatchDatasourceOwnerOutputReference {
	var returns LakewatchDatasourceOwnerOutputReference
	_jsii_.Get(
		j,
		"owner",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Parsers() LakewatchDatasourceParsersList {
	var returns LakewatchDatasourceParsersList
	_jsii_.Get(
		j,
		"parsers",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ParsersInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"parsersInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ProviderConfig() LakewatchDatasourceProviderConfigOutputReference {
	var returns LakewatchDatasourceProviderConfigOutputReference
	_jsii_.Get(
		j,
		"providerConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ProviderConfigInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"providerConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) RunAsPrincipal() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runAsPrincipal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) RunAsPrincipalInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runAsPrincipalInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Schedule() LakewatchDatasourceScheduleOutputReference {
	var returns LakewatchDatasourceScheduleOutputReference
	_jsii_.Get(
		j,
		"schedule",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) ScheduleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"scheduleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) SchemaName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"schemaName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) SchemaNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"schemaNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Status() LakewatchDatasourceStatusOutputReference {
	var returns LakewatchDatasourceStatusOutputReference
	_jsii_.Get(
		j,
		"status",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) UnityCatalogConnection() LakewatchDatasourceUnityCatalogConnectionOutputReference {
	var returns LakewatchDatasourceUnityCatalogConnectionOutputReference
	_jsii_.Get(
		j,
		"unityCatalogConnection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) UnityCatalogConnectionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"unityCatalogConnectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) UpdatedBy() LakewatchDatasourceUpdatedByOutputReference {
	var returns LakewatchDatasourceUpdatedByOutputReference
	_jsii_.Get(
		j,
		"updatedBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) Version() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"version",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) WarehouseId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"warehouseId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasource) WarehouseIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"warehouseIdInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource | databricks_lakewatch_datasource} Resource.
func NewLakewatchDatasource(scope constructs.Construct, id *string, config *LakewatchDatasourceConfig) LakewatchDatasource {
	_init_.Initialize()

	if err := validateNewLakewatchDatasourceParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_LakewatchDatasource{}

	_jsii_.Create(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasource",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource | databricks_lakewatch_datasource} Resource.
func NewLakewatchDatasource_Override(l LakewatchDatasource, scope constructs.Construct, id *string, config *LakewatchDatasourceConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasource",
		[]interface{}{scope, id, config},
		l,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetAnnotations(val *map[string]*string) {
	if err := j.validateSetAnnotationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"annotations",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetCatalogName(val *string) {
	if err := j.validateSetCatalogNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"catalogName",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetComputeMode(val *string) {
	if err := j.validateSetComputeModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"computeMode",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetDatasourceName(val *string) {
	if err := j.validateSetDatasourceNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"datasourceName",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetDescription(val *string) {
	if err := j.validateSetDescriptionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetRunAsPrincipal(val *string) {
	if err := j.validateSetRunAsPrincipalParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"runAsPrincipal",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetSchemaName(val *string) {
	if err := j.validateSetSchemaNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"schemaName",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasource)SetWarehouseId(val *string) {
	if err := j.validateSetWarehouseIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"warehouseId",
		val,
	)
}

// Generates CDKTN code for importing a LakewatchDatasource resource upon running "cdktn plan <stack-name>".
func LakewatchDatasource_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateLakewatchDatasource_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasource",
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
func LakewatchDatasource_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateLakewatchDatasource_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasource",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func LakewatchDatasource_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateLakewatchDatasource_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasource",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func LakewatchDatasource_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateLakewatchDatasource_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasource",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func LakewatchDatasource_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasource",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (l *jsiiProxy_LakewatchDatasource) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := l.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (l *jsiiProxy_LakewatchDatasource) AddMoveTarget(moveTarget *string) {
	if err := l.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (l *jsiiProxy_LakewatchDatasource) AddOverride(path *string, value interface{}) {
	if err := l.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := l.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		l,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := l.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		l,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := l.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		l,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := l.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		l,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := l.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		l,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := l.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		l,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := l.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		l,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetStringAttribute(terraformAttribute *string) *string {
	if err := l.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		l,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := l.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		l,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		l,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := l.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (l *jsiiProxy_LakewatchDatasource) InstanceFqn(key interface{}) *string {
	if err := l.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		l,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := l.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		l,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := l.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		l,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) MoveFromId(id *string) {
	if err := l.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"moveFromId",
		[]interface{}{id},
	)
}

func (l *jsiiProxy_LakewatchDatasource) MoveTo(moveTarget *string, index interface{}) {
	if err := l.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (l *jsiiProxy_LakewatchDatasource) MoveToId(id *string) {
	if err := l.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"moveToId",
		[]interface{}{id},
	)
}

func (l *jsiiProxy_LakewatchDatasource) OverrideLogicalId(newLogicalId *string) {
	if err := l.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutAutoloader(value *LakewatchDatasourceAutoloader) {
	if err := l.validatePutAutoloaderParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putAutoloader",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutEventRecoveryQueue(value *LakewatchDatasourceEventRecoveryQueue) {
	if err := l.validatePutEventRecoveryQueueParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putEventRecoveryQueue",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutExistingTable(value *LakewatchDatasourceExistingTable) {
	if err := l.validatePutExistingTableParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putExistingTable",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutHealthChecks(value *LakewatchDatasourceHealthChecks) {
	if err := l.validatePutHealthChecksParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putHealthChecks",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutParsers(value interface{}) {
	if err := l.validatePutParsersParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putParsers",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutProviderConfig(value *LakewatchDatasourceProviderConfig) {
	if err := l.validatePutProviderConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putProviderConfig",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutSchedule(value *LakewatchDatasourceSchedule) {
	if err := l.validatePutScheduleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putSchedule",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) PutUnityCatalogConnection(value *LakewatchDatasourceUnityCatalogConnection) {
	if err := l.validatePutUnityCatalogConnectionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putUnityCatalogConnection",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasource) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := l.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetAnnotations() {
	_jsii_.InvokeVoid(
		l,
		"resetAnnotations",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetAutoloader() {
	_jsii_.InvokeVoid(
		l,
		"resetAutoloader",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetComputeMode() {
	_jsii_.InvokeVoid(
		l,
		"resetComputeMode",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetDescription() {
	_jsii_.InvokeVoid(
		l,
		"resetDescription",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetEventRecoveryQueue() {
	_jsii_.InvokeVoid(
		l,
		"resetEventRecoveryQueue",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetExistingTable() {
	_jsii_.InvokeVoid(
		l,
		"resetExistingTable",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetHealthChecks() {
	_jsii_.InvokeVoid(
		l,
		"resetHealthChecks",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		l,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetParsers() {
	_jsii_.InvokeVoid(
		l,
		"resetParsers",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetProviderConfig() {
	_jsii_.InvokeVoid(
		l,
		"resetProviderConfig",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetRunAsPrincipal() {
	_jsii_.InvokeVoid(
		l,
		"resetRunAsPrincipal",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetUnityCatalogConnection() {
	_jsii_.InvokeVoid(
		l,
		"resetUnityCatalogConnection",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) ResetWarehouseId() {
	_jsii_.InvokeVoid(
		l,
		"resetWarehouseId",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasource) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		l,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		l,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		l,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		l,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		l,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		l,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasource) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		l,
		"with",
		args,
		&returns,
	)

	return returns
}

