package infisicalclient

import (
	"fmt"
	"net/http"
	"terraform-provider-infisical/internal/errors"
)

const (
	operationAddGroupMachineIdentity    = "CallAddGroupMachineIdentity"
	operationListGroupMachineIdentities = "CallListGroupMachineIdentities"
	operationRemoveGroupMachineIdentity = "CallRemoveGroupMachineIdentity"
)

func (client Client) AddGroupMachineIdentity(request AddGroupMachineIdentityRequest) (AddGroupMachineIdentityResponse, error) {
	var responseData AddGroupMachineIdentityResponse
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		Post(fmt.Sprintf("api/v1/groups/%s/machine-identities/%s", request.GroupID, request.IdentityID))

	if err != nil {
		return AddGroupMachineIdentityResponse{}, errors.NewGenericRequestError(operationAddGroupMachineIdentity, err)
	}

	if response.IsError() {
		return AddGroupMachineIdentityResponse{}, errors.NewAPIErrorWithResponse(operationAddGroupMachineIdentity, response, nil)
	}

	return responseData, nil
}

// ListGroupMachineIdentities returns the machine identities of the group.
// The endpoint lists every machine identity of the organization, ten per page
// by default and sorted by name, so the request only asks for the members of
// the group and reads every page: with only the first page, a member whose
// name sorts after the first ten identities of the organization looks absent.
func (client Client) ListGroupMachineIdentities(request ListGroupMachineIdentitiesRequest) (ListGroupMachineIdentitiesResponse, error) {
	const pageSize = 100
	const filterAssignedMachineIdentities = "assignedMachineIdentities"
	var all ListGroupMachineIdentitiesResponse

	for offset := 0; ; offset += pageSize {
		var responseData ListGroupMachineIdentitiesResponse
		response, err := client.Config.HttpClient.
			R().
			SetResult(&responseData).
			SetHeader("User-Agent", USER_AGENT).
			SetQueryParams(map[string]string{
				"limit":  fmt.Sprintf("%d", pageSize),
				"offset": fmt.Sprintf("%d", offset),
				"filter": filterAssignedMachineIdentities,
			}).
			Get(fmt.Sprintf("api/v1/groups/%s/machine-identities", request.GroupID))

		if err != nil {
			return ListGroupMachineIdentitiesResponse{}, errors.NewGenericRequestError(operationListGroupMachineIdentities, err)
		}

		if response.StatusCode() == http.StatusNotFound {
			return ListGroupMachineIdentitiesResponse{}, ErrNotFound
		}

		if response.IsError() {
			return ListGroupMachineIdentitiesResponse{}, errors.NewAPIErrorWithResponse(operationListGroupMachineIdentities, response, nil)
		}

		all.MachineIdentities = append(all.MachineIdentities, responseData.MachineIdentities...)
		all.TotalCount = responseData.TotalCount

		if len(responseData.MachineIdentities) == 0 || offset+pageSize >= responseData.TotalCount {
			return all, nil
		}
	}
}

func (client Client) RemoveGroupMachineIdentity(request RemoveGroupMachineIdentityRequest) (RemoveGroupMachineIdentityResponse, error) {
	var responseData RemoveGroupMachineIdentityResponse
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		Delete(fmt.Sprintf("api/v1/groups/%s/machine-identities/%s", request.GroupID, request.IdentityID))

	if response.StatusCode() == http.StatusNotFound {
		return RemoveGroupMachineIdentityResponse{}, ErrNotFound
	}

	if err != nil {
		return RemoveGroupMachineIdentityResponse{}, errors.NewGenericRequestError(operationRemoveGroupMachineIdentity, err)
	}

	if response.IsError() {
		return RemoveGroupMachineIdentityResponse{}, errors.NewAPIErrorWithResponse(operationRemoveGroupMachineIdentity, response, nil)
	}

	return responseData, nil
}
