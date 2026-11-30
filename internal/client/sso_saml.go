package infisicalclient

import (
	"net/http"
	"terraform-provider-infisical/internal/errors"
)

const (
	operationGetSamlConfig    = "CallGetSamlConfig"
	operationCreateSamlConfig = "CallCreateSamlConfig"
	operationUpdateSamlConfig = "CallUpdateSamlConfig"
	operationDeleteSamlConfig = "CallDeleteSamlConfig"
)

const samlConfigPath = "api/v1/sso/saml/config"

func (client Client) GetSamlConfig() (SamlConfig, error) {
	var responseData SamlConfig
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		Get(samlConfigPath)

	if err != nil {
		return SamlConfig{}, errors.NewGenericRequestError(operationGetSamlConfig, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return SamlConfig{}, ErrNotFound
	}

	if response.IsError() {
		return SamlConfig{}, errors.NewAPIErrorWithResponse(operationGetSamlConfig, response, nil)
	}

	return responseData, nil
}

func (client Client) CreateSamlConfig(request SamlConfigRequest) error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		SetBody(request).
		Post(samlConfigPath)

	if err != nil {
		return errors.NewGenericRequestError(operationCreateSamlConfig, err)
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationCreateSamlConfig, response, nil)
	}

	return nil
}

func (client Client) UpdateSamlConfig(request SamlConfigRequest) error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		SetBody(request).
		Patch(samlConfigPath)

	if err != nil {
		return errors.NewGenericRequestError(operationUpdateSamlConfig, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return ErrNotFound
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationUpdateSamlConfig, response, nil)
	}

	return nil
}

func (client Client) DeleteSamlConfig() error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		Delete(samlConfigPath)

	if err != nil {
		return errors.NewGenericRequestError(operationDeleteSamlConfig, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return ErrNotFound
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationDeleteSamlConfig, response, nil)
	}

	return nil
}
