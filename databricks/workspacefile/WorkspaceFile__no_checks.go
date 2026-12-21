// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package workspacefile

// Building without runtime type checking enabled, so all the below just return nil

func (w *jsiiProxy_WorkspaceFile) validateAddDependsOnParameters(dependency cdktn.ITerraformDependable) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateAddMoveTargetParameters(moveTarget *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateImportFromParameters(id *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateInstanceFqnParameters(key interface{}) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateMarkWriteOnlyAttributeParameters(value interface{}) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateMoveFromIdParameters(id *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateMoveToParameters(moveTarget *string, index interface{}) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateMoveToIdParameters(id *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validatePutProviderConfigParameters(value *WorkspaceFileProviderConfig) error {
	return nil
}

func (w *jsiiProxy_WorkspaceFile) validateRegisterProviderFeatureUsageParameters(feature cdktn.ProviderFeature) error {
	return nil
}

func validateWorkspaceFile_GenerateConfigForImportParameters(scope constructs.Construct, importToId *string, importFromId *string) error {
	return nil
}

func validateWorkspaceFile_IsConstructParameters(x interface{}) error {
	return nil
}

func validateWorkspaceFile_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func validateWorkspaceFile_IsTerraformResourceParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetConnectionParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetContentBase64Parameters(val *string) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetIdParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetLifecycleParameters(val *cdktn.TerraformResourceLifecycle) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetMd5Parameters(val *string) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetObjectIdParameters(val *float64) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetPathParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetProvisionersParameters(val *[]interface{}) error {
	return nil
}

func (j *jsiiProxy_WorkspaceFile) validateSetSourceParameters(val *string) error {
	return nil
}

func validateNewWorkspaceFileParameters(scope constructs.Construct, id *string, config *WorkspaceFileConfig) error {
	return nil
}

