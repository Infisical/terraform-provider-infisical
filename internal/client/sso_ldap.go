package infisicalclient

import (
	"fmt"
	"net/http"
	"terraform-provider-infisical/internal/errors"
)

const (
	operationGetLdapConfig      = "CallGetLdapConfig"
	operationCreateLdapConfig   = "CallCreateLdapConfig"
	operationUpdateLdapConfig   = "CallUpdateLdapConfig"
	operationDeleteLdapConfig   = "CallDeleteLdapConfig"
	operationListLdapGroupMaps  = "CallListLdapGroupMaps"
	operationCreateLdapGroupMap = "CallCreateLdapGroupMap"
	operationDeleteLdapGroupMap = "CallDeleteLdapGroupMap"
)

const ldapConfigPath = "api/v1/sso/ldap/config"

func ldapGroupMapsPath(ldapConfigID string) string {
	return fmt.Sprintf("%s/%s/group-maps", ldapConfigPath, ldapConfigID)
}

func (client Client) GetLdapConfig() (LdapConfig, error) {
	var responseData LdapConfig
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		Get(ldapConfigPath)

	if err != nil {
		return LdapConfig{}, errors.NewGenericRequestError(operationGetLdapConfig, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return LdapConfig{}, ErrNotFound
	}

	if response.IsError() {
		return LdapConfig{}, errors.NewAPIErrorWithResponse(operationGetLdapConfig, response, nil)
	}

	return responseData, nil
}

func (client Client) CreateLdapConfig(request LdapConfigRequest) error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		SetBody(request).
		Post(ldapConfigPath)

	if err != nil {
		return errors.NewGenericRequestError(operationCreateLdapConfig, err)
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationCreateLdapConfig, response, nil)
	}

	return nil
}

func (client Client) UpdateLdapConfig(request LdapConfigRequest) error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		SetBody(request).
		Patch(ldapConfigPath)

	if err != nil {
		return errors.NewGenericRequestError(operationUpdateLdapConfig, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return ErrNotFound
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationUpdateLdapConfig, response, nil)
	}

	return nil
}

func (client Client) DeleteLdapConfig() error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		Delete(ldapConfigPath)

	if err != nil {
		return errors.NewGenericRequestError(operationDeleteLdapConfig, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return ErrNotFound
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationDeleteLdapConfig, response, nil)
	}

	return nil
}

func (client Client) ListLdapGroupMaps(ldapConfigID string) ([]LdapGroupMap, error) {
	var responseData []LdapGroupMap
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		Get(ldapGroupMapsPath(ldapConfigID))

	if err != nil {
		return nil, errors.NewGenericRequestError(operationListLdapGroupMaps, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return nil, ErrNotFound
	}

	if response.IsError() {
		return nil, errors.NewAPIErrorWithResponse(operationListLdapGroupMaps, response, nil)
	}

	return responseData, nil
}

func (client Client) CreateLdapGroupMap(request CreateLdapGroupMapRequest) (LdapGroupMap, error) {
	var responseData LdapGroupMap
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		SetBody(request).
		Post(ldapGroupMapsPath(request.LdapConfigID))

	if err != nil {
		return LdapGroupMap{}, errors.NewGenericRequestError(operationCreateLdapGroupMap, err)
	}

	if response.IsError() {
		return LdapGroupMap{}, errors.NewAPIErrorWithResponse(operationCreateLdapGroupMap, response, nil)
	}

	return responseData, nil
}

func (client Client) DeleteLdapGroupMap(request DeleteLdapGroupMapRequest) error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		Delete(ldapGroupMapsPath(request.LdapConfigID) + "/" + request.GroupMapID)

	if err != nil {
		return errors.NewGenericRequestError(operationDeleteLdapGroupMap, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return ErrNotFound
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationDeleteLdapGroupMap, response, nil)
	}

	return nil
}
