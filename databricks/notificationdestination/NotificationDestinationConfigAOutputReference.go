// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationdestination

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/notificationdestination/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type NotificationDestinationConfigAOutputReference interface {
	cdktn.ComplexObject
	Asana() NotificationDestinationConfigAsanaOutputReference
	AsanaInput() *NotificationDestinationConfigAsana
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
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	DatabricksAppSlack() NotificationDestinationConfigDatabricksAppSlackOutputReference
	DatabricksAppSlackInput() *NotificationDestinationConfigDatabricksAppSlack
	DatabricksAppTeams() NotificationDestinationConfigDatabricksAppTeamsOutputReference
	DatabricksAppTeamsInput() *NotificationDestinationConfigDatabricksAppTeams
	Email() NotificationDestinationConfigEmailOutputReference
	EmailInput() *NotificationDestinationConfigEmail
	EventBridge() NotificationDestinationConfigEventBridgeOutputReference
	EventBridgeInput() *NotificationDestinationConfigEventBridge
	// Experimental.
	Fqn() *string
	GenericWebhook() NotificationDestinationConfigGenericWebhookOutputReference
	GenericWebhookInput() *NotificationDestinationConfigGenericWebhook
	InternalValue() *NotificationDestinationConfigA
	SetInternalValue(val *NotificationDestinationConfigA)
	MicrosoftTeams() NotificationDestinationConfigMicrosoftTeamsOutputReference
	MicrosoftTeamsInput() *NotificationDestinationConfigMicrosoftTeams
	Pagerduty() NotificationDestinationConfigPagerdutyOutputReference
	PagerdutyInput() *NotificationDestinationConfigPagerduty
	ServiceNow() NotificationDestinationConfigServiceNowOutputReference
	ServiceNowInput() *NotificationDestinationConfigServiceNow
	Slack() NotificationDestinationConfigSlackOutputReference
	SlackInput() *NotificationDestinationConfigSlack
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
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
	PutAsana(value *NotificationDestinationConfigAsana)
	PutDatabricksAppSlack(value *NotificationDestinationConfigDatabricksAppSlack)
	PutDatabricksAppTeams(value *NotificationDestinationConfigDatabricksAppTeams)
	PutEmail(value *NotificationDestinationConfigEmail)
	PutEventBridge(value *NotificationDestinationConfigEventBridge)
	PutGenericWebhook(value *NotificationDestinationConfigGenericWebhook)
	PutMicrosoftTeams(value *NotificationDestinationConfigMicrosoftTeams)
	PutPagerduty(value *NotificationDestinationConfigPagerduty)
	PutServiceNow(value *NotificationDestinationConfigServiceNow)
	PutSlack(value *NotificationDestinationConfigSlack)
	ResetAsana()
	ResetDatabricksAppSlack()
	ResetDatabricksAppTeams()
	ResetEmail()
	ResetEventBridge()
	ResetGenericWebhook()
	ResetMicrosoftTeams()
	ResetPagerduty()
	ResetServiceNow()
	ResetSlack()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for NotificationDestinationConfigAOutputReference
type jsiiProxy_NotificationDestinationConfigAOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) Asana() NotificationDestinationConfigAsanaOutputReference {
	var returns NotificationDestinationConfigAsanaOutputReference
	_jsii_.Get(
		j,
		"asana",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) AsanaInput() *NotificationDestinationConfigAsana {
	var returns *NotificationDestinationConfigAsana
	_jsii_.Get(
		j,
		"asanaInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) DatabricksAppSlack() NotificationDestinationConfigDatabricksAppSlackOutputReference {
	var returns NotificationDestinationConfigDatabricksAppSlackOutputReference
	_jsii_.Get(
		j,
		"databricksAppSlack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) DatabricksAppSlackInput() *NotificationDestinationConfigDatabricksAppSlack {
	var returns *NotificationDestinationConfigDatabricksAppSlack
	_jsii_.Get(
		j,
		"databricksAppSlackInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) DatabricksAppTeams() NotificationDestinationConfigDatabricksAppTeamsOutputReference {
	var returns NotificationDestinationConfigDatabricksAppTeamsOutputReference
	_jsii_.Get(
		j,
		"databricksAppTeams",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) DatabricksAppTeamsInput() *NotificationDestinationConfigDatabricksAppTeams {
	var returns *NotificationDestinationConfigDatabricksAppTeams
	_jsii_.Get(
		j,
		"databricksAppTeamsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) Email() NotificationDestinationConfigEmailOutputReference {
	var returns NotificationDestinationConfigEmailOutputReference
	_jsii_.Get(
		j,
		"email",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) EmailInput() *NotificationDestinationConfigEmail {
	var returns *NotificationDestinationConfigEmail
	_jsii_.Get(
		j,
		"emailInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) EventBridge() NotificationDestinationConfigEventBridgeOutputReference {
	var returns NotificationDestinationConfigEventBridgeOutputReference
	_jsii_.Get(
		j,
		"eventBridge",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) EventBridgeInput() *NotificationDestinationConfigEventBridge {
	var returns *NotificationDestinationConfigEventBridge
	_jsii_.Get(
		j,
		"eventBridgeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) GenericWebhook() NotificationDestinationConfigGenericWebhookOutputReference {
	var returns NotificationDestinationConfigGenericWebhookOutputReference
	_jsii_.Get(
		j,
		"genericWebhook",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) GenericWebhookInput() *NotificationDestinationConfigGenericWebhook {
	var returns *NotificationDestinationConfigGenericWebhook
	_jsii_.Get(
		j,
		"genericWebhookInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) InternalValue() *NotificationDestinationConfigA {
	var returns *NotificationDestinationConfigA
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) MicrosoftTeams() NotificationDestinationConfigMicrosoftTeamsOutputReference {
	var returns NotificationDestinationConfigMicrosoftTeamsOutputReference
	_jsii_.Get(
		j,
		"microsoftTeams",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) MicrosoftTeamsInput() *NotificationDestinationConfigMicrosoftTeams {
	var returns *NotificationDestinationConfigMicrosoftTeams
	_jsii_.Get(
		j,
		"microsoftTeamsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) Pagerduty() NotificationDestinationConfigPagerdutyOutputReference {
	var returns NotificationDestinationConfigPagerdutyOutputReference
	_jsii_.Get(
		j,
		"pagerduty",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) PagerdutyInput() *NotificationDestinationConfigPagerduty {
	var returns *NotificationDestinationConfigPagerduty
	_jsii_.Get(
		j,
		"pagerdutyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) ServiceNow() NotificationDestinationConfigServiceNowOutputReference {
	var returns NotificationDestinationConfigServiceNowOutputReference
	_jsii_.Get(
		j,
		"serviceNow",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) ServiceNowInput() *NotificationDestinationConfigServiceNow {
	var returns *NotificationDestinationConfigServiceNow
	_jsii_.Get(
		j,
		"serviceNowInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) Slack() NotificationDestinationConfigSlackOutputReference {
	var returns NotificationDestinationConfigSlackOutputReference
	_jsii_.Get(
		j,
		"slack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) SlackInput() *NotificationDestinationConfigSlack {
	var returns *NotificationDestinationConfigSlack
	_jsii_.Get(
		j,
		"slackInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewNotificationDestinationConfigAOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) NotificationDestinationConfigAOutputReference {
	_init_.Initialize()

	if err := validateNewNotificationDestinationConfigAOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_NotificationDestinationConfigAOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.notificationDestination.NotificationDestinationConfigAOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewNotificationDestinationConfigAOutputReference_Override(n NotificationDestinationConfigAOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.notificationDestination.NotificationDestinationConfigAOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		n,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference)SetInternalValue(val *NotificationDestinationConfigA) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigAOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		n,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := n.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		n,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := n.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := n.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		n,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := n.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		n,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := n.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		n,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := n.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		n,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := n.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		n,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := n.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		n,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := n.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		n,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := n.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutAsana(value *NotificationDestinationConfigAsana) {
	if err := n.validatePutAsanaParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putAsana",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutDatabricksAppSlack(value *NotificationDestinationConfigDatabricksAppSlack) {
	if err := n.validatePutDatabricksAppSlackParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putDatabricksAppSlack",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutDatabricksAppTeams(value *NotificationDestinationConfigDatabricksAppTeams) {
	if err := n.validatePutDatabricksAppTeamsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putDatabricksAppTeams",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutEmail(value *NotificationDestinationConfigEmail) {
	if err := n.validatePutEmailParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putEmail",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutEventBridge(value *NotificationDestinationConfigEventBridge) {
	if err := n.validatePutEventBridgeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putEventBridge",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutGenericWebhook(value *NotificationDestinationConfigGenericWebhook) {
	if err := n.validatePutGenericWebhookParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putGenericWebhook",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutMicrosoftTeams(value *NotificationDestinationConfigMicrosoftTeams) {
	if err := n.validatePutMicrosoftTeamsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putMicrosoftTeams",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutPagerduty(value *NotificationDestinationConfigPagerduty) {
	if err := n.validatePutPagerdutyParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putPagerduty",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutServiceNow(value *NotificationDestinationConfigServiceNow) {
	if err := n.validatePutServiceNowParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putServiceNow",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) PutSlack(value *NotificationDestinationConfigSlack) {
	if err := n.validatePutSlackParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putSlack",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetAsana() {
	_jsii_.InvokeVoid(
		n,
		"resetAsana",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetDatabricksAppSlack() {
	_jsii_.InvokeVoid(
		n,
		"resetDatabricksAppSlack",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetDatabricksAppTeams() {
	_jsii_.InvokeVoid(
		n,
		"resetDatabricksAppTeams",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetEmail() {
	_jsii_.InvokeVoid(
		n,
		"resetEmail",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetEventBridge() {
	_jsii_.InvokeVoid(
		n,
		"resetEventBridge",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetGenericWebhook() {
	_jsii_.InvokeVoid(
		n,
		"resetGenericWebhook",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetMicrosoftTeams() {
	_jsii_.InvokeVoid(
		n,
		"resetMicrosoftTeams",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetPagerduty() {
	_jsii_.InvokeVoid(
		n,
		"resetPagerduty",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetServiceNow() {
	_jsii_.InvokeVoid(
		n,
		"resetServiceNow",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ResetSlack() {
	_jsii_.InvokeVoid(
		n,
		"resetSlack",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := n.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		n,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigAOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		n,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

