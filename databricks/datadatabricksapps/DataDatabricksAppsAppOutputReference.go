// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksapps

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabricksapps/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksAppsAppOutputReference interface {
	cdktn.ComplexObject
	ActiveDeployment() DataDatabricksAppsAppActiveDeploymentOutputReference
	AppStatus() DataDatabricksAppsAppAppStatusOutputReference
	BudgetPolicyId() *string
	SetBudgetPolicyId(val *string)
	BudgetPolicyIdInput() *string
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	ComputeMaxInstances() *float64
	SetComputeMaxInstances(val *float64)
	ComputeMaxInstancesInput() *float64
	ComputeMinInstances() *float64
	SetComputeMinInstances(val *float64)
	ComputeMinInstancesInput() *float64
	ComputeSize() *string
	SetComputeSize(val *string)
	ComputeSizeInput() *string
	ComputeStatus() DataDatabricksAppsAppComputeStatusOutputReference
	ComputeType() *string
	SetComputeType(val *string)
	ComputeTypeInput() *string
	CreateTime() *string
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Creator() *string
	DefaultGitSource() DataDatabricksAppsAppDefaultGitSourceOutputReference
	DefaultSourceCodePath() *string
	Description() *string
	SetDescription(val *string)
	DescriptionInput() *string
	EffectiveBudgetPolicyId() *string
	EffectiveComputeType() *string
	EffectiveResources() DataDatabricksAppsAppEffectiveResourcesList
	EffectiveUsagePolicyId() *string
	EffectiveUserApiScopes() *[]*string
	ForwardUserAccessToken() interface{}
	SetForwardUserAccessToken(val interface{})
	ForwardUserAccessTokenInput() interface{}
	// Experimental.
	Fqn() *string
	GitRepository() DataDatabricksAppsAppGitRepositoryOutputReference
	GitRepositoryInput() interface{}
	GitSource() DataDatabricksAppsAppGitSourceOutputReference
	GitSourceInput() interface{}
	Id() *string
	InternalValue() *DataDatabricksAppsApp
	SetInternalValue(val *DataDatabricksAppsApp)
	Name() *string
	SetName(val *string)
	NameInput() *string
	Oauth2AppClientId() *string
	Oauth2AppIntegrationId() *string
	PendingDeployment() DataDatabricksAppsAppPendingDeploymentOutputReference
	Resources() DataDatabricksAppsAppResourcesList
	ResourcesInput() interface{}
	ServicePrincipalClientId() *string
	ServicePrincipalId() *float64
	ServicePrincipalName() *string
	SourceCodePath() *string
	SetSourceCodePath(val *string)
	SourceCodePathInput() *string
	Space() *string
	SetSpace(val *string)
	SpaceInput() *string
	TelemetryExportDestinations() DataDatabricksAppsAppTelemetryExportDestinationsList
	TelemetryExportDestinationsInput() interface{}
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	ThumbnailUrl() *string
	Updater() *string
	UpdateTime() *string
	Url() *string
	UsagePolicyId() *string
	SetUsagePolicyId(val *string)
	UsagePolicyIdInput() *string
	UserApiScopes() *[]*string
	SetUserApiScopes(val *[]*string)
	UserApiScopesInput() *[]*string
	// Experimental.
	ComputeFqn() *string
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
	InterpolationAsList() cdktn.IResolvable
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	PutGitRepository(value *DataDatabricksAppsAppGitRepository)
	PutGitSource(value *DataDatabricksAppsAppGitSource)
	PutResources(value interface{})
	PutTelemetryExportDestinations(value interface{})
	ResetBudgetPolicyId()
	ResetComputeMaxInstances()
	ResetComputeMinInstances()
	ResetComputeSize()
	ResetComputeType()
	ResetDescription()
	ResetForwardUserAccessToken()
	ResetGitRepository()
	ResetGitSource()
	ResetResources()
	ResetSourceCodePath()
	ResetSpace()
	ResetTelemetryExportDestinations()
	ResetUsagePolicyId()
	ResetUserApiScopes()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DataDatabricksAppsAppOutputReference
type jsiiProxy_DataDatabricksAppsAppOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ActiveDeployment() DataDatabricksAppsAppActiveDeploymentOutputReference {
	var returns DataDatabricksAppsAppActiveDeploymentOutputReference
	_jsii_.Get(
		j,
		"activeDeployment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) AppStatus() DataDatabricksAppsAppAppStatusOutputReference {
	var returns DataDatabricksAppsAppAppStatusOutputReference
	_jsii_.Get(
		j,
		"appStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) BudgetPolicyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"budgetPolicyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) BudgetPolicyIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"budgetPolicyIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeMaxInstances() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"computeMaxInstances",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeMaxInstancesInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"computeMaxInstancesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeMinInstances() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"computeMinInstances",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeMinInstancesInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"computeMinInstancesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeSize() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computeSize",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeSizeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computeSizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeStatus() DataDatabricksAppsAppComputeStatusOutputReference {
	var returns DataDatabricksAppsAppComputeStatusOutputReference
	_jsii_.Get(
		j,
		"computeStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computeType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"computeTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Creator() *string {
	var returns *string
	_jsii_.Get(
		j,
		"creator",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) DefaultGitSource() DataDatabricksAppsAppDefaultGitSourceOutputReference {
	var returns DataDatabricksAppsAppDefaultGitSourceOutputReference
	_jsii_.Get(
		j,
		"defaultGitSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) DefaultSourceCodePath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultSourceCodePath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) DescriptionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"descriptionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) EffectiveBudgetPolicyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveBudgetPolicyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) EffectiveComputeType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveComputeType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) EffectiveResources() DataDatabricksAppsAppEffectiveResourcesList {
	var returns DataDatabricksAppsAppEffectiveResourcesList
	_jsii_.Get(
		j,
		"effectiveResources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) EffectiveUsagePolicyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveUsagePolicyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) EffectiveUserApiScopes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"effectiveUserApiScopes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ForwardUserAccessToken() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"forwardUserAccessToken",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ForwardUserAccessTokenInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"forwardUserAccessTokenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) GitRepository() DataDatabricksAppsAppGitRepositoryOutputReference {
	var returns DataDatabricksAppsAppGitRepositoryOutputReference
	_jsii_.Get(
		j,
		"gitRepository",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) GitRepositoryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"gitRepositoryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) GitSource() DataDatabricksAppsAppGitSourceOutputReference {
	var returns DataDatabricksAppsAppGitSourceOutputReference
	_jsii_.Get(
		j,
		"gitSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) GitSourceInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"gitSourceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) InternalValue() *DataDatabricksAppsApp {
	var returns *DataDatabricksAppsApp
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Oauth2AppClientId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauth2AppClientId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Oauth2AppIntegrationId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauth2AppIntegrationId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) PendingDeployment() DataDatabricksAppsAppPendingDeploymentOutputReference {
	var returns DataDatabricksAppsAppPendingDeploymentOutputReference
	_jsii_.Get(
		j,
		"pendingDeployment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Resources() DataDatabricksAppsAppResourcesList {
	var returns DataDatabricksAppsAppResourcesList
	_jsii_.Get(
		j,
		"resources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ResourcesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"resourcesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ServicePrincipalClientId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"servicePrincipalClientId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ServicePrincipalId() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"servicePrincipalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ServicePrincipalName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"servicePrincipalName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) SourceCodePath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sourceCodePath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) SourceCodePathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sourceCodePathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Space() *string {
	var returns *string
	_jsii_.Get(
		j,
		"space",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) SpaceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) TelemetryExportDestinations() DataDatabricksAppsAppTelemetryExportDestinationsList {
	var returns DataDatabricksAppsAppTelemetryExportDestinationsList
	_jsii_.Get(
		j,
		"telemetryExportDestinations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) TelemetryExportDestinationsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"telemetryExportDestinationsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) ThumbnailUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"thumbnailUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Updater() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updater",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) Url() *string {
	var returns *string
	_jsii_.Get(
		j,
		"url",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) UsagePolicyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"usagePolicyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) UsagePolicyIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"usagePolicyIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) UserApiScopes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"userApiScopes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference) UserApiScopesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"userApiScopesInput",
		&returns,
	)
	return returns
}


func NewDataDatabricksAppsAppOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) DataDatabricksAppsAppOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksAppsAppOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksAppsAppOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksApps.DataDatabricksAppsAppOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewDataDatabricksAppsAppOutputReference_Override(d DataDatabricksAppsAppOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksApps.DataDatabricksAppsAppOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetBudgetPolicyId(val *string) {
	if err := j.validateSetBudgetPolicyIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"budgetPolicyId",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetComputeMaxInstances(val *float64) {
	if err := j.validateSetComputeMaxInstancesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"computeMaxInstances",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetComputeMinInstances(val *float64) {
	if err := j.validateSetComputeMinInstancesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"computeMinInstances",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetComputeSize(val *string) {
	if err := j.validateSetComputeSizeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"computeSize",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetComputeType(val *string) {
	if err := j.validateSetComputeTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"computeType",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetDescription(val *string) {
	if err := j.validateSetDescriptionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetForwardUserAccessToken(val interface{}) {
	if err := j.validateSetForwardUserAccessTokenParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"forwardUserAccessToken",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetInternalValue(val *DataDatabricksAppsApp) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetSourceCodePath(val *string) {
	if err := j.validateSetSourceCodePathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sourceCodePath",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetSpace(val *string) {
	if err := j.validateSetSpaceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"space",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetUsagePolicyId(val *string) {
	if err := j.validateSetUsagePolicyIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"usagePolicyId",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAppsAppOutputReference)SetUserApiScopes(val *[]*string) {
	if err := j.validateSetUserApiScopesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"userApiScopes",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) PutGitRepository(value *DataDatabricksAppsAppGitRepository) {
	if err := d.validatePutGitRepositoryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putGitRepository",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) PutGitSource(value *DataDatabricksAppsAppGitSource) {
	if err := d.validatePutGitSourceParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putGitSource",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) PutResources(value interface{}) {
	if err := d.validatePutResourcesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putResources",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) PutTelemetryExportDestinations(value interface{}) {
	if err := d.validatePutTelemetryExportDestinationsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTelemetryExportDestinations",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetBudgetPolicyId() {
	_jsii_.InvokeVoid(
		d,
		"resetBudgetPolicyId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetComputeMaxInstances() {
	_jsii_.InvokeVoid(
		d,
		"resetComputeMaxInstances",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetComputeMinInstances() {
	_jsii_.InvokeVoid(
		d,
		"resetComputeMinInstances",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetComputeSize() {
	_jsii_.InvokeVoid(
		d,
		"resetComputeSize",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetComputeType() {
	_jsii_.InvokeVoid(
		d,
		"resetComputeType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetDescription() {
	_jsii_.InvokeVoid(
		d,
		"resetDescription",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetForwardUserAccessToken() {
	_jsii_.InvokeVoid(
		d,
		"resetForwardUserAccessToken",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetGitRepository() {
	_jsii_.InvokeVoid(
		d,
		"resetGitRepository",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetGitSource() {
	_jsii_.InvokeVoid(
		d,
		"resetGitSource",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetResources() {
	_jsii_.InvokeVoid(
		d,
		"resetResources",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetSourceCodePath() {
	_jsii_.InvokeVoid(
		d,
		"resetSourceCodePath",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetSpace() {
	_jsii_.InvokeVoid(
		d,
		"resetSpace",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetTelemetryExportDestinations() {
	_jsii_.InvokeVoid(
		d,
		"resetTelemetryExportDestinations",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetUsagePolicyId() {
	_jsii_.InvokeVoid(
		d,
		"resetUsagePolicyId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ResetUserApiScopes() {
	_jsii_.InvokeVoid(
		d,
		"resetUserApiScopes",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := d.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAppsAppOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

