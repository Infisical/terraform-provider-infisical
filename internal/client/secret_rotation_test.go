package infisicalclient

import (
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	infisicalerrors "terraform-provider-infisical/internal/errors"
)

const testRotationID = "11111111-1111-1111-1111-111111111111"

func TestRotateSecretRotationCallsRotateEndpoint(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if want := "/api/v2/secret-rotations/postgres-credentials/" + testRotationID + "/rotate-secrets"; r.URL.Path != want {
			t.Errorf("expected path %s, got %s", want, r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if len(body) != 0 {
			t.Errorf("expected no request body, got %q", body)
		}
		jsonResponse(http.StatusOK, `{"secretRotation":{"id":"`+testRotationID+`","name":"pg"}}`)(w, r)
	})

	rotation, err := client.RotateSecretRotation(RotateSecretRotationRequest{
		Provider: SecretRotationProviderPostgresCredentials,
		ID:       testRotationID,
	})
	if err != nil {
		t.Fatalf("expected the rotation to succeed, got: %v", err)
	}
	if rotation.ID != testRotationID || rotation.Name != "pg" {
		t.Errorf("expected the returned rotation to be decoded, got %+v", rotation)
	}
}

// The API serializes lastRotatedAt as an ISO 8601 date (BaseSecretRotationSchema in
// secret-rotation-v2-schemas.ts). The resource compares it to detect a rotation.
func TestGetSecretRotationByIdDecodesLastRotatedAt(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusOK,
		`{"secretRotation":{"id":"`+testRotationID+`","name":"pg","lastRotatedAt":"2026-12-17T16:19:25.123Z"}}`))

	rotation, err := client.GetSecretRotationById(GetSecretRotationByIdRequest{
		Provider: SecretRotationProviderPostgresCredentials,
		ID:       testRotationID,
	})
	if err != nil {
		t.Fatalf("expected the read to succeed, got: %v", err)
	}
	want := time.Date(2026, time.December, 17, 16, 19, 25, 123000000, time.UTC)
	if !rotation.LastRotatedAt.Equal(want) {
		t.Errorf("expected lastRotatedAt %s, got %s", want, rotation.LastRotatedAt)
	}
}

func TestRotateSecretRotationNotFound(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusNotFound,
		`{"statusCode":404,"message":"Could not find PostgreSQL Credentials Rotation with ID","error":"NotFound"}`))

	_, err := client.RotateSecretRotation(RotateSecretRotationRequest{
		Provider: SecretRotationProviderPostgresCredentials,
		ID:       testRotationID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

// The API answers 400 while another rotation holds the rotation lock (rotateSecretRotation in
// secret-rotation-v2-service.ts).
func TestRotateSecretRotationInProgress(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusBadRequest,
		`{"statusCode":400,"message":"A rotation is already in progress. Please try again shortly.","error":"BadRequest"}`))

	_, err := client.RotateSecretRotation(RotateSecretRotationRequest{
		Provider: SecretRotationProviderPostgresCredentials,
		ID:       testRotationID,
	})

	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got: %v", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", apiErr.StatusCode)
	}
	if apiErr.ErrorMessage != "A rotation is already in progress. Please try again shortly." {
		t.Errorf("expected the API message to be kept, got %q", apiErr.ErrorMessage)
	}
}

func TestDeleteSecretRotationNotFound(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusNotFound,
		`{"statusCode":404,"message":"Could not find PostgreSQL Credentials Rotation with ID","error":"NotFound"}`))

	_, err := client.DeleteSecretRotation(DeleteSecretRotationRequest{
		Provider: SecretRotationProviderPostgresCredentials,
		ID:       testRotationID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}
