package infisicalclient

import (
	"fmt"
	"net/http"
	"terraform-provider-infisical/internal/errors"
)

const (
	operationCreateOrgIdentityMembership = "CallCreateOrgIdentityMembership"
	operationGetOrgIdentityMembership    = "CallGetOrgIdentityMembership"
	operationUpdateOrgIdentityMembership = "CallUpdateOrgIdentityMembership"
	operationDeleteOrgIdentityMembership = "CallDeleteOrgIdentityMembership"
)

// The API answers with the bare membership (id, orgId, identityId), so only ID is set on the
// result. Get the membership for its roles and identity.
func (client Client) CreateOrgIdentityMembership(request CreateOrgIdentityMembershipRequest) (OrgIdentityMembership, error) {
	var responseData OrgIdentityMembershipResponse
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		SetBody(request).
		Post(fmt.Sprintf("api/v1/organization/identity-memberships/%s", request.IdentityID))

	if err != nil {
		return OrgIdentityMembership{}, errors.NewGenericRequestError(operationCreateOrgIdentityMembership, err)
	}

	if response.IsError() {
		return OrgIdentityMembership{}, errors.NewAPIErrorWithResponse(operationCreateOrgIdentityMembership, response, nil)
	}

	return responseData.IdentityMembership, nil
}

func (client Client) GetOrgIdentityMembership(identityID string) (OrgIdentityMembership, error) {
	var responseData OrgIdentityMembershipResponse
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		Get(fmt.Sprintf("api/v1/organization/identity-memberships/%s", identityID))

	if err != nil {
		return OrgIdentityMembership{}, errors.NewGenericRequestError(operationGetOrgIdentityMembership, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return OrgIdentityMembership{}, ErrNotFound
	}

	if response.IsError() {
		return OrgIdentityMembership{}, errors.NewAPIErrorWithResponse(operationGetOrgIdentityMembership, response, nil)
	}

	return responseData.IdentityMembership, nil
}

// Replaces the whole role set. As with create, only ID is set on the result.
func (client Client) UpdateOrgIdentityMembership(request UpdateOrgIdentityMembershipRequest) (OrgIdentityMembership, error) {
	var responseData OrgIdentityMembershipResponse
	response, err := client.Config.HttpClient.
		R().
		SetResult(&responseData).
		SetHeader("User-Agent", USER_AGENT).
		SetBody(request).
		Patch(fmt.Sprintf("api/v1/organization/identity-memberships/%s", request.IdentityID))

	if err != nil {
		return OrgIdentityMembership{}, errors.NewGenericRequestError(operationUpdateOrgIdentityMembership, err)
	}

	if response.IsError() {
		return OrgIdentityMembership{}, errors.NewAPIErrorWithResponse(operationUpdateOrgIdentityMembership, response, nil)
	}

	return responseData.IdentityMembership, nil
}

// A 404 means the identity is gone or isn't linked to this org.
func (client Client) DeleteOrgIdentityMembership(identityID string) error {
	response, err := client.Config.HttpClient.
		R().
		SetHeader("User-Agent", USER_AGENT).
		Delete(fmt.Sprintf("api/v1/organization/identity-memberships/%s", identityID))

	if err != nil {
		return errors.NewGenericRequestError(operationDeleteOrgIdentityMembership, err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return ErrNotFound
	}

	if response.IsError() {
		return errors.NewAPIErrorWithResponse(operationDeleteOrgIdentityMembership, response, nil)
	}

	return nil
}
