package infisicalclient

import (
	"encoding/json"
	"time"
)

type GetEncryptedSecretsV3Request struct {
	Environment string `json:"environment"`
	WorkspaceId string `json:"workspaceId"`
	SecretPath  string `json:"secretPath"`
}

type EncryptedSecretV3 struct {
	ID        string `json:"_id"`
	Version   int    `json:"version"`
	Workspace string `json:"workspace"`
	Type      string `json:"type"`
	Tags      []struct {
		ID        string `json:"_id"`
		Name      string `json:"name"`
		Slug      string `json:"slug"`
		Workspace string `json:"workspace"`
	} `json:"tags"`
	Environment             string    `json:"environment"`
	SecretKeyCiphertext     string    `json:"secretKeyCiphertext"`
	SecretKeyIV             string    `json:"secretKeyIV"`
	SecretKeyTag            string    `json:"secretKeyTag"`
	SecretValueCiphertext   string    `json:"secretValueCiphertext"`
	SecretValueIV           string    `json:"secretValueIV"`
	SecretValueTag          string    `json:"secretValueTag"`
	SecretCommentCiphertext string    `json:"secretCommentCiphertext"`
	SecretCommentIV         string    `json:"secretCommentIV"`
	SecretCommentTag        string    `json:"secretCommentTag"`
	Algorithm               string    `json:"algorithm"`
	KeyEncoding             string    `json:"keyEncoding"`
	Folder                  string    `json:"folder"`
	V                       int       `json:"__v"`
	CreatedAt               time.Time `json:"createdAt"`
	UpdatedAt               time.Time `json:"updatedAt"`
}

type Project struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Description        string    `json:"description"`
	Slug               string    `json:"slug"`
	Type               string    `json:"type"`
	AutoCapitalization bool      `json:"autoCapitalization"`
	OrgID              string    `json:"orgId"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
	Version            int       `json:"version"`

	UpgradeStatus string `json:"upgradeStatus"` // can be null. if its null it will be converted to an empty string.
}

type ProjectTag struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Color     string `json:"color,omitempty"`
	ProjectID string `json:"projectId"`
}

type ProjectUser struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	User   struct {
		Email     string `json:"email"`
		ID        string `json:"id"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		PublicKey string `json:"publicKey"`
		Username  string `json:"username"`
	} `json:"user"`
	Roles []ProjectMemberRole
}

type ProjectIdentity struct {
	ID         string `json:"id"`
	IdentityID string `json:"identityId"`
	Roles      []ProjectMemberRole
	Identity   struct {
		Name                string   `json:"name"`
		HasDeleteProtection bool     `json:"hasDeleteProtection"`
		Id                  string   `json:"id"`
		AuthMethods         []string `json:"authMethods"`
	} `json:"identity"`
	Project struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"project"`
}

type ProjectMemberRole struct {
	ID                       string    `json:"id"`
	Role                     string    `json:"role"`
	CustomRoleSlug           string    `json:"customRoleSlug"`
	ProjectMembershipId      string    `json:"projectMembershipId"`
	CustomRoleId             string    `json:"customRoleId"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
	TemporaryAccessEndTime   time.Time `json:"temporaryAccessEndTime"`
	CreatedAt                time.Time `json:"createdAt"`
	UpdatedAt                time.Time `json:"updatedAt"`
}

type OrgIdentity struct {
	Identity   Identity `json:"identity"`
	Role       string   `json:"role"`
	OrgID      string   `json:"orgId"`
	CustomRole *struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
	} `json:"customRole,omitempty"`
	Metadata []MetaEntry `json:"metadata"`
}

type Identity struct {
	Name                string    `json:"name"`
	HasDeleteProtection bool      `json:"hasDeleteProtection"`
	IsDisabled          bool      `json:"isDisabled"`
	ID                  string    `json:"id"`
	AuthMethods         []string  `json:"authMethods"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type MetaEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type IdentityUniversalAuth struct {
	ID                      string                  `json:"id"`
	ClientID                string                  `json:"clientId"`
	AccessTokenTTL          int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL       int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit int64                   `json:"accessTokenNumUsesLimit"`
	CreatedAt               string                  `json:"createdAt"`
	UpdatedAt               string                  `json:"updatedAt"`
	IdentityID              string                  `json:"identityId"`
	ClientSecretTrustedIps  []IdentityAuthTrustedIp `json:"clientSecretTrustedIps"`
	AccessTokenTrustedIps   []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
}

type IdentityAwsAuth struct {
	ID                      string                  `json:"id"`
	AccessTokenTTL          int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL       int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt               string                  `json:"createdAt"`
	UpdatedAt               string                  `json:"updatedAt"`
	IdentityID              string                  `json:"identityId"`
	Type                    string                  `json:"type"`
	StsEndpoint             string                  `json:"stsEndpoint"`
	AllowedPrincipalArns    string                  `json:"allowedPrincipalArns"`
	AllowedAccountIDS       string                  `json:"allowedAccountIds"`
}

type IdentityAzureAuth struct {
	ID                         string                  `json:"id"`
	AccessTokenTTL             int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL          int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit    int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS      []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt                  string                  `json:"createdAt"`
	UpdatedAt                  string                  `json:"updatedAt"`
	IdentityID                 string                  `json:"identityId"`
	TenantID                   string                  `json:"tenantId"`
	Resource                   string                  `json:"resource"`
	AllowedServicePrincipalIDS string                  `json:"allowedServicePrincipalIds"`
}

type IdentityGcpAuth struct {
	ID                      string                  `json:"id"`
	AccessTokenTTL          int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL       int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt               string                  `json:"createdAt"`
	UpdatedAt               string                  `json:"updatedAt"`
	IdentityID              string                  `json:"identityId"`
	Type                    string                  `json:"type"`
	AllowedServiceAccounts  string                  `json:"allowedServiceAccounts"`
	AllowedProjects         string                  `json:"allowedProjects"`
	AllowedZones            string                  `json:"allowedZones"`
}

type IdentityKubernetesAuth struct {
	ID                         string                  `json:"id"`
	AccessTokenTTL             int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL          int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit    int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS      []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt                  string                  `json:"createdAt"`
	UpdatedAt                  string                  `json:"updatedAt"`
	IdentityID                 string                  `json:"identityId"`
	KubernetesHost             string                  `json:"kubernetesHost"`
	AllowedNamespaces          string                  `json:"allowedNamespaces"`
	AllowedServiceAccountNames string                  `json:"allowedNames"`
	AllowedAudience            string                  `json:"allowedAudience"`
	CACERT                     string                  `json:"caCert"`
	// The JWT itself never comes back, only whether one is stored.
	HasTokenReviewerJwt bool    `json:"hasTokenReviewerJwt"`
	TokenReviewerMode   string  `json:"tokenReviewMode"`
	GatewayID           string  `json:"gatewayId"`
	TemplateID          *string `json:"templateId"`
	// A JWT copied from a linked template reads back as "", so this is the only sign one is stored.
	IsTokenReviewerJwtTemplateSourced bool `json:"isTokenReviewerJwtTemplateSourced"`
}

type IdentityOidcAuth struct {
	ID                      string                  `json:"id"`
	AccessTokenTTL          int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL       int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt               string                  `json:"createdAt"`
	UpdatedAt               string                  `json:"updatedAt"`
	IdentityID              string                  `json:"identityId"`
	OidcDiscoveryUrl        string                  `json:"oidcDiscoveryUrl"`
	BoundIssuer             string                  `json:"boundIssuer"`
	BoundAudiences          string                  `json:"boundAudiences"`
	BoundClaims             map[string]string       `json:"boundClaims"`
	ClaimMetadataMapping    map[string]string       `json:"claimMetadataMapping"`
	BoundSubject            string                  `json:"boundSubject"`
	CACERT                  string                  `json:"caCert"`
	TemplateID              *string                 `json:"templateId"`
}

type IdentityTokenAuth struct {
	ID                      string                  `json:"id"`
	AccessTokenTTL          int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL       int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt               string                  `json:"createdAt"`
	UpdatedAt               string                  `json:"updatedAt"`
	IdentityID              string                  `json:"identityId"`
}

type IdentityAuthTrustedIp struct {
	Type      string `json:"type"`
	Prefix    *int   `json:"prefix,omitempty"`
	IpAddress string `json:"ipAddress"`
}

type IdentityUniversalAuthClientSecret struct {
	ID                       string `json:"id"`
	CreatedAt                string `json:"createdAt"`
	UpdatedAt                string `json:"updatedAt"`
	Description              string `json:"description"`
	ClientSecretPrefix       string `json:"clientSecretPrefix"`
	ClientSecretNumUses      int64  `json:"clientSecretNumUses"`
	ClientSecretNumUsesLimit int64  `json:"clientSecretNumUsesLimit"`
	ClientSecretTTL          int64  `json:"clientSecretTTL"`
	IdentityUAID             string `json:"identityUAId"`
	IsClientSecretRevoked    bool   `json:"isClientSecretRevoked"`
}
type IdentityTokenAuthToken struct {
	ID                       string    `json:"id"`
	AccessTokenTTL           int64     `json:"accessTokenTTL"`
	AccessTokenMaxTTL        int64     `json:"accessTokenMaxTTL"`
	AccessTokenNumUses       int64     `json:"accessTokenNumUses"`
	AccessTokenNumUsesLimit  int64     `json:"accessTokenNumUsesLimit"`
	AccessTokenLastUsedAt    time.Time `json:"accessTokenLastUsedAt"`
	AccessTokenLastRenewedAt time.Time `json:"accessTokenLastRenewedAt"`
	IsAccessTokenRevoked     bool      `json:"isAccessTokenRevoked"`
	IdentityUAClientSecretId string    `json:"identityUAClientSecretId"`
	IdentityID               string    `json:"identityId"`
	CreatedAt                time.Time `json:"createdAt"`
	UpdatedAt                time.Time `json:"updatedAt"`
	Name                     string    `json:"name"`
	AuthMethod               string    `json:"authMethod"`
	AccessTokenPeriod        int64     `json:"accessTokenPeriod"`
}

type ProjectIdentitySpecificPrivilege struct {
	ID                       string    `json:"id"`
	Slug                     string    `json:"slug"`
	ProjectMembershipId      string    `json:"projectMembershipId"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
	TemporaryAccessEndTime   time.Time `json:"temporaryAccessEndTime"`
	// because permission can have multiple structure.
	Permissions []map[string]any
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ProjectRole struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Slug        string `json:"slug"`
	ProjectID   string `json:"projectId"`
	// because permission can have multiple structure.
	Permissions []map[string]any
}

type ProjectWithEnvironments struct {
	ID                    string               `json:"id"`
	Name                  string               `json:"name"`
	Description           string               `json:"description"`
	Slug                  string               `json:"slug"`
	Type                  string               `json:"type"`
	AutoCapitalization    bool                 `json:"autoCapitalization"`
	OrgID                 string               `json:"orgId"`
	CreatedAt             time.Time            `json:"createdAt"`
	UpdatedAt             time.Time            `json:"updatedAt"`
	KmsSecretManagerKeyId string               `json:"kmsSecretManagerKeyId"`
	HasDeleteProtection   bool                 `json:"hasDeleteProtection"`
	Version               int64                `json:"version"`
	UpgradeStatus         string               `json:"upgradeStatus"`
	Environments          []ProjectEnvironment `json:"environments"`
	AuditLogRetentionDays int64                `json:"auditLogsRetentionDays"`
}

type GetProjectByIdResponse struct {
	Workspace ProjectWithEnvironments `json:"workspace"`
}

type GetProjectsResponse struct {
	Projects []ProjectWithEnvironments `json:"projects"`
}

type ProjectMemberships struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	UserID    string    `json:"userId"`
	ProjectID string    `json:"projectId"`
}

type ProjectEnvironment struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	ID   string `json:"id"`
}

type ProjectEnvironmentWithPosition struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Position  int64  `json:"position"`
	ProjectID string `json:"projectId"`
}

type SecretFolder struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	EnvID       string `json:"envId"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

type SecretFolderByID struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	EnvID       string `json:"envId"`
	ProjectID   string `json:"projectId"`
	Path        string `json:"path"`
	Environment struct {
		EnvID   string `json:"envId"`
		EnvName string `json:"envName"`
		EnvSlug string `json:"envSlug"`
	} `json:"environment"`
	Description string `json:"description"`
}

type SecretImport struct {
	ID         string `json:"id"`
	SecretPath string `json:"secretPath"`
	ImportPath string `json:"importPath"`

	// The create response returns projectId from Infisical v0.167.17.
	ImportEnvironment struct {
		ProjectID string `json:"projectId"`
	} `json:"importEnv"`
}

type SecretImportByID struct {
	ID            string `json:"id"`
	SecretPath    string `json:"secretPath"`
	ImportPath    string `json:"importPath"`
	ProjectID     string `json:"projectId"`
	IsReplication bool   `json:"isReplication"`

	// Imported from. Infisical v0.167.17 and later return projectId.
	ImportEnvironment struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Slug      string `json:"slug"`
		ProjectID string `json:"projectId"`
	} `json:"importEnv"`

	// Imported into
	Environment struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"environment"`
}

type CreateProjectResponse struct {
	Project Project `json:"project"`
}

type InviteUsersToProjectResponse struct {
	Members []ProjectMemberships `json:"memberships"`
}

type DeleteProjectResponse struct {
	Project Project `json:"workspace"`
}

type UpdateProjectResponse Project

type GetEncryptedSecretsV3Response struct {
	Secrets []EncryptedSecretV3 `json:"secrets"`
}

type GetServiceTokenDetailsResponse struct {
	ID           string    `json:"_id"`
	Name         string    `json:"name"`
	Workspace    string    `json:"workspace"`
	Environment  string    `json:"environment"`
	ExpiresAt    time.Time `json:"expiresAt"`
	EncryptedKey string    `json:"encryptedKey"`
	Iv           string    `json:"iv"`
	Tag          string    `json:"tag"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	V            int       `json:"__v"`
}

type MachineIdentityAuthResponse struct {
	AccessToken       string `json:"accessToken"`
	ExpiresIn         int    `json:"expiresIn"`
	AccessTokenMaxTTL int    `json:"accessTokenMaxTTL"`
	TokenType         string `json:"tokenType"`
}

type SingleEnvironmentVariable struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type"`
	ID    string `json:"_id"`
	Tags  []struct {
		ID        string `json:"_id"`
		Name      string `json:"name"`
		Slug      string `json:"slug"`
		Workspace string `json:"workspace"`
	} `json:"tags"`
	Comment string `json:"comment"`
}

// Workspace key request.
type GetEncryptedWorkspaceKeyRequest struct {
	WorkspaceId string `json:"workspaceId"`
}

// Workspace key response.
type GetEncryptedWorkspaceKeyResponse struct {
	ID           string `json:"_id"`
	EncryptedKey string `json:"encryptedKey"`
	Nonce        string `json:"nonce"`
	Sender       struct {
		ID             string    `json:"_id"`
		Email          string    `json:"email"`
		RefreshVersion int       `json:"refreshVersion"`
		CreatedAt      time.Time `json:"createdAt"`
		UpdatedAt      time.Time `json:"updatedAt"`
		V              int       `json:"__v"`
		FirstName      string    `json:"firstName"`
		LastName       string    `json:"lastName"`
		PublicKey      string    `json:"publicKey"`
	} `json:"sender"`
	Receiver  string    `json:"receiver"`
	Workspace string    `json:"workspace"`
	V         int       `json:"__v"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// encrypted secret.
type EncryptedSecret struct {
	ID                      string `json:"id"`
	SecretName              string `json:"secretName"`
	WorkspaceID             string `json:"workspaceId"`
	Type                    string `json:"type"`
	Environment             string `json:"environment"`
	SecretKeyCiphertext     string `json:"secretKeyCiphertext"`
	SecretKeyIV             string `json:"secretKeyIV"`
	SecretKeyTag            string `json:"secretKeyTag"`
	SecretValueCiphertext   string `json:"secretValueCiphertext"`
	SecretValueIV           string `json:"secretValueIV"`
	SecretValueTag          string `json:"secretValueTag"`
	SecretCommentCiphertext string `json:"secretCommentCiphertext"`
	SecretCommentIV         string `json:"secretCommentIV"`
	SecretCommentTag        string `json:"secretCommentTag"`
	SecretPath              string `json:"secretPath"`
}

// create secrets.
type CreateSecretV3Request struct {
	SecretName              string   `json:"secretName"`
	WorkspaceID             string   `json:"workspaceId"`
	Type                    string   `json:"type"`
	Environment             string   `json:"environment"`
	SecretKeyCiphertext     string   `json:"secretKeyCiphertext"`
	SecretKeyIV             string   `json:"secretKeyIV"`
	SecretKeyTag            string   `json:"secretKeyTag"`
	SecretValueCiphertext   string   `json:"secretValueCiphertext"`
	SecretValueIV           string   `json:"secretValueIV"`
	SecretValueTag          string   `json:"secretValueTag"`
	SecretCommentCiphertext string   `json:"secretCommentCiphertext"`
	SecretCommentIV         string   `json:"secretCommentIV"`
	SecretCommentTag        string   `json:"secretCommentTag"`
	SecretPath              string   `json:"secretPath"`
	TagIDs                  []string `json:"tags"`
}

// delete secret by name api.
type DeleteSecretV3Request struct {
	SecretName  string `json:"secretName"`
	WorkspaceId string `json:"workspaceId"`
	Environment string `json:"environment"`
	Type        string `json:"type"`
	SecretPath  string `json:"secretPath"`
}

// update secret by name api.
type UpdateSecretByNameV3Request struct {
	SecretName            string   `json:"secretName"`
	WorkspaceID           string   `json:"workspaceId"`
	Environment           string   `json:"environment"`
	Type                  string   `json:"type"`
	SecretPath            string   `json:"secretPath"`
	SecretValueCiphertext *string  `json:"secretValueCiphertext,omitempty"`
	SecretValueIV         *string  `json:"secretValueIV,omitempty"`
	SecretValueTag        *string  `json:"secretValueTag,omitempty"`
	TagIDs                []string `json:"tags,omitempty"`
}

// get secret by name api.
type GetSingleSecretByNameV3Request struct {
	SecretName  string `json:"secretName"`
	WorkspaceId string `json:"workspaceId"`
	Environment string `json:"environment"`
	Type        string `json:"type"`
	SecretPath  string `json:"secretPath"`
}

type GetSingleSecretByIDV4Request struct {
	ID              string
	ViewSecretValue bool
}

type GetSingleSecretByNameSecretResponse struct {
	Secret EncryptedSecret `json:"secret"`
}

type GetRawSecretsV3Request struct {
	Environment            string `json:"environment"`
	WorkspaceId            string `json:"workspaceId"`
	SecretPath             string `json:"secretPath"`
	ExpandSecretReferences bool   `json:"expandSecretReferences"`
}

type CreateRawSecretsV3Response struct {
	Secret RawV3Secret `json:"secret"`
}

type SecretMetadataItem struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	IsEncrypted bool   `json:"isEncrypted"`
}

type RawV3Secret struct {
	ID            string `json:"id"`
	Version       int    `json:"version"`
	Workspace     string `json:"workspace"`
	Type          string `json:"type"`
	Environment   string `json:"environment"`
	SecretPath    string `json:"secretPath"`
	SecretKey     string `json:"secretKey"`
	SecretValue   string `json:"secretValue"`
	SecretComment string `json:"secretComment"`
	UpdatedAt     string `json:"updatedAt"`

	SecretReminderNote       string               `json:"secretReminderNote"`
	SecretReminderRepeatDays int64                `json:"secretReminderRepeatDays"`
	SecretMetadata           []SecretMetadataItem `json:"secretMetadata"`
	Tags                     []struct {
		ID    string `json:"id"`
		Slug  string `json:"slug"`
		Color string `json:"color"`
		Name  string `json:"name"`
	} `json:"tags"`
}

type GetRawSecretsV3Response struct {
	Secrets []RawV3Secret `json:"secrets"`
}

type ListSecretsV4Request struct {
	ProjectID              string
	Environment            string
	SecretPath             string
	IncludeImports         bool
	ViewSecretValue        bool
	ExpandSecretReferences bool
}

type SecretV4 struct {
	ID                string               `json:"id"`
	Type              string               `json:"type"`
	Version           int                  `json:"version"`
	SecretKey         string               `json:"secretKey"`
	SecretValue       string               `json:"secretValue"`
	SecretValueHidden bool                 `json:"secretValueHidden"`
	SecretMetadata    []SecretMetadataItem `json:"secretMetadata"`
}

type SecretImportV4 struct {
	SecretPath  string     `json:"secretPath"`
	Environment string     `json:"environment"`
	Secrets     []SecretV4 `json:"secrets"`
}

type ListSecretsV4Response struct {
	Secrets []SecretV4 `json:"secrets"`
	// Ordered by import position. When two imports hold the same key, the later import wins.
	Imports []SecretImportV4 `json:"imports"`
}

type GetSingleRawSecretByNameSecretResponse struct {
	Secret RawV3Secret `json:"secret"`
}

type GetSingleSecretByIDV4Response = struct {
	Secret struct {
		ID            string `json:"id"`
		Version       int    `json:"version"`
		Workspace     string `json:"workspace"`
		Type          string `json:"type"`
		Environment   string `json:"environment"`
		SecretKey     string `json:"secretKey"`
		SecretValue   string `json:"secretValue"`
		SecretComment string `json:"secretComment"`
		SecretPath    string `json:"secretPath"`
		UpdatedAt     string `json:"updatedAt"`

		SecretReminderNote       string               `json:"secretReminderNote"`
		SecretReminderRepeatDays int64                `json:"secretReminderRepeatDays"`
		SecretMetadata           []SecretMetadataItem `json:"secretMetadata"`
		Tags                     []struct {
			ID    string `json:"id"`
			Slug  string `json:"slug"`
			Color string `json:"color"`
			Name  string `json:"name"`
		} `json:"tags"`
	} `json:"secret"`
}

// create secrets.
type CreateRawSecretV3Request struct {
	WorkspaceID              string               `json:"workspaceId"`
	Type                     string               `json:"type"`
	Environment              string               `json:"environment"`
	SecretKey                string               `json:"secretKey"`
	SecretValue              string               `json:"secretValue"`
	SecretComment            string               `json:"secretComment"`
	SecretPath               string               `json:"secretPath"`
	SecretReminderNote       string               `json:"secretReminderNote"`
	SecretReminderRepeatDays int64                `json:"secretReminderRepeatDays"`
	SecretMetadata           []SecretMetadataItem `json:"secretMetadata,omitempty"`
	TagIDs                   []string             `json:"tagIds"`
}

type DeleteRawSecretV3Request struct {
	SecretName  string `json:"secretName"`
	WorkspaceId string `json:"workspaceId"`
	Environment string `json:"environment"`
	Type        string `json:"type"`
	SecretPath  string `json:"secretPath"`
}

// update secret by name api.
type UpdateRawSecretByNameV3Request struct {
	SecretName               string               `json:"secretName"`
	NewSecretName            string               `json:"newSecretName,omitempty"`
	WorkspaceID              string               `json:"workspaceId"`
	Environment              string               `json:"environment"`
	Type                     string               `json:"type"`
	SecretPath               string               `json:"secretPath"`
	SecretReminderNote       string               `json:"secretReminderNote"`
	SecretReminderRepeatDays int64                `json:"secretReminderRepeatDays"`
	SecretValue              *string              `json:"secretValue,omitempty"`
	SecretMetadata           []SecretMetadataItem `json:"secretMetadata,omitempty"`
	TagIDs                   []string             `json:"tagIds"`
}

type CreateProjectRequest struct {
	ProjectName             string `json:"projectName"`
	ProjectDescription      string `json:"projectDescription,omitempty"`
	Slug                    string `json:"slug"`
	OrganizationSlug        string `json:"organizationSlug"`
	Template                string `json:"template,omitempty"`
	Type                    string `json:"type,omitempty"`
	KmsSecretManagerKeyId   string `json:"kmsKeyId,omitempty"`
	ShouldCreateDefaultEnvs bool   `json:"shouldCreateDefaultEnvs"`
	HasDeleteProtection     bool   `json:"hasDeleteProtection"`
}

type DeleteProjectRequest struct {
	Slug string `json:"slug"`
}

type GetProjectRequest struct {
	Slug string `json:"slug"`
}

type GetProjectByIdRequest struct {
	ID string `json:"id"`
}

type GetProjectEnvironmentBySlugRequest struct {
	ProjectID       string `json:"projectId"`
	EnvironmentSlug string `json:"environmentSlug"`
}

type UpdateProjectRequest struct {
	ProjectId           string `json:"projectId"`
	ProjectSlug         string `json:"slug"`
	ProjectName         string `json:"name"`
	ProjectDescription  string `json:"description"`
	HasDeleteProtection bool   `json:"hasDeleteProtection"`
}

type UpdateProjectAuditLogRetentionRequest struct {
	ProjectSlug string
	Days        int64 `json:"auditLogsRetentionDays"`
}

type UpdateProjectAuditLogRetentionResponse struct {
	Project Project `json:"workspace"`
}

type InviteUsersToProjectRequest struct {
	ProjectID string   `json:"projectId"`
	Usernames []string `json:"usernames"`
}

type CreateProjectUserRequest struct {
	ProjectID string   `json:"projectId"`
	Username  []string `json:"usernames"`
}

type CreateProjectUserResponse struct {
	Memberships []CreateProjectUserResponseMembers `json:"memberships"`
}

type CreateProjectUserResponseMembers struct {
	ID     string `json:"id"`
	UserId string `json:"userId"`
}

type GetProjectUserByUserNameRequest struct {
	ProjectID string `json:"projectId"`
	Username  string `json:"username"`
}

type GetProjectMembershipByUserIDRequest struct {
	ProjectID string `json:"projectId"`
	UserID    string `json:"userId"`
}

type GetProjectUserByUserNameResponse struct {
	Membership ProjectUser `json:"membership"`
}

type UpdateProjectUserRequest struct {
	ProjectID    string                          `json:"projectId"`
	MembershipID string                          `json:"membershipId"`
	Roles        []UpdateProjectUserRequestRoles `json:"roles"`
}

type UpdateProjectUserRequestRoles struct {
	Role                     string    `json:"role"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
}

type UpdateProjectUserResponse struct {
	Roles []struct {
		ID                       string    `json:"id"`
		Role                     string    `json:"role"`
		ProjectMembershipId      string    `json:"projectMembershipId"`
		CustomRoleId             string    `json:"customRoleId"`
		IsTemporary              bool      `json:"isTemporary"`
		TemporaryMode            string    `json:"temporaryMode"`
		TemporaryRange           string    `json:"temporaryRange"`
		TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
		TemporaryAccessEndTime   time.Time `json:"temporaryAccessEndTime"`
		CreatedAt                time.Time `json:"createdAt"`
		UpdatedAt                time.Time `json:"updatedAt"`
	} `json:"roles"`
}

type GetProjectMembershipsRequest struct {
	ProjectID string `json:"projectId"`
}

type ProjectMembershipUser struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	PublicKey string `json:"publicKey"`
}

type ProjectMembershipItem struct {
	ID        string                `json:"id"`
	UserID    string                `json:"userId"`
	ProjectID string                `json:"projectId"`
	User      ProjectMembershipUser `json:"user"`
	Roles     []ProjectMemberRole   `json:"roles"`
}

type GetProjectMembershipsResponse struct {
	Memberships []ProjectMembershipItem `json:"memberships"`
}

type DeleteProjectUserRequest struct {
	ProjectID string   `json:"projectId"`
	Username  []string `json:"usernames"`
}

type DeleteProjectUserResponse struct {
	Memberships []DeleteProjectUserResponseMembers `json:"memberships"`
}

type DeleteProjectUserResponseMembers struct {
	ID     string `json:"id"`
	UserId string `json:"userId"`
}

// identity.
type CreateProjectIdentityRequest struct {
	ProjectID  string                              `json:"projectId"`
	IdentityID string                              `json:"identityId"`
	Roles      []CreateProjectIdentityRequestRoles `json:"roles"`
}

type CreateProjectIdentityRequestRoles struct {
	Role                     string    `json:"role"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
}

type CreateProjectIdentityResponse struct {
	Membership CreateProjectIdentityResponseMembers `json:"identityMembership"`
}

type CreateProjectIdentityResponseMembers struct {
	ID         string `json:"id"`
	IdentityId string `json:"identityId"`
}

type GetProjectIdentityByIDRequest struct {
	ProjectID  string `json:"projectId"`
	IdentityID string `json:"identityId"`
}

type GetProjectIdentityByMembershipIDRequest struct {
	MembershipID string
}

type GetProjectIdentityByIDResponse struct {
	Membership ProjectIdentity `json:"identityMembership"`
}

type UpdateProjectIdentityRequest struct {
	ProjectID  string                              `json:"projectId"`
	IdentityID string                              `json:"identityId"`
	Roles      []UpdateProjectIdentityRequestRoles `json:"roles"`
}

type UpdateProjectIdentityRequestRoles struct {
	Role                     string    `json:"role"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
}

type UpdateProjectIdentityResponse struct {
	Roles []struct {
		ID                       string    `json:"id"`
		Role                     string    `json:"role"`
		ProjectMembershipId      string    `json:"projectMembershipId"`
		CustomRoleId             string    `json:"customRoleId"`
		IsTemporary              bool      `json:"isTemporary"`
		TemporaryMode            string    `json:"temporaryMode"`
		TemporaryRange           string    `json:"temporaryRange"`
		TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
		TemporaryAccessEndTime   time.Time `json:"temporaryAccessEndTime"`
		CreatedAt                time.Time `json:"createdAt"`
		UpdatedAt                time.Time `json:"updatedAt"`
	} `json:"roles"`
}

type DeleteProjectIdentityRequest struct {
	ProjectID  string `json:"projectId"`
	IdentityID string `json:"identityId"`
}

type DeleteProjectIdentityResponse struct {
	Membership DeleteProjectIdentityResponseIdentities `json:"identityMembership"`
}

type DeleteProjectIdentityResponseIdentities struct {
	ID         string `json:"id"`
	IdentityID string `json:"identityId"`
}

type CreateProjectRoleRequest struct {
	ProjectSlug string                         `json:"projectSlug"`
	Slug        string                         `json:"slug"`
	Name        string                         `json:"name"`
	Description string                         `json:"description"`
	Permissions []ProjectRolePermissionRequest `json:"permissions"`
}

type CreateProjectRoleResponse struct {
	Role ProjectRole `json:"role"`
}

type CreateProjectRoleV2Request struct {
	ProjectId   string
	Slug        string                   `json:"slug"`
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Permissions []map[string]interface{} `json:"permissions"`
}

type CreateProjectRoleV2Response struct {
	Role ProjectRole `json:"role"`
}

type UpdateProjectRoleRequest struct {
	ProjectSlug string                         `json:"projectSlug"`
	RoleId      string                         `json:"roleId"`
	Slug        string                         `json:"slug"`
	Name        string                         `json:"name"`
	Description string                         `json:"description"`
	Permissions []ProjectRolePermissionRequest `json:"permissions"`
}

type UpdateProjectRoleResponse struct {
	Role ProjectRole `json:"role"`
}

type UpdateProjectRoleV2Request struct {
	ProjectId   string
	RoleId      string
	Slug        string                   `json:"slug"`
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Permissions []map[string]interface{} `json:"permissions"`
}

type UpdateProjectRoleV2Response struct {
	Role ProjectRole `json:"role"`
}

type DeleteProjectRoleRequest struct {
	ProjectSlug string `json:"projectSlug"`
	RoleId      string `json:"roleId"`
}

type DeleteProjectRoleResponse struct {
	Role ProjectRole `json:"role"`
}

type DeleteProjectRoleV2Request struct {
	ProjectId string
	RoleId    string
}

type DeleteProjectRoleV2Response struct {
	Role ProjectRole `json:"role"`
}

type GetProjectRoleBySlugRequest struct {
	ProjectSlug string `json:"projectSlug"`
	RoleSlug    string `json:"roleSlug"`
}

type GetProjectRoleBySlugResponse struct {
	Role ProjectRole `json:"role"`
}

type GetProjectRoleBySlugV2Request struct {
	ProjectId string
	RoleSlug  string
}

type GetProjectRoleByIdRequest struct {
	RoleId string
}

type GetProjectRoleBySlugV2Response struct {
	Role ProjectRole `json:"role"`
}

type ProjectRolePermissionRequest struct {
	Action     string         `json:"action"`
	Subject    string         `json:"subject"`
	Conditions map[string]any `json:"conditions,omitempty"`
}

type ProjectSpecificPrivilegePermissionRequest struct {
	Actions    []string       `json:"actions"`
	Subject    string         `json:"subject"`
	Conditions map[string]any `json:"conditions,omitempty"`
}

type CreatePermanentProjectIdentitySpecificPrivilegeRequest struct {
	ProjectSlug string                                    `json:"projectSlug"`
	IdentityId  string                                    `json:"identityId"`
	Slug        string                                    `json:"slug,omitempty"`
	Permissions ProjectSpecificPrivilegePermissionRequest `json:"privilegePermission"`
}

type CreateTemporaryProjectIdentitySpecificPrivilegeRequest struct {
	ProjectSlug              string                                    `json:"projectSlug"`
	IdentityId               string                                    `json:"identityId"`
	Slug                     string                                    `json:"slug,omitempty"`
	Permissions              ProjectSpecificPrivilegePermissionRequest `json:"privilegePermission"`
	TemporaryMode            string                                    `json:"temporaryMode"`
	TemporaryRange           string                                    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time                                 `json:"temporaryAccessStartTime"`
}

type CreateProjectIdentitySpecificPrivilegeV2Type struct {
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
}

type CreateProjectIdentitySpecificPrivilegeV2Request struct {
	ProjectId   string                                       `json:"projectId"`
	IdentityId  string                                       `json:"identityId"`
	Slug        string                                       `json:"slug,omitempty"`
	Permissions []map[string]interface{}                     `json:"permissions"`
	Type        CreateProjectIdentitySpecificPrivilegeV2Type `json:"type"`
}

type CreateProjectIdentitySpecificPrivilegeResponse struct {
	Privilege ProjectIdentitySpecificPrivilege `json:"privilege"`
}

type CreateProjectIdentitySpecificPrivilegeV2Response struct {
	Privilege ProjectIdentitySpecificPrivilege `json:"privilege"`
}

type UpdateProjectIdentitySpecificPrivilegeRequest struct {
	ProjectSlug   string                                            `json:"projectSlug"`
	IdentityId    string                                            `json:"identityId"`
	PrivilegeSlug string                                            `json:"privilegeSlug,omitempty"`
	Details       UpdateProjectIdentitySpecificPrivilegeDataRequest `json:"privilegeDetails"`
}

type UpdateProjectIdentitySpecificPrivilegeDataRequest struct {
	Slug                     string                                    `json:"slug,omitempty"`
	Permissions              ProjectSpecificPrivilegePermissionRequest `json:"privilegePermission"`
	IsTemporary              bool                                      `json:"isTemporary"`
	TemporaryMode            string                                    `json:"temporaryMode,omitempty"`
	TemporaryRange           string                                    `json:"temporaryRange,omitempty"`
	TemporaryAccessStartTime time.Time                                 `json:"temporaryAccessStartTime,omitempty"`
}

type UpdateProjectIdentitySpecificPrivilegeV2Type struct {
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode,omitempty"`
	TemporaryRange           string    `json:"temporaryRange,omitempty"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime,omitempty"`
}

type UpdateProjectIdentitySpecificPrivilegeV2Request struct {
	ID          string
	Slug        string                                       `json:"slug,omitempty"`
	Permissions []map[string]interface{}                     `json:"permissions"`
	Type        UpdateProjectIdentitySpecificPrivilegeV2Type `json:"type"`
}

type UpdateProjectIdentitySpecificPrivilegeV2Response struct {
	Privilege ProjectIdentitySpecificPrivilege `json:"privilege"`
}

type UpdateProjectIdentitySpecificPrivilegeResponse struct {
	Privilege ProjectIdentitySpecificPrivilege `json:"privilege"`
}

type DeleteProjectIdentitySpecificPrivilegeRequest struct {
	ProjectSlug   string `json:"projectSlug"`
	IdentityId    string `json:"identityId"`
	PrivilegeSlug string `json:"privilegeSlug,omitempty"`
}

type DeleteProjectIdentitySpecificPrivilegeResponse struct {
	Privilege ProjectIdentitySpecificPrivilege `json:"privilege"`
}

type GetProjectIdentitySpecificPrivilegeRequest struct {
	ProjectSlug   string `json:"projectSlug"`
	IdentityID    string `json:"identityId"`
	PrivilegeSlug string `json:"privilegeSlug,omitempty"`
}

type GetProjectIdentitySpecificPrivilegeV2Request struct {
	ID string
}

type GetProjectIdentitySpecificPrivilegeResponse struct {
	Privilege ProjectIdentitySpecificPrivilege `json:"privilege"`
}

type GetProjectIdentitySpecificPrivilegeV2Response struct {
	Privilege ProjectIdentitySpecificPrivilege `json:"privilege"`
}

type ProjectGroupRole struct {
	ID                       string    `json:"id"`
	Role                     string    `json:"role"`
	CustomRoleSlug           string    `json:"customRoleSlug"`
	CustomRoleId             string    `json:"customRoleId"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
	TemporaryAccessEndTime   time.Time `json:"temporaryAccessEndTime"`
	CreatedAt                time.Time `json:"createdAt"`
	UpdatedAt                time.Time `json:"updatedAt"`
}

type ProjectGroup struct {
	ID      string `json:"id"`
	GroupID string `json:"groupId"`
	Roles   []ProjectGroupRole
}

type CreateProjectGroupRequestRoles struct {
	Role                     string    `json:"role"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
}

type CreateProjectGroupRequest struct {
	GroupIdOrName string
	ProjectId     string                           `json:"projectId"`
	Roles         []CreateProjectGroupRequestRoles `json:"roles"`
}

type CreateProjectGroupResponseMembers struct {
	ID      string `json:"id"`
	GroupID string `json:"groupId"`
}

type CreateProjectGroupResponse struct {
	Membership CreateProjectGroupResponseMembers `json:"groupMembership"`
}

type GetProjectGroupMembershipRequest struct {
	ProjectId string `json:"projectId"`
	GroupId   string `json:"groupId"`
}

type GetProjectGroupMembershipResponse struct {
	Membership ProjectGroup `json:"groupMembership"`
}

type UpdateProjectGroupRequestRoles struct {
	Role                     string    `json:"role"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode"`
	TemporaryRange           string    `json:"temporaryRange"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
}

type UpdateProjectGroupRequest struct {
	ProjectId string                           `json:"projectId"`
	GroupId   string                           `json:"groupId"`
	Roles     []UpdateProjectGroupRequestRoles `json:"roles"`
}

type UpdateProjectGroupResponse struct {
	Roles []struct {
		ID                       string    `json:"id"`
		Role                     string    `json:"role"`
		CustomRoleId             string    `json:"customRoleId"`
		IsTemporary              bool      `json:"isTemporary"`
		TemporaryMode            string    `json:"temporaryMode"`
		TemporaryRange           string    `json:"temporaryRange"`
		TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime"`
		TemporaryAccessEndTime   time.Time `json:"temporaryAccessEndTime"`
		CreatedAt                time.Time `json:"createdAt"`
		UpdatedAt                time.Time `json:"updatedAt"`
	} `json:"roles"`
}

type DeleteProjectGroupRequest struct {
	ProjectId string `json:"projectId"`
	GroupId   string `json:"groupId"`
}

type DeleteProjectGroupResponseMembers struct {
	ID      string `json:"id"`
	GroupID string `json:"groupId"`
}

type DeleteProjectGroupResponse struct {
	Membership DeleteProjectGroupResponseMembers `json:"groupMembership"`
}

type GetGroupByIdRequest struct {
	ID string `json:"id"`
}

type Group struct {
	ID             string `json:"id"`
	OrgID          string `json:"orgId"`
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	Role           string `json:"role"`
	RoleId         string `json:"roleId"`
	CustomRoleSlug string `json:"customRoleSlug"`
}

type GetGroupsResponse []Group

type GetProjectTagsResponse struct {
	Tags []ProjectTag `json:"workspaceTags"`
}

type GetProjectTagsRequest struct {
	ProjectID string `json:"projectId"`
}

type CreateProjectTagRequest struct {
	Name      string `json:"name"`
	Color     string `json:"color"`
	Slug      string `json:"slug"`
	ProjectID string `json:"projectId"`
}

type CreateProjectTagResponse struct {
	Tag ProjectTag `json:"workspaceTag"`
}

type UpdateProjectTagRequest struct {
	Name      string `json:"name,omitempty"`
	Color     string `json:"color,omitempty"`
	Slug      string `json:"slug,omitempty"`
	ProjectID string `json:"projectId"`
	TagID     string `json:"tagId"`
}

type UpdateProjectTagResponse struct {
	Tag ProjectTag `json:"workspaceTag"`
}

type DeleteProjectTagRequest struct {
	ProjectID string `json:"projectId"`
	TagID     string `json:"tagId"`
}

type DeleteProjectTagResponse struct {
	Tag ProjectTag `json:"workspaceTag"`
}

type GetProjectTagByIDRequest struct {
	ProjectID string `json:"projectId"`
	TagID     string `json:"tagId"`
}

type GetProjectTagByIDResponse struct {
	Tag ProjectTag `json:"workspaceTag"`
}

type GetProjectTagBySlugRequest struct {
	ProjectID string `json:"projectId"`
	TagSlug   string `json:"tagSlug"`
}

type GetProjectTagBySlugResponse struct {
	Tag ProjectTag `json:"workspaceTag"`
}

type CreateSecretFolderRequest struct {
	Name        string `json:"name"`
	Environment string `json:"environment"`
	ProjectID   string `json:"workspaceId"`
	SecretPath  string `json:"path"`
	Description string `json:"description"`
}

type CreateSecretFolderResponse struct {
	Folder SecretFolder `json:"folder"`
}

type UpdateSecretFolderRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Environment string `json:"environment"`
	ProjectID   string `json:"workspaceId"`
	SecretPath  string `json:"path"`
	Description string `json:"description"`
}

type UpdateSecretFolderResponse struct {
	Folder SecretFolder `json:"folder"`
}

type DeleteSecretFolderRequest struct {
	ID          string `json:"id"`
	Environment string `json:"environment"`
	ProjectID   string `json:"projectId"`
	SecretPath  string `json:"path"`
	ForceDelete bool   `json:"forceDelete"`
}

type DeleteSecretFolderResponse struct {
	Folder SecretFolder `json:"folder"`
}

type GetSecretFolderByIDRequest struct {
	ID string `json:"id"`
}

type GetSecretFolderByIDResponse struct {
	Folder SecretFolderByID `json:"folder"`
}

type GetSecretFolderByPathRequest struct {
	ProjectID   string
	Environment string
	SecretPath  string
}

type WebhookEnvironment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type WebhookEventFilter struct {
	EventName string `json:"eventName"`
}

type Webhook struct {
	ID           string               `json:"id"`
	SecretPath   string               `json:"secretPath"`
	IsDisabled   bool                 `json:"isDisabled"`
	Type         string               `json:"type"`
	ProjectID    string               `json:"projectId"`
	URL          string               `json:"url"`
	EnvID        string               `json:"envId"`
	Environment  WebhookEnvironment   `json:"environment"`
	EventsFilter []WebhookEventFilter `json:"eventsFilter"`
}

type CreateWebhookRequest struct {
	ProjectID        string               `json:"projectId"`
	Environment      string               `json:"environment"`
	WebhookUrl       string               `json:"webhookUrl"`
	WebhookSecretKey string               `json:"webhookSecretKey,omitempty"`
	SecretPath       string               `json:"secretPath,omitempty"`
	Type             string               `json:"type,omitempty"`
	EventsFilter     []WebhookEventFilter `json:"eventsFilter"`
}

type CreateWebhookResponse struct {
	Webhook Webhook `json:"webhook"`
}

type GetWebhookByIDRequest struct {
	ID string `json:"id"`
}

type GetWebhookByIDResponse struct {
	Webhook Webhook `json:"webhook"`
}

type UpdateWebhookRequest struct {
	ID           string                `json:"-"`
	IsDisabled   *bool                 `json:"isDisabled,omitempty"`
	EventsFilter *[]WebhookEventFilter `json:"eventsFilter,omitempty"`
}

type UpdateWebhookResponse struct {
	Webhook Webhook `json:"webhook"`
}

type DeleteWebhookRequest struct {
	ID string `json:"-"`
}

type DeleteWebhookResponse struct {
	Webhook Webhook `json:"webhook"`
}

type GetSecretFolderByPathResponse struct {
	Folder SecretFolder `json:"folder"`
}

type ListSecretFolderRequest struct {
	Environment string `json:"environment"`
	ProjectID   string `json:"workspaceId"`
	SecretPath  string `json:"path"`
}

type ListSecretFolderResponse struct {
	Folders []SecretFolder `json:"folders"`
}

type CreateProjectEnvironmentRequest struct {
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	ProjectID string `json:"workspaceId"`
	Position  int64  `json:"position,omitempty"`
}

type CreateProjectEnvironmentResponse struct {
	Environment ProjectEnvironmentWithPosition `json:"environment"`
}

type DeleteProjectEnvironmentRequest struct {
	ID        string `json:"id"`
	ProjectID string `json:"workspaceId"`
}

type DeleteProjectEnvironmentResponse struct {
	Environment ProjectEnvironmentWithPosition `json:"environment"`
}

type GetProjectEnvironmentByIDRequest struct {
	ID string
}

type GetProjectEnvironmentByIDResponse struct {
	Environment ProjectEnvironmentWithPosition `json:"environment"`
}

type UpdateProjectEnvironmentRequest struct {
	ID        string
	ProjectID string
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Position  int64  `json:"position"`
}

type UpdateProjectEnvironmentResponse struct {
	Environment ProjectEnvironmentWithPosition `json:"environment"`
}

// Different from Identity because metadata is only included on post/patch requests.
type CreateUpdateIdentity struct {
	Name                string      `json:"name"`
	HasDeleteProtection bool        `json:"hasDeleteProtection"`
	IsDisabled          bool        `json:"isDisabled"`
	ID                  string      `json:"id"`
	AuthMethods         []string    `json:"authMethods"`
	CreatedAt           time.Time   `json:"createdAt"`
	UpdatedAt           time.Time   `json:"updatedAt"`
	Metadata            []MetaEntry `json:"metadata"`
}

type CreateMetaEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type CreateIdentityRequest struct {
	Name                string            `json:"name"`
	HasDeleteProtection bool              `json:"hasDeleteProtection"`
	IsDisabled          *bool             `json:"isDisabled,omitempty"`
	OrgID               string            `json:"organizationId"`
	Role                string            `json:"role"`
	Metadata            []CreateMetaEntry `json:"metadata,omitempty"`
}

type CreateIdentityResponse struct {
	Identity CreateUpdateIdentity `json:"identity"`
}

type UpdateIdentityRequest struct {
	IdentityID          string            `json:"identityId"`
	Name                string            `json:"name,omitempty"`
	HasDeleteProtection bool              `json:"hasDeleteProtection"`
	Role                string            `json:"role,omitempty"`
	Metadata            []CreateMetaEntry `json:"metadata"`
}

type UpdateIdentityResponse struct {
	Identity CreateUpdateIdentity `json:"identity"`
}

type UpdateIdentityStatusRequest struct {
	IdentityID string `json:"-"`
	IsDisabled bool   `json:"isDisabled"`
}

type IdentityStatus struct {
	ID         string `json:"id"`
	IsDisabled bool   `json:"isDisabled"`
}

type UpdateIdentityStatusResponse struct {
	Identity IdentityStatus `json:"identity"`
}

type DeleteIdentityRequest struct {
	IdentityID string `json:"identityId"`
}

type DeleteIdentityResponse struct {
	Identity Identity `json:"identity"`
}

type GetIdentityRequest struct {
	IdentityID string `json:"identityId"`
}

type GetIdentityResponse struct {
	Identity OrgIdentity `json:"identity"`
}

// SearchIdentitiesNameFilter matches identities whose name is exactly equal to Eq.
// The API also exposes $contains and $in, which are deliberately not surfaced here:
// a lookup that has to resolve to a single identity is only well defined on an
// exact match.
type SearchIdentitiesNameFilter struct {
	Eq string `json:"$eq"`
}

type SearchIdentitiesFilter struct {
	Name *SearchIdentitiesNameFilter `json:"name,omitempty"`
}

type SearchIdentitiesRequest struct {
	Limit  int                    `json:"limit"`
	Offset int                    `json:"offset"`
	Search SearchIdentitiesFilter `json:"search"`
}

// SearchIdentitiesResponse carries the matches for one page alongside TotalCount,
// the number of matches across every page. The two differ when more identities share
// a name than fit in a single page, so error messages should report TotalCount rather
// than len(Identities).
type SearchIdentitiesResponse struct {
	Identities []OrgIdentity `json:"identities"`
	TotalCount int           `json:"totalCount"`
}

const (
	SearchIdentitiesScopeOrganization = "organization"
	SearchIdentitiesScopeProject      = "project"
)

type SearchIdentitiesV2Request struct {
	Scope  []string `json:"scope"`
	Limit  int      `json:"limit"`
	Offset int      `json:"offset"`
}

type SearchIdentitiesV2Role struct {
	ID             string  `json:"id"`
	Role           string  `json:"role"`
	CustomRoleID   *string `json:"customRoleId"`
	CustomRoleSlug *string `json:"customRoleSlug"`
	IsTemporary    bool    `json:"isTemporary"`
}

// SearchIdentitiesV2Membership is one identity membership returned by the v2 search.
// Organization identities appear through their organization membership, and
// project identities through their project membership, so each identity appears once.
type SearchIdentitiesV2Membership struct {
	ID         string                   `json:"id"`
	IdentityID string                   `json:"identityId"`
	Scope      string                   `json:"scope"`
	OrgID      string                   `json:"orgId"`
	ProjectID  *string                  `json:"projectId"`
	Roles      []SearchIdentitiesV2Role `json:"roles"`
	Identity   struct {
		ID                  string   `json:"id"`
		Name                string   `json:"name"`
		HasDeleteProtection bool     `json:"hasDeleteProtection"`
		IsDisabled          bool     `json:"isDisabled"`
		OrgID               string   `json:"orgId"`
		AuthMethods         []string `json:"authMethods"`
	} `json:"identity"`
}

type SearchIdentitiesV2Response struct {
	Identities []SearchIdentitiesV2Membership `json:"identities"`
	TotalCount int                            `json:"totalCount"`
}

type IdentityAuthTrustedIpRequest struct {
	IPAddress string `json:"ipAddress"`
}

type CreateIdentityUniversalAuthRequest struct {
	ClientSecretTrustedIPs  []IdentityAuthTrustedIpRequest `json:"clientSecretTrustedIps,omitempty"`
	AccessTokenTrustedIPs   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
	IdentityID              string                         `json:"identityId"`
}

type CreateIdentityUniversalAuthResponse struct {
	UniversalAuth IdentityUniversalAuth `json:"identityUniversalAuth"`
}

type UpdateIdentityUniversalAuthRequest struct {
	ClientSecretTrustedIPs  []IdentityAuthTrustedIpRequest `json:"clientSecretTrustedIps,omitempty"`
	AccessTokenTrustedIPs   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
	IdentityID              string                         `json:"identityId"`
}

type UpdateIdentityUniversalAuthResponse struct {
	UniversalAuth IdentityUniversalAuth `json:"identityUniversalAuth"`
}

type RevokeIdentityUniversalAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityUniversalAuthResponse struct {
	UniversalAuth IdentityUniversalAuth `json:"identityUniversalAuth"`
}

type GetIdentityUniversalAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type GetIdentityUniversalAuthResponse struct {
	UniversalAuth IdentityUniversalAuth `json:"identityUniversalAuth"`
}

type CreateIdentityUniversalAuthClientSecretRequest struct {
	IdentityID   string `json:"identityId"`
	Description  string `json:"description"`
	NumUsesLimit int64  `json:"numUsesLimit"`
	TTL          int64  `json:"ttl"`
}

type CreateIdentityUniversalAuthClientSecretResponse struct {
	ClientSecret     string                            `json:"clientSecret"`
	ClientSecretData IdentityUniversalAuthClientSecret `json:"clientSecretData"`
}

type GetIdentityUniversalAuthClientSecretRequest struct {
	IdentityID     string `json:"identityId"`
	ClientSecretID string `json:"clientSecretId"`
}

type GetIdentityUniversalAuthClientSecretResponse struct {
	ClientSecretData IdentityUniversalAuthClientSecret `json:"clientSecretData"`
}

type RevokeIdentityUniversalAuthClientSecretRequest struct {
	IdentityID     string `json:"identityId"`
	ClientSecretID string `json:"clientSecretId"`
}

type RevokeIdentityUniversalAuthClientSecretResponse struct {
	ClientSecretData IdentityUniversalAuthClientSecret `json:"clientSecretData"`
}

type CreateIdentityTokenAuthTokenRequest struct {
	IdentityID string `json:"identityId"`
	Name       string `json:"name"`
}

type CreateIdentityTokenAuthTokenResponse struct {
	AccessToken string                 `json:"accessToken"`
	TokenData   IdentityTokenAuthToken `json:"tokenData"`
}

type UpdateIdentityTokenAuthTokenRequest struct {
	TokenID string `json:"tokenId"`
	Name    string `json:"name"`
}

type UpdateIdentityTokenAuthTokenResponse struct {
	Token IdentityTokenAuthToken `json:"token"`
}

type GetIdentityTokenAuthTokenRequest struct {
	IdentityID string `json:"identityId"`
	TokenID    string `json:"tokenId"`
}

type GetIdentityTokenAuthTokenResponse struct {
	Token IdentityTokenAuthToken `json:"token"`
}

type RevokeIdentityTokenAuthTokenRequest struct {
	IdentityID string `json:"identityId"`
	TokenID    string `json:"tokenId"`
}

type RevokeIdentityTokenAuthTokenResponse struct {
	Token IdentityTokenAuthToken `json:"token"`
}

type CreateIdentityAwsAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	StsEndpoint             string                         `json:"stsEndpoint,omitempty"`
	AllowedPrincipalArns    string                         `json:"allowedPrincipalArns,omitempty"`
	AllowedAccountIDS       string                         `json:"allowedAccountIds,omitempty"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          *int64                         `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       *int64                         `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit *int64                         `json:"accessTokenNumUsesLimit,omitempty"`
}

type CreateIdentityAwsAuthResponse struct {
	IdentityAwsAuth IdentityAwsAuth `json:"identityAwsAuth"`
}

type UpdateIdentityAwsAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	StsEndpoint             string                         `json:"stsEndpoint,omitempty"`
	AllowedPrincipalArns    string                         `json:"allowedPrincipalArns,omitempty"`
	AllowedAccountIDS       string                         `json:"allowedAccountIds,omitempty"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          *int64                         `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       *int64                         `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit *int64                         `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityAwsAuthResponse struct {
	IdentityAwsAuth IdentityAwsAuth `json:"identityAwsAuth"`
}

type GetIdentityAwsAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type GetIdentityAwsAuthResponse struct {
	IdentityAwsAuth IdentityAwsAuth `json:"identityAwsAuth"`
}

type RevokeIdentityAwsAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityAwsAuthResponse struct {
	IdentityAwsAuth IdentityAwsAuth `json:"identityAwsAuth"`
}

type CreateIdentityAzureAuthRequest struct {
	IdentityID                 string                         `json:"identityId"`
	TenantID                   string                         `json:"tenantId"`
	Resource                   string                         `json:"resource"`
	AllowedServicePrincipalIDS string                         `json:"allowedServicePrincipalIds,omitempty"`
	AccessTokenTrustedIPS      []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL             int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL          int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit    int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type CreateIdentityAzureAuthResponse struct {
	IdentityAzureAuth IdentityAzureAuth `json:"identityAzureAuth"`
}

type UpdateIdentityAzureAuthRequest struct {
	IdentityID                 string                         `json:"identityId"`
	TenantID                   string                         `json:"tenantId"`
	Resource                   string                         `json:"resource,omitempty"`
	AllowedServicePrincipalIDS string                         `json:"allowedServicePrincipalIds"`
	AccessTokenTrustedIPS      []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL             int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL          int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit    int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityAzureAuthResponse struct {
	IdentityAzureAuth IdentityAzureAuth `json:"identityAzureAuth"`
}

type GetIdentityAzureAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type GetIdentityAzureAuthResponse struct {
	IdentityAzureAuth IdentityAzureAuth `json:"identityAzureAuth"`
}

type RevokeIdentityAzureAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityAzureAuthResponse struct {
	IdentityAzureAuth IdentityAzureAuth `json:"identityAzureAuth"`
}

type CreateIdentityGcpAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	Type                    string                         `json:"type"`
	AllowedServiceAccounts  string                         `json:"allowedServiceAccounts,omitempty"`
	AllowedProjects         string                         `json:"allowedProjects,omitempty"`
	AllowedZones            string                         `json:"allowedZones,omitempty"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type CreateIdentityGcpAuthResponse struct {
	IdentityGcpAuth IdentityGcpAuth `json:"identityGcpAuth"`
}

type UpdateIdentityGcpAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	Type                    string                         `json:"type"`
	AllowedServiceAccounts  string                         `json:"allowedServiceAccounts"`
	AllowedProjects         string                         `json:"allowedProjects"`
	AllowedZones            string                         `json:"allowedZones"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityGcpAuthResponse struct {
	IdentityGcpAuth IdentityGcpAuth `json:"identityGcpAuth"`
}

type GetIdentityGcpAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type GetIdentityGcpAuthResponse struct {
	IdentityGcpAuth IdentityGcpAuth `json:"identityGcpAuth"`
}

type RevokeIdentityGcpAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityGcpAuthResponse struct {
	IdentityGcpAuth IdentityGcpAuth `json:"identityGcpAuth"`
}

type CreateIdentityKubernetesAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	KubernetesHost          *string                        `json:"kubernetesHost"`
	CACERT                  string                         `json:"caCert,omitempty"`
	TokenReviewerJwt        string                         `json:"tokenReviewerJwt,omitempty"`
	AllowedNamespaces       string                         `json:"allowedNamespaces"`
	AllowedNames            string                         `json:"allowedNames"`
	AllowedAudience         string                         `json:"allowedAudience"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
	TokenReviewerMode       string                         `json:"tokenReviewMode"`
	GatewayID               *string                        `json:"gatewayId"`
}

type CreateIdentityKubernetesAuthResponse struct {
	IdentityKubernetesAuth IdentityKubernetesAuth `json:"identityKubernetesAuth"`
}

type UpdateIdentityKubernetesAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	KubernetesHost          *string                        `json:"kubernetesHost"`
	CACERT                  string                         `json:"caCert"`
	TokenReviewerJwt        *string                        `json:"tokenReviewerJwt"`
	AllowedNamespaces       string                         `json:"allowedNamespaces"`
	AllowedNames            string                         `json:"allowedNames"`
	AllowedAudience         string                         `json:"allowedAudience"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
	TokenReviewerMode       string                         `json:"tokenReviewMode"`
	GatewayID               *string                        `json:"gatewayId"`
	// Always sent, so a custom configuration applied to a template-linked identity unlinks it.
	TemplateID *string `json:"templateId"`
	// Leaves tokenReviewerJwt out of the request, which keeps the stored JWT. A nil TokenReviewerJwt
	// is sent as null, which clears it.
	KeepTokenReviewerJwt bool `json:"-"`
}

func (request UpdateIdentityKubernetesAuthRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateIdentityKubernetesAuthRequest
	body, err := json.Marshal(plain(request))
	if err != nil || !request.KeepTokenReviewerJwt {
		return body, err
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	delete(fields, "tokenReviewerJwt")
	return json.Marshal(fields)
}

// The API rejects every template-managed connection field on a templated attach, even as null,
// so a template-linked kubernetes auth is written with its own request types that cannot carry them.
type CreateIdentityKubernetesAuthFromTemplateRequest struct {
	IdentityID              string                         `json:"identityId"`
	TemplateID              string                         `json:"templateId"`
	AllowedNamespaces       string                         `json:"allowedNamespaces"`
	AllowedNames            string                         `json:"allowedNames"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

// unlinkIdentityAuthTemplateRequest unlinks a template and changes nothing else: the API leaves
// every field the request omits as it is, so the identity keeps the settings copied onto it.
type unlinkIdentityAuthTemplateRequest struct {
	TemplateID *string `json:"templateId"`
}

type UpdateIdentityKubernetesAuthFromTemplateRequest struct {
	IdentityID              string                         `json:"identityId"`
	TemplateID              string                         `json:"templateId"`
	AllowedNamespaces       string                         `json:"allowedNamespaces"`
	AllowedNames            string                         `json:"allowedNames"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type CreateIdentityOidcAuthResponse struct {
	IdentityOidcAuth IdentityOidcAuth `json:"identityOidcAuth"`
}

type UpdateIdentityOidcAuthResponse struct {
	IdentityOidcAuth IdentityOidcAuth `json:"identityOidcAuth"`
}

type GetIdentityOidcAuthResponse struct {
	IdentityOidcAuth IdentityOidcAuth `json:"identityOidcAuth"`
}

type GetIdentityOidcAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityOidcAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityOidcAuthResponse struct {
	IdentityOidcAuth IdentityOidcAuth `json:"identityOidcAuth"`
}

type CreateIdentityOidcAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	OidcDiscoveryUrl        string                         `json:"oidcDiscoveryUrl"`
	CACERT                  string                         `json:"caCert"`
	BoundIssuer             string                         `json:"boundIssuer"`
	BoundAudiences          string                         `json:"boundAudiences"`
	BoundClaims             map[string]string              `json:"boundClaims"`
	ClaimMetadataMapping    map[string]string              `json:"claimMetadataMapping"`
	BoundSubject            string                         `json:"boundSubject"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityOidcAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	OidcDiscoveryUrl        string                         `json:"oidcDiscoveryUrl"`
	CACERT                  string                         `json:"caCert"`
	BoundIssuer             string                         `json:"boundIssuer"`
	BoundAudiences          string                         `json:"boundAudiences"`
	BoundClaims             map[string]string              `json:"boundClaims"`
	ClaimMetadataMapping    map[string]string              `json:"claimMetadataMapping"`
	BoundSubject            string                         `json:"boundSubject"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
	// Always sent, so a custom configuration applied to a template-linked identity unlinks it.
	TemplateID *string `json:"templateId"`
}

// The API rejects every template-managed provider field on a templated attach, even as null, so a
// template-linked OIDC auth is written with its own request types that cannot carry them.
type CreateIdentityOidcAuthFromTemplateRequest struct {
	IdentityID              string                         `json:"identityId"`
	TemplateID              string                         `json:"templateId"`
	BoundClaims             map[string]string              `json:"boundClaims"`
	ClaimMetadataMapping    map[string]string              `json:"claimMetadataMapping"`
	BoundSubject            string                         `json:"boundSubject"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityOidcAuthFromTemplateRequest struct {
	IdentityID              string                         `json:"identityId"`
	TemplateID              string                         `json:"templateId"`
	BoundClaims             map[string]string              `json:"boundClaims"`
	ClaimMetadataMapping    map[string]string              `json:"claimMetadataMapping"`
	BoundSubject            string                         `json:"boundSubject"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityKubernetesAuthResponse struct {
	IdentityKubernetesAuth IdentityKubernetesAuth `json:"identityKubernetesAuth"`
}

type CreateIdentityTokenAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type CreateIdentityTokenAuthResponse struct {
	IdentityTokenAuth IdentityTokenAuth `json:"identityTokenAuth"`
}

type UpdateIdentityTokenAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityTokenAuthResponse struct {
	IdentityTokenAuth IdentityTokenAuth `json:"identityTokenAuth"`
}

type GetIdentityTokenAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type GetIdentityTokenAuthResponse struct {
	IdentityTokenAuth IdentityTokenAuth `json:"identityTokenAuth"`
}

type RevokeIdentityTokenAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityTokenAuthResponse struct {
	IdentityTokenAuth IdentityTokenAuth `json:"identityTokenAuth"`
}

type GetIdentityKubernetesAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type GetIdentityKubernetesAuthResponse struct {
	IdentityKubernetesAuth IdentityKubernetesAuth `json:"identityKubernetesAuth"`
}

type RevokeIdentityKubernetesAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityKubernetesAuthResponse struct {
	IdentityKubernetesAuth IdentityKubernetesAuth `json:"identityKubernetesAuth"`
}

type IdentityJwtAuth struct {
	ID                      string                  `json:"id"`
	AccessTokenTTL          int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL       int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt               string                  `json:"createdAt"`
	UpdatedAt               string                  `json:"updatedAt"`
	IdentityID              string                  `json:"identityId"`
	ConfigurationType       string                  `json:"configurationType"`
	JwksUrl                 string                  `json:"jwksUrl"`
	JwksCaCert              string                  `json:"jwksCaCert"`
	PublicKeys              []string                `json:"publicKeys"`
	BoundIssuer             string                  `json:"boundIssuer"`
	BoundAudiences          string                  `json:"boundAudiences"`
	BoundClaims             map[string]string       `json:"boundClaims"`
	BoundSubject            string                  `json:"boundSubject"`
}

type IdentityJwtAuthRequest struct {
	IdentityID              string                         `json:"identityId"`
	ConfigurationType       string                         `json:"configurationType"`
	JwksUrl                 string                         `json:"jwksUrl"`
	JwksCaCert              string                         `json:"jwksCaCert"`
	PublicKeys              []string                       `json:"publicKeys"`
	BoundIssuer             string                         `json:"boundIssuer"`
	BoundAudiences          string                         `json:"boundAudiences"`
	BoundClaims             map[string]string              `json:"boundClaims"`
	BoundSubject            string                         `json:"boundSubject"`
	AccessTokenTrustedIPS   []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL          int64                          `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL       int64                          `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit int64                          `json:"accessTokenNumUsesLimit,omitempty"`
}

type IdentityJwtAuthResponse struct {
	IdentityJwtAuth IdentityJwtAuth `json:"identityJwtAuth"`
}

type GetIdentityJwtAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type RevokeIdentityJwtAuthRequest struct {
	IdentityID string `json:"identityId"`
}

type CreateIntegrationAuthRequest struct {
	AccessId            string              `json:"accessId,omitempty"`
	AccessToken         string              `json:"accessToken,omitempty"`
	AWSAssumeIamRoleArn string              `json:"awsAssumeIamRoleArn,omitempty"`
	RefreshToken        string              `json:"refreshToken,omitempty"`
	URL                 string              `json:"url,omitempty"`
	ProjectID           string              `json:"workspaceId"`
	Integration         IntegrationAuthType `json:"integration"`
}

type UpdateIntegrationAuthRequest struct {
	AccessId            string              `json:"accessId,omitempty"`
	AccessToken         string              `json:"accessToken,omitempty"`
	AWSAssumeIamRoleArn string              `json:"awsAssumeIamRoleArn,omitempty"`
	RefreshToken        string              `json:"refreshToken,omitempty"`
	URL                 string              `json:"url,omitempty"`
	Integration         IntegrationAuthType `json:"integration"`
	IntegrationAuthId   string              `json:"integrationAuthId"`
}

type CreateIntegrationAuthResponse struct {
	IntegrationAuth struct {
		ID string `json:"id"`
	} `json:"integrationAuth"`
}

type UpdateIntegrationAuthResponse struct {
	IntegrationAuth struct {
		ID string `json:"id"`
	} `json:"integrationAuth"`
}

type DeleteIntegrationAuthRequest struct {
	ID string `json:"id"`
}

type DeleteIntegrationAuthResponse struct {
	IntegrationAuth struct {
		ID string `json:"id"`
	} `json:"integrationAuth"`
}

type AwsTag struct {
	Key   string `tfsdk:"key" json:"key,omitempty"`
	Value string `tfsdk:"value" json:"value,omitempty"`
}

type IntegrationMetadata struct {
	InitialSyncBehavior string `json:"initialSyncBehavior,omitempty"`
	SecretPrefix        string `json:"secretPrefix"`
	SecretSuffix        string `json:"secretSuffix"`
	MappingBehavior     string `json:"mappingBehavior,omitempty"`
	ShouldAutoRedeploy  bool   `json:"shouldAutoRedeploy,omitempty"`
	MetadataSyncMode    string `json:"metadataSyncMode,omitempty"`

	SecretGCPLabel []struct {
		LabelName  string `json:"labelName,omitempty"`
		LabelValue string `json:"labelValue,omitempty"`
	} `json:"secretGCPLabel,omitempty"`
	SecretAWSTag []AwsTag `json:"secretAWSTag,omitempty"`

	GithubVisibility        string   `json:"githubVisibility,omitempty"`
	GithubVisibilityRepoIDs []string `json:"githubVisibilityRepoIds,omitempty"`
	KMSKeyID                string   `json:"kmsKeyId,omitempty"`
	ShouldDisableDelete     bool     `json:"shouldDisableDelete,omitempty"`
	ShouldEnableDelete      bool     `json:"shouldEnableDelete,omitempty"`
	ShouldMaskSecrets       bool     `json:"shouldMaskSecrets,omitempty"`
	ShouldProtectSecrets    bool     `json:"shouldProtectSecrets,omitempty"`
}
type CreateIntegrationRequest struct {
	IntegrationAuthID   string `json:"integrationAuthId"`
	App                 string `json:"app,omitempty"`
	AppID               string `json:"appId,omitempty"`
	SecretPath          string `json:"secretPath,omitempty"`
	SourceEnvironment   string `json:"sourceEnvironment,omitempty"`
	TargetEnvironment   string `json:"targetEnvironment,omitempty"`
	TargetEnvironmentID string `json:"targetEnvironmentId,omitempty"`
	TargetService       string `json:"targetService,omitempty"`
	TargetServiceID     string `json:"targetServiceId,omitempty"`
	Owner               string `json:"owner,omitempty"`
	URL                 string `json:"url,omitempty"`
	Path                string `json:"path,omitempty"`
	Region              string `json:"region,omitempty"`
	Scope               string `json:"scope,omitempty"`

	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type Integration struct {
	ID                  string              `json:"id"`
	IsActive            bool                `json:"isActive"`
	URL                 string              `json:"url"`
	App                 string              `json:"app"`
	AppID               string              `json:"appId"`
	TargetEnvironment   string              `json:"targetEnvironment"`
	TargetEnvironmentID string              `json:"targetEnvironmentId"`
	TargetService       string              `json:"targetService"`
	TargetServiceID     string              `json:"targetServiceId"`
	Owner               string              `json:"owner"`
	Path                string              `json:"path"`
	Region              string              `json:"region"`
	Scope               string              `json:"scope"`
	Integration         string              `json:"integration"`
	Metadata            IntegrationMetadata `json:"metadata,omitempty"`
	IntegrationAuthID   string              `json:"integrationAuthId"`
	EnvID               string              `json:"envId"`
	SecretPath          string              `json:"secretPath"`

	Environment struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"environment"`
}

type CreateIntegrationResponse struct {
	Integration Integration `json:"integration"`
}

type GetIntegrationRequest struct {
	ID string
}

type GetIntegrationResponse struct {
	Integration Integration `json:"integration"`
}

type UpdateIntegrationRequest struct {
	ID                string
	App               string                 `json:"app,omitempty"`
	AppID             string                 `json:"appId,omitempty"`
	SecretPath        string                 `json:"secretPath,omitempty"`
	TargetEnvironment string                 `json:"targetEnvironment,omitempty"`
	Owner             string                 `json:"owner,omitempty"`
	Environment       string                 `json:"environment,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	IsActive          bool                   `json:"isActive,omitempty"`
	Region            string                 `json:"region,omitempty"`
	Path              string                 `json:"path,omitempty"`
}

type UpdateIntegrationResponse struct {
	Integration Integration `json:"integration"`
}
type SecretApprovalPolicyEnvironment struct {
	Slug string `json:"slug"`
}

type SecretApprovalPolicyApprover struct {
	ID   string `json:"id"`
	Name string `json:"username"`
	Type string `json:"type"`
}

type SecretApprovalPolicyBypasser struct {
	ID   string `json:"id"`
	Name string `json:"username"`
	Type string `json:"type"`
}

type SecretApprovalPolicy struct {
	ID                   string                            `json:"id"`
	ProjectID            string                            `json:"projectId"`
	Name                 string                            `json:"name"`
	Environment          SecretApprovalPolicyEnvironment   `json:"environment"`
	Environments         []SecretApprovalPolicyEnvironment `json:"environments"`
	SecretPath           string                            `json:"secretPath"`
	Approvers            []SecretApprovalPolicyApprover    `json:"approvers"`
	Bypassers            []SecretApprovalPolicyBypasser    `json:"bypassers"`
	RequiredApprovals    int64                             `json:"approvals"`
	EnforcementLevel     string                            `json:"enforcementLevel"`
	AllowedSelfApprovals bool                              `json:"allowedSelfApprovals"`
	BypassForMachineIDs  bool                              `json:"bypassForMachineIdentities"`
	DeletedAt            *string                           `json:"deletedAt"`
}

type CreateSecretApprovalPolicyApprover struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"username"`
}

type CreateSecretApprovalPolicyBypasser struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	Name string `json:"username,omitempty"`
}

type CreateSecretApprovalPolicyRequest struct {
	ProjectID            string                               `json:"workspaceId"`
	Name                 string                               `json:"name,omitempty"`
	Environments         []string                             `json:"environments"`
	Environment          string                               `json:"environment"`
	SecretPath           string                               `json:"secretPath"`
	Approvers            []CreateSecretApprovalPolicyApprover `json:"approvers"`
	Bypassers            []CreateSecretApprovalPolicyBypasser `json:"bypassers,omitempty"`
	RequiredApprovals    int64                                `json:"approvals"`
	EnforcementLevel     string                               `json:"enforcementLevel"`
	AllowedSelfApprovals bool                                 `json:"allowedSelfApprovals"`
	BypassForMachineIDs  *bool                                `json:"bypassForMachineIdentities,omitempty"`
}

type CreateSecretApprovalPolicyResponse struct {
	SecretApprovalPolicy SecretApprovalPolicy `json:"approval"`
}

type GetSecretApprovalPolicyByIDRequest struct {
	ID string
}

type GetSecretApprovalPolicyByIDResponse struct {
	SecretApprovalPolicy SecretApprovalPolicy `json:"approval"`
}

type UpdateSecretApprovalPolicyApprover struct {
	Type         string   `json:"type"`
	ID           string   `json:"id"`
	Name         string   `json:"username"`
	Environments []string `json:"environments"`
}

type UpdateSecretApprovalPolicyBypasser struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	Name string `json:"username,omitempty"`
}

type UpdateSecretApprovalPolicyRequest struct {
	ID                   string
	Name                 string                               `json:"name"`
	SecretPath           string                               `json:"secretPath"`
	Approvers            []UpdateSecretApprovalPolicyApprover `json:"approvers"`
	Bypassers            []UpdateSecretApprovalPolicyBypasser `json:"bypassers,omitempty"`
	RequiredApprovals    int64                                `json:"approvals"`
	EnforcementLevel     string                               `json:"enforcementLevel"`
	AllowedSelfApprovals bool                                 `json:"allowedSelfApprovals"`
	BypassForMachineIDs  *bool                                `json:"bypassForMachineIdentities,omitempty"`
	Environments         []string                             `json:"environments"`
}

type UpdateSecretApprovalPolicyResponse struct {
	SecretApprovalPolicy SecretApprovalPolicy `json:"approval"`
}

type DeleteSecretApprovalPolicyRequest struct {
	ID string
}

type DeleteSecretApprovalPolicyResponse struct {
	SecretApprovalPolicy SecretApprovalPolicy `json:"approval"`
}

type AccessApprovalPolicyApprover struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Type              string `json:"type"`
	Sequence          int64  `json:"sequence"`
	ApprovalsRequired int64  `json:"approvalsRequired"`
}

type AccessApprovalPolicyBypasser struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type AccessApprovalPolicyApprovalsRequired struct {
	NumberOfApprovals int64 `json:"numberOfApprovals"`
	StepNumber        int64 `json:"stepNumber"`
}

type AccessApprovalPolicyEnvironment struct {
	Slug string `json:"slug"`
}

type AccessApprovalPolicy struct {
	ID                    string                            `json:"id"`
	ProjectID             string                            `json:"projectId"`
	Name                  string                            `json:"name"`
	Environments          []AccessApprovalPolicyEnvironment `json:"environments"`
	Environment           AccessApprovalPolicyEnvironment   `json:"environment"`
	SecretPath            string                            `json:"secretPath"`
	Approvers             []AccessApprovalPolicyApprover    `json:"approvers"`
	Bypassers             []AccessApprovalPolicyBypasser    `json:"bypassers"`
	RequiredApprovals     int64                             `json:"approvals"`
	EnforcementLevel      string                            `json:"enforcementLevel"`
	AllowedSelfApprovals  bool                              `json:"allowedSelfApprovals"`
	MaxTimePeriod         *string                           `json:"maxTimePeriod"`
	RequestExpirationTime *string                           `json:"requestExpirationTime"`
	DeletedAt             *string                           `json:"deletedAt"`
}

type CreateAccessApprovalPolicyApprover struct {
	Type     string `json:"type"`
	ID       string `json:"id,omitempty"`
	Name     string `json:"username,omitempty"`
	Sequence int64  `json:"sequence"`
}

type CreateAccessApprovalPolicyBypasser struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	Name string `json:"username,omitempty"`
}

type CreateAccessApprovalPolicyRequest struct {
	ProjectSlug           string                                  `json:"projectSlug"`
	Name                  string                                  `json:"name,omitempty"`
	Environments          []string                                `json:"environments"`
	Environment           string                                  `json:"environment"`
	SecretPath            string                                  `json:"secretPath"`
	Approvers             []CreateAccessApprovalPolicyApprover    `json:"approvers"`
	Bypassers             []CreateAccessApprovalPolicyBypasser    `json:"bypassers,omitempty"`
	RequiredApprovals     int64                                   `json:"approvals"`
	EnforcementLevel      string                                  `json:"enforcementLevel"`
	AllowedSelfApprovals  bool                                    `json:"allowedSelfApprovals"`
	ApprovalsRequired     []AccessApprovalPolicyApprovalsRequired `json:"approvalsRequired,omitempty"`
	MaxTimePeriod         *string                                 `json:"maxTimePeriod"`
	RequestExpirationTime *string                                 `json:"requestExpirationTime"`
}

type CreateAccessApprovalPolicyResponse struct {
	AccessApprovalPolicy AccessApprovalPolicy `json:"approval"`
}

type GetAccessApprovalPolicyByIDRequest struct {
	ID string
}

type GetAccessApprovalPolicyByIDResponse struct {
	AccessApprovalPolicy AccessApprovalPolicy `json:"approval"`
}

type UpdateAccessApprovalPolicyApprover struct {
	Type     string `json:"type"`
	ID       string `json:"id,omitempty"`
	Name     string `json:"username,omitempty"`
	Sequence int64  `json:"sequence"`
}

type UpdateAccessApprovalPolicyBypasser struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	Name string `json:"username,omitempty"`
}

type UpdateAccessApprovalPolicyRequest struct {
	ID                    string
	Name                  string                                  `json:"name"`
	SecretPath            string                                  `json:"secretPath"`
	Environments          []string                                `json:"environments"`
	Approvers             []UpdateAccessApprovalPolicyApprover    `json:"approvers"`
	Bypassers             []UpdateAccessApprovalPolicyBypasser    `json:"bypassers,omitempty"`
	RequiredApprovals     int64                                   `json:"approvals"`
	EnforcementLevel      string                                  `json:"enforcementLevel"`
	AllowedSelfApprovals  bool                                    `json:"allowedSelfApprovals"`
	ApprovalsRequired     []AccessApprovalPolicyApprovalsRequired `json:"approvalsRequired,omitempty"`
	MaxTimePeriod         *string                                 `json:"maxTimePeriod"`
	RequestExpirationTime *string                                 `json:"requestExpirationTime"`
}

type UpdateAccessApprovalPolicyResponse struct {
	AccessApprovalPolicy AccessApprovalPolicy `json:"approval"`
}

type DeleteAccessApprovalPolicyRequest struct {
	ID string
}

type DeleteAccessApprovalPolicyResponse struct {
	AccessApprovalPolicy AccessApprovalPolicy `json:"approval"`
}

type CreateSecretImportRequest struct {
	ProjectID     string             `json:"projectId"`
	Environment   string             `json:"environment"`
	SecretPath    string             `json:"path"`
	IsReplication bool               `json:"isReplication"`
	ImportFrom    SecretImportSource `json:"import"`
}

type SecretImportSource struct {
	SourceProjectID string `json:"sourceProjectId,omitempty"`
	Environment     string `json:"environment"`
	SecretPath      string `json:"path"`
}

type CreateSecretImportResponse struct {
	SecretImport SecretImport `json:"secretImport"`
}

type UpdateSecretImportRequest struct {
	ID            string `json:"id"`
	ProjectID     string `json:"projectId"`
	Environment   string `json:"environment"`
	SecretPath    string `json:"path"`
	IsReplication bool   `json:"isReplication"`
	ImportFrom    struct {
		Environment string `json:"environment"`
		SecretPath  string `json:"path"`
	} `json:"import"`
}

type UpdateSecretImportResponse struct {
	SecretImport SecretImport `json:"secretImport"`
}

type DeleteSecretImportRequest struct {
	ID          string `json:"id"`
	Environment string `json:"environment"`
	ProjectID   string `json:"projectId"`
	SecretPath  string `json:"path"`
}

type DeleteSecretImportResponse struct {
	SecretImport SecretImport `json:"secretImport"`
}

type GetSecretImportByIDRequest struct {
	ID string
}

type GetSecretImportByIDResponse struct {
	SecretImport SecretImportByID `json:"secretImport"`
}

type AppConnection struct {
	Id              string  `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Version         int     `json:"version"`
	OrgId           string  `json:"orgId"`
	ProjectId       *string `json:"projectId"`
	App             string  `json:"app"`
	Method          string  `json:"method"`
	CredentialsHash string  `json:"credentialsHash"`
	GatewayId       *string `json:"gatewayId"`
	GatewayPoolId   *string `json:"gatewayPoolId"`
	// Set when Infisical manages the credentials, so the provider must not send them on update.
	IsPlatformManagedCredentials bool `json:"isPlatformManagedCredentials"`
	IsAutoRotationEnabled        bool `json:"isAutoRotationEnabled"`
	// The non-secret credential fields; the API never returns passwords, keys or tokens.
	Credentials map[string]any `json:"credentials"`
}

type CreateAppConnectionRequest struct {
	App         AppConnectionApp
	Description string                 `json:"description,omitempty"`
	Method      string                 `json:"method"`
	Name        string                 `json:"name"`
	Credentials map[string]interface{} `json:"credentials"`
	ProjectId   string                 `json:"projectId,omitempty"`
}

type CreateAppConnectionWithGateway struct {
	CreateAppConnectionRequest
	GatewayId     *string `json:"gatewayId"`
	GatewayPoolId *string `json:"gatewayPoolId"`
}

type CreateAppConnectionResponse struct {
	AppConnection AppConnection `json:"appConnection"`
}

type GetAppConnectionByIdRequest struct {
	App AppConnectionApp
	ID  string
}

type GetAppConnectionByIdResponse struct {
	AppConnection AppConnection `json:"appConnection"`
}

type UpdateAppConnectionRequest struct {
	ID          string
	App         AppConnectionApp
	Description string                 `json:"description"`
	Method      string                 `json:"method"`
	Name        string                 `json:"name"`
	Credentials map[string]interface{} `json:"credentials,omitempty"`
	ProjectId   string                 `json:"projectId,omitempty"`
}

type UpdateAppConnectionWithGateway struct {
	UpdateAppConnectionRequest
	GatewayId     *string `json:"gatewayId"`
	GatewayPoolId *string `json:"gatewayPoolId"`
}

type UpdateAppConnectionResponse struct {
	AppConnection AppConnection `json:"appConnection"`
}

type DeleteAppConnectionRequest struct {
	App AppConnectionApp
	ID  string
}

type DeleteAppConnectionResponse struct {
	AppConnection AppConnection `json:"appConnection"`
}

// ExternalKms contains the external KMS provider-specific information.
type ExternalKms struct {
	ExternalKmsId       string                 `json:"id"`
	Configuration       map[string]interface{} `json:"configuration"`
	CredentialsHash     string                 `json:"credentialsHash"`
	HasLegacyExternalId bool                   `json:"hasLegacyExternalId"`
}

type ExternalKmsWithKey struct {
	KmsId       string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	ExternalKms ExternalKms `json:"externalKms"`
}

type CreateExternalKmsRequest struct {
	Provider      ExternalKmsProvider
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Configuration map[string]interface{} `json:"configuration"`
}

type GetExternalKmsByIdRequest struct {
	Provider ExternalKmsProvider
	ID       string
}

type UpdateExternalKmsRequest struct {
	Provider      ExternalKmsProvider
	Name          string `json:"name"`
	Description   string `json:"description"`
	ID            string
	Configuration map[string]interface{} `json:"configuration,omitempty"`
}

type DeleteExternalKmsRequest struct {
	Provider ExternalKmsProvider
	ID       string
}

type SecretSyncConnection struct {
	ConnectionID string `json:"id"`
}

type SecretSyncEnvironment struct {
	Slug string `json:"slug"`
}

type SecretSyncFolder struct {
	Path string `json:"path"`
}

type SecretSync struct {
	ID                   string                 `json:"id"`
	Name                 string                 `json:"name"`
	Description          string                 `json:"description"`
	AutoSyncEnabled      bool                   `json:"isAutoSyncEnabled"`
	Version              int                    `json:"version"`
	ProjectID            string                 `json:"projectId"`
	ConnectionID         string                 `json:"connectionId"`
	Connection           SecretSyncConnection   `json:"connection"`
	Environment          SecretSyncEnvironment  `json:"environment"`
	SecretFolder         SecretSyncFolder       `json:"folder"`
	IncludeAllSubFolders bool                   `json:"includeAllSubFolders"`
	SyncOptions          map[string]interface{} `json:"syncOptions"`
	DestinationConfig    map[string]interface{} `json:"destinationConfig"`
	// SyncStatus is null until the first sync is queued.
	SyncStatus      *SecretSyncStatus `json:"syncStatus"`
	LastSyncMessage *string           `json:"lastSyncMessage"`
}

type CreateSecretSyncRequest struct {
	App                  SecretSyncApp
	Name                 string                 `json:"name"`
	ProjectID            string                 `json:"projectId"`
	ConnectionID         string                 `json:"connectionId"`
	Environment          string                 `json:"environment"`
	SecretPath           string                 `json:"secretPath"`
	IncludeAllSubFolders bool                   `json:"includeAllSubFolders"`
	AutoSyncEnabled      bool                   `json:"isAutoSyncEnabled"`
	Description          string                 `json:"description"`
	SyncOptions          map[string]interface{} `json:"syncOptions"`
	DestinationConfig    map[string]interface{} `json:"destinationConfig"`
}

type CreateSecretSyncResponse struct {
	SecretSync SecretSync `json:"secretSync"`
}

type GetSecretSyncByIdRequest struct {
	App SecretSyncApp
	ID  string
}

type GetSecretSyncByIdResponse struct {
	SecretSync SecretSync `json:"secretSync"`
}

type UpdateSecretSyncRequest struct {
	App                  SecretSyncApp
	ID                   string
	Name                 string                 `json:"name,omitempty"`
	ProjectID            string                 `json:"projectId,omitempty"`
	ConnectionID         string                 `json:"connectionId,omitempty"`
	Environment          string                 `json:"environment,omitempty"`
	SecretPath           string                 `json:"secretPath,omitempty"`
	IncludeAllSubFolders bool                   `json:"includeAllSubFolders"`
	AutoSyncEnabled      bool                   `json:"isAutoSyncEnabled"` // no omitempty: it would drop false, so auto sync could never be turned off
	Description          string                 `json:"description"`
	SyncOptions          map[string]interface{} `json:"syncOptions,omitempty"`
	DestinationConfig    map[string]interface{} `json:"destinationConfig,omitempty"`
}

type UpdateSecretSyncResponse struct {
	SecretSync SecretSync `json:"secretSync"`
}

type DeleteSecretSyncRequest struct {
	App SecretSyncApp
	ID  string
}

type DeleteSecretSyncResponse struct {
	SecretSync SecretSync `json:"secretSync"`
}

type CheckDuplicateDestinationRequest struct {
	App               SecretSyncApp
	DestinationConfig map[string]interface{} `json:"destinationConfig"`
	ExcludeSyncId     string                 `json:"excludeSyncId,omitempty"`
	ProjectID         string                 `json:"projectId"`
}

type CheckDuplicateDestinationResponse struct {
	HasDuplicate bool `json:"hasDuplicate"`
}

type CertificateSync struct {
	ID                string                  `json:"id"`
	Name              string                  `json:"name"`
	Description       string                  `json:"description"`
	Destination       string                  `json:"destination"`
	IsAutoSyncEnabled bool                    `json:"isAutoSyncEnabled"`
	ConnectionID      string                  `json:"connectionId"`
	ApplicationID     string                  `json:"applicationId"`
	SyncOptions       map[string]interface{}  `json:"syncOptions"`
	DestinationConfig map[string]interface{}  `json:"destinationConfig"`
	Filters           *CertificateSyncFilters `json:"filters"`
}

// CertificateSyncFilters uses pointers because the API treats an empty list (match nothing) differently from an absent one (no condition).
type CertificateSyncFilters struct {
	ProfileIDs          *[]string                        `json:"profileIds,omitempty"`
	CertificateOrderIDs *[]string                        `json:"certificateOrderIds,omitempty"`
	Metadata            *[]CertificateSyncMetadataFilter `json:"metadata,omitempty"`
}

type CertificateSyncMetadataFilter struct {
	Key   string  `json:"key"`
	Value *string `json:"value,omitempty"`
}

type CertificateSyncCredentials struct {
	ExportPassword string `json:"exportPassword,omitempty"`
}

type CreateCertificateSyncRequest struct {
	App               CertificateSyncApp          `json:"-"`
	Name              string                      `json:"name"`
	Description       string                      `json:"description"`
	ConnectionID      string                      `json:"connectionId"`
	ApplicationID     string                      `json:"applicationId"`
	IsAutoSyncEnabled bool                        `json:"isAutoSyncEnabled"`
	SyncOptions       map[string]interface{}      `json:"syncOptions"`
	DestinationConfig map[string]interface{}      `json:"destinationConfig"`
	Filters           *CertificateSyncFilters     `json:"filters,omitempty"`
	Credentials       *CertificateSyncCredentials `json:"credentials,omitempty"`
}

type UpdateCertificateSyncRequest struct {
	App               CertificateSyncApp          `json:"-"`
	ID                string                      `json:"-"`
	Name              string                      `json:"name"`
	Description       string                      `json:"description"`
	ConnectionID      string                      `json:"connectionId"`
	IsAutoSyncEnabled bool                        `json:"isAutoSyncEnabled"`
	SyncOptions       map[string]interface{}      `json:"syncOptions"`
	DestinationConfig map[string]interface{}      `json:"destinationConfig"`
	Filters           *CertificateSyncFilters     `json:"filters,omitempty"`
	Credentials       *CertificateSyncCredentials `json:"credentials,omitempty"`
}

type GetCertificateSyncByIdRequest struct {
	ID string
}

type DeleteCertificateSyncRequest struct {
	App CertificateSyncApp
	ID  string
}

type CertificateSyncCertificate struct {
	ID                 string                       `json:"id"`
	CertificateSyncID  string                       `json:"pkiSyncId"`
	CertificateID      string                       `json:"certificateId"`
	CertificateOrderID string                       `json:"certificateOrderId"`
	SyncMetadata       *CertificateSyncSyncMetadata `json:"syncMetadata"`
}

type CertificateSyncSyncMetadata struct {
	IsDefault bool `json:"isDefault"`
}

type SetCertificateSyncDefaultCertificateRequest struct {
	App               CertificateSyncApp `json:"-"`
	CertificateSyncID string             `json:"-"`
	CertificateID     string             `json:"certificateId"`
}

type AddCertificateSyncCertificatesRequest struct {
	CertificateSyncID string   `json:"-"`
	CertificateIDs    []string `json:"certificateIds"`
}

type AddCertificateSyncCertificatesResponse struct {
	AddedCertificates []CertificateSyncCertificate `json:"addedCertificates"`
}

type RemoveCertificateSyncCertificatesRequest struct {
	CertificateSyncID string   `json:"-"`
	CertificateIDs    []string `json:"certificateIds"`
}

type ListCertificateSyncCertificatesRequest struct {
	CertificateSyncID string
	Offset            int
	Limit             int
}

type ListCertificateSyncCertificatesResponse struct {
	Certificates []CertificateSyncCertificate `json:"certificates"`
	TotalCount   int                          `json:"totalCount"`
}

type DynamicSecret struct {
	Id               string                 `json:"id"`
	Name             string                 `json:"name"`
	Version          int                    `json:"version"`
	Type             string                 `json:"type"`
	DefaultTTL       string                 `json:"defaultTTL"`
	MaxTTL           string                 `json:"maxTTL"`
	FolderId         string                 `json:"folderId"`
	CreatedAt        string                 `json:"createdAt"`
	UpdatedAt        string                 `json:"updatedAt"`
	UsernameTemplate string                 `json:"usernameTemplate"`
	Metadata         []MetaEntry            `json:"metadata"`
	Inputs           map[string]interface{} `json:"inputs"`
}

type DynamicSecretProviderObject struct {
	Provider DynamicSecretProvider  `json:"type"`
	Inputs   map[string]interface{} `json:"inputs"`
}

type CreateDynamicSecretRequest struct {
	Provider         DynamicSecretProviderObject `json:"provider"`
	Name             string                      `json:"name"`
	ProjectSlug      string                      `json:"projectSlug"`
	EnvironmentSlug  string                      `json:"environmentSlug"`
	Path             string                      `json:"path"`
	DefaultTTL       string                      `json:"defaultTTL"`
	MaxTTL           string                      `json:"maxTTL,omitempty"`
	UsernameTemplate string                      `json:"usernameTemplate,omitempty"`
	Metadata         []MetaEntry                 `json:"metadata"`
}

type CreateDynamicSecretResponse struct {
	DynamicSecret DynamicSecret `json:"dynamicSecret"`
}

type GetDynamicSecretByNameRequest struct {
	ProjectSlug     string
	EnvironmentSlug string
	Path            string
	Name            string
}

type GetDynamicSecretByNameResponse struct {
	DynamicSecret DynamicSecret `json:"dynamicSecret"`
}

type UpdateDynamicSecretData struct {
	Inputs           map[string]interface{} `json:"inputs"`
	DefaultTTL       string                 `json:"defaultTTL"`
	MaxTTL           string                 `json:"maxTTL,omitempty"`
	NewName          string                 `json:"newName,omitempty"`
	Metadata         []MetaEntry            `json:"metadata"`
	UsernameTemplate string                 `json:"usernameTemplate,omitempty"`
}

type UpdateDynamicSecretRequest struct {
	Name            string                  `json:"name"`
	ProjectSlug     string                  `json:"projectSlug"`
	EnvironmentSlug string                  `json:"environmentSlug"`
	Path            string                  `json:"path"`
	Data            UpdateDynamicSecretData `json:"data"`
}

type UpdateDynamicSecretResponse struct {
	DynamicSecret DynamicSecret `json:"dynamicSecret"`
}

type DeleteDynamicSecretRequest struct {
	Name            string `json:"name"`
	ProjectSlug     string `json:"projectSlug"`
	EnvironmentSlug string `json:"environmentSlug"`
	Path            string `json:"path"`
}

type DeleteDynamicSecretResponse struct {
	DynamicSecret DynamicSecret `json:"dynamicSecret"`
}

type CreateGroupRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	Role string `json:"role"`
}

type UpdateGroupRequest struct {
	ID   string
	Name string `json:"name"`
	Slug string `json:"slug"`
	Role string `json:"role"`
}

type DeleteGroupRequest struct {
	ID string
}

type GroupUser struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	IsPartOfGroup bool   `json:"isPartOfGroup"`
}

type AddGroupUserRequest struct {
	GroupID  string
	Username string
}

type RemoveGroupUserRequest struct {
	GroupID  string
	Username string
}

type ListGroupUsersRequest struct {
	GroupID  string
	Username string
}

type ListGroupUsersResponse struct {
	GroupUsers []GroupUser `json:"users"`
	TotalCount int         `json:"totalCount"`
}

type GroupMachineIdentity struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	IsPartOfGroup bool   `json:"isPartOfGroup"`
}

type AddGroupMachineIdentityRequest struct {
	GroupID    string
	IdentityID string
}

type AddGroupMachineIdentityResponse struct{}

type ListGroupMachineIdentitiesRequest struct {
	GroupID string
}

type ListGroupMachineIdentitiesResponse struct {
	MachineIdentities []GroupMachineIdentity `json:"machineIdentities"`
}

type RemoveGroupMachineIdentityRequest struct {
	GroupID    string
	IdentityID string
}

type RemoveGroupMachineIdentityResponse struct{}

type SecretRotationProviderObject struct {
	Provider SecretRotationProvider `json:"type"`
	Inputs   map[string]any         `json:"inputs"`
}

type SecretRotationConnection struct {
	ConnectionID string `json:"id"`
}

type SecretRotationEnvironment struct {
	Slug string `json:"slug"`
}

type SecretRotationFolder struct {
	Path string `json:"path"`
}

type SecretRotationRotateAtUtc struct {
	Hours   int64 `json:"hours"`
	Minutes int64 `json:"minutes"`
}

type SecretRotation struct {
	ID                  string                    `json:"id"`
	Name                string                    `json:"name"`
	Description         string                    `json:"description"`
	AutoRotationEnabled bool                      `json:"isAutoRotationEnabled"`
	ProjectID           string                    `json:"projectId"`
	ConnectionID        string                    `json:"connectionId"`
	Connection          SecretRotationConnection  `json:"connection"`
	Environment         SecretRotationEnvironment `json:"environment"`
	SecretFolder        SecretRotationFolder      `json:"folder"`

	RotationInterval int32                      `json:"rotationInterval"`
	RotateAtUtc      *SecretRotationRotateAtUtc `json:"rotateAtUtc,omitempty"`
	// LastRotatedAt only moves when a rotation saves new credentials, so it tells whether a
	// rotate call that returned an error still rotated.
	LastRotatedAt time.Time `json:"lastRotatedAt"`

	Parameters          map[string]any `json:"parameters"`
	SecretsMapping      map[string]any `json:"secretsMapping"`
	TemporaryParameters map[string]any `json:"temporaryParameters"`
}

type CreateSecretRotationRequest struct {
	Provider SecretRotationProvider

	Name                string `json:"name"`
	Description         string `json:"description"`
	AutoRotationEnabled bool   `json:"isAutoRotationEnabled"`
	ProjectID           string `json:"projectId"`
	ConnectionID        string `json:"connectionId"`
	Environment         string `json:"environment"`
	SecretPath          string `json:"secretPath"`

	RotationInterval int32                     `json:"rotationInterval"`
	RotateAtUtc      SecretRotationRotateAtUtc `json:"rotateAtUtc,omitempty"`

	Parameters          map[string]any `json:"parameters"`
	SecretsMapping      map[string]any `json:"secretsMapping"`
	TemporaryParameters map[string]any `json:"temporaryParameters,omitempty"`
}

type CreateSecretRotationResponse struct {
	SecretRotation SecretRotation `json:"secretRotation"`
}

type GetSecretRotationByIdRequest struct {
	Provider SecretRotationProvider
	ID       string
}

type GetSecretRotationByIdResponse struct {
	SecretRotation SecretRotation `json:"secretRotation"`
}

type UpdateSecretRotationRequest struct {
	Provider SecretRotationProvider
	ID       string

	Name        string `json:"name,omitempty"`
	Description string `json:"description"`
	// Always sent: the API keeps the current value when a field is missing, so omitempty would
	// make it impossible to turn auto rotation off.
	AutoRotationEnabled bool   `json:"isAutoRotationEnabled"`
	ConnectionID        string `json:"connectionId,omitempty"`

	RotationInterval int32                     `json:"rotationInterval"`
	RotateAtUtc      SecretRotationRotateAtUtc `json:"rotateAtUtc,omitempty"`

	Parameters          map[string]any `json:"parameters,omitempty"`
	SecretsMapping      map[string]any `json:"secretsMapping,omitempty"`
	TemporaryParameters map[string]any `json:"temporaryParameters,omitempty"`
}

type UpdateSecretRotationResponse struct {
	SecretRotation SecretRotation `json:"secretRotation"`
}

type DeleteSecretRotationRequest struct {
	Provider SecretRotationProvider
	ID       string
}

type DeleteSecretRotationResponse struct {
	SecretRotation SecretRotation `json:"secretRotation"`
}

type RotateSecretRotationRequest struct {
	Provider SecretRotationProvider
	ID       string
}

type RotateSecretRotationResponse struct {
	SecretRotation SecretRotation `json:"secretRotation"`
}

type ProjectTemplate struct {
	ID           string                    `json:"id"`
	Name         string                    `json:"name"`
	Description  string                    `json:"description"`
	Roles        []Role                    `json:"roles"`
	Environments []Environment             `json:"environments"`
	Identities   []ProjectTemplateIdentity `json:"identities"`
	Users        []ProjectTemplateUser     `json:"users"`
	Groups       []ProjectTemplateGroup    `json:"groups"`
	OrgID        string                    `json:"orgId"`
	CreatedAt    time.Time                 `json:"createdAt"`
	UpdatedAt    time.Time                 `json:"updatedAt"`
	Type         string                    `json:"type"`
}

type Environment struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Position int64  `json:"position"`
}

type Role struct {
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	Permissions []Permission `json:"permissions"`
}

type Permission struct {
	Subject    string         `json:"subject"`
	Action     []string       `json:"action"`
	Conditions map[string]any `json:"conditions,omitempty"`
	Inverted   bool           `json:"inverted"`
}

type ProjectTemplateIdentity struct {
	IdentityID string   `json:"identityId"`
	Roles      []string `json:"roles"`
}

type ProjectTemplateUser struct {
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

type ProjectTemplateGroup struct {
	GroupSlug string   `json:"groupSlug"`
	Roles     []string `json:"roles"`
}

type CreateProjectTemplateRequest struct {
	Name         string                    `json:"name"`
	Description  string                    `json:"description"`
	Type         string                    `json:"type"`
	Roles        []Role                    `json:"roles,omitempty"`
	Environments []Environment             `json:"environments"`
	Identities   []ProjectTemplateIdentity `json:"identities,omitempty"`
	Users        []ProjectTemplateUser     `json:"users,omitempty"`
	Groups       []ProjectTemplateGroup    `json:"groups,omitempty"`
}

type CreateProjectTemplateResponse struct {
	ProjectTemplate ProjectTemplate `json:"projectTemplate"`
}

type GetProjectTemplateByIdRequest struct {
	ID string `json:"id"`
}

type GetProjectTemplateByIdResponse struct {
	ProjectTemplate ProjectTemplate `json:"projectTemplate"`
}

type UpdateProjectTemplateRequest struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Type         string        `json:"type"`
	Roles        []Role        `json:"roles,omitempty"`
	Environments []Environment `json:"environments"`
	// No omitempty: removing these from config must send an explicit [] to clear them server-side.
	Identities []ProjectTemplateIdentity `json:"identities"`
	Users      []ProjectTemplateUser     `json:"users"`
	Groups     []ProjectTemplateGroup    `json:"groups"`
}

type UpdateProjectTemplateResponse struct {
	ProjectTemplate ProjectTemplate `json:"projectTemplate"`
}

type DeleteProjectTemplateResponse struct {
	ProjectTemplate ProjectTemplate `json:"projectTemplate"`
}

// IdentityDetails

type IdentityOrganization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type IdentityDetails struct {
	Organization IdentityOrganization `json:"organization"`
}

type GetIdentityDetailsResponse struct {
	IdentityDetails IdentityDetails `json:"identityDetails"`
}

type KMSKey struct {
	ID                  string    `json:"id"`
	Description         string    `json:"description"`
	IsDisabled          bool      `json:"isDisabled"`
	IsExportable        *bool     `json:"isExportable"`
	OrgId               string    `json:"orgId"`
	Name                string    `json:"name"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
	ProjectId           string    `json:"projectId"`
	KeyUsage            string    `json:"keyUsage"`
	Version             int       `json:"version"`
	EncryptionAlgorithm string    `json:"encryptionAlgorithm"`
}

type CreateKMSKeyRequest struct {
	ProjectId           string `json:"projectId"`
	Name                string `json:"name"`
	Description         string `json:"description,omitempty"`
	KeyUsage            string `json:"keyUsage,omitempty"`
	EncryptionAlgorithm string `json:"encryptionAlgorithm,omitempty"`
	IsExportable        *bool  `json:"isExportable,omitempty"`
}

type CreateKMSKeyResponse struct {
	Key KMSKey `json:"key"`
}

type GetKMSKeyRequest struct {
	KeyId string
}

type GetKMSKeyResponse struct {
	Key KMSKey `json:"key"`
}

type GetKMSKeyByNameRequest struct {
	KeyName   string
	ProjectId string
}

type GetKMSKeyByNameResponse struct {
	Key KMSKey `json:"key"`
}

type ListKMSKeysRequest struct {
	ProjectId      string
	Offset         *int
	Limit          *int
	OrderBy        *string
	OrderDirection *string
	Search         *string
}

type ListKMSKeysResponse struct {
	Keys       []KMSKey `json:"keys"`
	TotalCount int      `json:"totalCount"`
}

type UpdateKMSKeyRequest struct {
	KeyId       string `json:"-"`
	Name        string `json:"name,omitempty"`
	IsDisabled  *bool  `json:"isDisabled,omitempty"`
	Description string `json:"description,omitempty"`
}

type UpdateKMSKeyResponse struct {
	Key KMSKey `json:"key"`
}

type DeleteKMSKeyRequest struct {
	KeyId string
}

type DeleteKMSKeyResponse struct {
	Key KMSKey `json:"key"`
}

type GetKMSKeyPublicKeyRequest struct {
	KeyId string
}

type GetKMSKeyPublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

type GetKMSKeySigningAlgorithmsRequest struct {
	KeyId string
}

type GetKMSKeySigningAlgorithmsResponse struct {
	SigningAlgorithms []string `json:"signingAlgorithms"`
}

type CertificateAuthorityConfiguration struct {
	Type           string `json:"type,omitempty"`
	CommonName     string `json:"commonName,omitempty"`
	Organization   string `json:"organization,omitempty"`
	OU             string `json:"ou,omitempty"`
	Country        string `json:"country,omitempty"`
	Province       string `json:"province,omitempty"`
	Locality       string `json:"locality,omitempty"`
	KeyAlgorithm   string `json:"keyAlgorithm,omitempty"`
	MaxPathLength  *int   `json:"maxPathLength,omitempty"`
	ParentCaId     string `json:"parentCaId,omitempty"`
	DN             string `json:"dn,omitempty"`
	SerialNumber   string `json:"serialNumber,omitempty"`
	ActiveCaCertId string `json:"activeCaCertId,omitempty"`
	KeySource      string `json:"keySource,omitempty"`
	HsmConnectorId string `json:"hsmConnectorId,omitempty"`
	Region         string `json:"region,omitempty"`

	// ACME-specific fields
	DNSAppConnectionId string                 `json:"dnsAppConnectionId,omitempty"`
	DNSProviderConfig  map[string]interface{} `json:"dnsProviderConfig,omitempty"`
	DirectoryUrl       string                 `json:"directoryUrl,omitempty"`
	AccountEmail       string                 `json:"accountEmail,omitempty"`
	EABKid             string                 `json:"eabKid,omitempty"`
	EABHmacKey         string                 `json:"eabHmacKey,omitempty"`

	// ADCS-specific fields
	AzureAdcsConnectionId string `json:"azureAdcsConnectionId,omitempty"`

	// DigiCert-specific fields
	AppConnectionId string                     `json:"appConnectionId,omitempty"`
	DigiCertOrgId   *int                       `json:"organizationId,omitempty"`
	ProductNameId   string                     `json:"productNameId,omitempty"`
	Purpose         string                     `json:"purpose,omitempty"`
	VerifiedContact *DigiCertCAVerifiedContact `json:"verifiedContact,omitempty"`
}

type DigiCertCAVerifiedContact struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	JobTitle  string `json:"jobTitle"`
	Telephone string `json:"telephone"`
}

type CertificateAuthority struct {
	ProjectId            string                            `json:"projectId"`
	EnableDirectIssuance bool                              `json:"enableDirectIssuance"`
	Name                 string                            `json:"name"`
	Id                   string                            `json:"id"`
	Status               string                            `json:"status"`
	Type                 string                            `json:"type"`
	Configuration        CertificateAuthorityConfiguration `json:"configuration"`
}

type CreateInternalCARequest struct {
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type CreateInternalCAResponse struct {
	CertificateAuthority
}

type GetCARequest struct {
	CAId string
}

type GetCAResponse struct {
	CertificateAuthority
}

type UpdateInternalCARequest struct {
	CAId          string                            `json:"-"`
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type UpdateInternalCAResponse struct {
	CertificateAuthority
}

type DeleteCARequest struct {
	CAId string
}

type DeleteCAResponse struct {
	CertificateAuthority
}

type CreateACMECARequest struct {
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type CreateACMECAResponse struct {
	CertificateAuthority
}

type UpdateACMECARequest struct {
	CAId          string                            `json:"-"`
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type UpdateACMECAResponse struct {
	CertificateAuthority
}

type CreateADCSCARequest struct {
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type CreateADCSCAResponse struct {
	CertificateAuthority
}

type UpdateADCSCARequest struct {
	CAId          string                            `json:"-"`
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type UpdateADCSCAResponse struct {
	CertificateAuthority
}

type CreateDigiCertCARequest struct {
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type CreateDigiCertCAResponse struct {
	CertificateAuthority
}

type UpdateDigiCertCARequest struct {
	CAId          string                            `json:"-"`
	Name          string                            `json:"name"`
	Status        string                            `json:"status"`
	Configuration CertificateAuthorityConfiguration `json:"configuration"`
}

type UpdateDigiCertCAResponse struct {
	CertificateAuthority
}

type CertificatePolicySubject struct {
	Type     string   `json:"type"`
	Allowed  []string `json:"allowed,omitempty"`
	Required []string `json:"required,omitempty"`
	Denied   []string `json:"denied,omitempty"`
}

type CertificatePolicySAN struct {
	Type     string   `json:"type"`
	Allowed  []string `json:"allowed,omitempty"`
	Required []string `json:"required,omitempty"`
	Denied   []string `json:"denied,omitempty"`
}

type CertificatePolicyKeyUsages struct {
	Allowed  *[]string `json:"allowed,omitempty"`
	Required *[]string `json:"required,omitempty"`
	Denied   *[]string `json:"denied,omitempty"`
}

type CertificatePolicyExtendedKeyUsages struct {
	Allowed  *[]string `json:"allowed,omitempty"`
	Required *[]string `json:"required,omitempty"`
	Denied   *[]string `json:"denied,omitempty"`
}

type CertificatePolicyAlgorithms struct {
	Signature    []string `json:"signature,omitempty"`
	KeyAlgorithm []string `json:"keyAlgorithm,omitempty"`
}

type CertificatePolicyValidity struct {
	Max string `json:"max,omitempty"`
}

type CertificatePolicyBasicConstraints struct {
	IsCA          string `json:"isCA,omitempty"`
	MaxPathLength *int64 `json:"maxPathLength,omitempty"`
}

type CertificatePolicy struct {
	Id                string                              `json:"id"`
	ProjectId         string                              `json:"projectId"`
	Name              string                              `json:"name"`
	Description       string                              `json:"description,omitempty"`
	Subject           []CertificatePolicySubject          `json:"subject,omitempty"`
	Sans              []CertificatePolicySAN              `json:"sans,omitempty"`
	KeyUsages         *CertificatePolicyKeyUsages         `json:"keyUsages,omitempty"`
	ExtendedKeyUsages *CertificatePolicyExtendedKeyUsages `json:"extendedKeyUsages,omitempty"`
	Algorithms        *CertificatePolicyAlgorithms        `json:"algorithms,omitempty"`
	Validity          *CertificatePolicyValidity          `json:"validity,omitempty"`
	BasicConstraints  *CertificatePolicyBasicConstraints  `json:"basicConstraints,omitempty"`
	CreatedAt         string                              `json:"createdAt"`
	UpdatedAt         string                              `json:"updatedAt"`
}

type CreateCertificatePolicyRequest struct {
	Name              string                              `json:"name"`
	Description       string                              `json:"description,omitempty"`
	Subject           []CertificatePolicySubject          `json:"subject,omitempty"`
	Sans              []CertificatePolicySAN              `json:"sans,omitempty"`
	KeyUsages         *CertificatePolicyKeyUsages         `json:"keyUsages,omitempty"`
	ExtendedKeyUsages *CertificatePolicyExtendedKeyUsages `json:"extendedKeyUsages,omitempty"`
	Algorithms        *CertificatePolicyAlgorithms        `json:"algorithms,omitempty"`
	Validity          *CertificatePolicyValidity          `json:"validity,omitempty"`
	BasicConstraints  *CertificatePolicyBasicConstraints  `json:"basicConstraints,omitempty"`
}

type CreateCertificatePolicyResponse struct {
	CertificatePolicy CertificatePolicy `json:"certificatePolicy"`
}

type GetCertificatePolicyRequest struct {
	PolicyId string
}

type GetCertificatePolicyResponse struct {
	CertificatePolicy CertificatePolicy `json:"certificatePolicy"`
}

type UpdateCertificatePolicyRequest struct {
	PolicyId          string                              `json:"-"`
	Name              string                              `json:"name,omitempty"`
	Description       string                              `json:"description"`
	Subject           []CertificatePolicySubject          `json:"subject"`
	Sans              []CertificatePolicySAN              `json:"sans"`
	KeyUsages         *CertificatePolicyKeyUsages         `json:"keyUsages"`
	ExtendedKeyUsages *CertificatePolicyExtendedKeyUsages `json:"extendedKeyUsages"`
	Algorithms        *CertificatePolicyAlgorithms        `json:"algorithms"`
	Validity          *CertificatePolicyValidity          `json:"validity"`
	BasicConstraints  *CertificatePolicyBasicConstraints  `json:"basicConstraints"`
}

type UpdateCertificatePolicyResponse struct {
	CertificatePolicy CertificatePolicy `json:"certificatePolicy"`
}

type DeleteCertificatePolicyRequest struct {
	PolicyId string
}

type DeleteCertificatePolicyResponse struct {
	CertificatePolicy CertificatePolicy `json:"certificatePolicy"`
}

type CertificateProfileAcmeConfig struct {
	Id           string `json:"id"`
	DirectoryUrl string `json:"directoryUrl"`
}

type CertificateProfileDefaults struct {
	TtlDays            *int     `json:"ttlDays,omitempty"`
	CommonName         string   `json:"commonName,omitempty"`
	KeyAlgorithm       string   `json:"keyAlgorithm,omitempty"`
	SignatureAlgorithm string   `json:"signatureAlgorithm,omitempty"`
	KeyUsages          []string `json:"keyUsages,omitempty"`
	ExtendedKeyUsages  []string `json:"extendedKeyUsages,omitempty"`
	Organization       string   `json:"organization,omitempty"`
	OrganizationalUnit string   `json:"organizationalUnit,omitempty"`
	Country            string   `json:"country,omitempty"`
	State              string   `json:"state,omitempty"`
	Locality           string   `json:"locality,omitempty"`
	DomainComponents   []string `json:"domainComponents,omitempty"`
}

type CertificateProfile struct {
	Id                  string                      `json:"id"`
	ProjectId           string                      `json:"projectId"`
	CaId                string                      `json:"caId,omitempty"`
	CertificatePolicyId string                      `json:"certificatePolicyId"`
	Slug                string                      `json:"slug"`
	Description         *string                     `json:"description,omitempty"`
	IssuerType          string                      `json:"issuerType"`
	Defaults            *CertificateProfileDefaults `json:"defaults,omitempty"`
	CreatedAt           string                      `json:"createdAt"`
	UpdatedAt           string                      `json:"updatedAt"`
}

type CreateCertificateProfileRequest struct {
	CaId                string                      `json:"caId,omitempty"`
	CertificatePolicyId string                      `json:"certificatePolicyId"`
	Slug                string                      `json:"slug"`
	Description         *string                     `json:"description,omitempty"`
	IssuerType          string                      `json:"issuerType,omitempty"`
	Defaults            *CertificateProfileDefaults `json:"defaults,omitempty"`
}

type CreateCertificateProfileResponse struct {
	CertificateProfile CertificateProfile `json:"certificateProfile"`
}

type GetCertificateProfileRequest struct {
	ProfileId      string
	IncludeConfigs bool
}

type GetCertificateProfileResponse struct {
	CertificateProfile CertificateProfile `json:"certificateProfile"`
}

type UpdateCertificateProfileRequest struct {
	ProfileId   string                      `json:"-"`
	Slug        string                      `json:"slug,omitempty"`
	IssuerType  string                      `json:"issuerType,omitempty"`
	Description *string                     `json:"description"`
	Defaults    *CertificateProfileDefaults `json:"defaults"`
}

type UpdateCertificateProfileResponse struct {
	CertificateProfile CertificateProfile `json:"certificateProfile"`
}

type DeleteCertificateProfileRequest struct {
	ProfileId string
}

type DeleteCertificateProfileResponse struct {
	CertificateProfile CertificateProfile `json:"certificateProfile"`
}

type CACertificate struct {
	Certificate      string `json:"certificate"`
	CertificateChain string `json:"certificateChain"`
	SerialNumber     string `json:"serialNumber"`
	Version          int    `json:"version,omitempty"`
}

type GenerateCACertificateRequest struct {
	CaId          string `json:"-"`
	NotBefore     string `json:"notBefore"`
	NotAfter      string `json:"notAfter"`
	MaxPathLength *int   `json:"maxPathLength,omitempty"`
	ParentCaId    string `json:"parentCaId,omitempty"`
}

type GenerateCACertificateResponse struct {
	CertId           string `json:"certId"`
	Certificate      string `json:"certificate"`
	CertificateChain string `json:"certificateChain"`
	SerialNumber     string `json:"serialNumber"`
}

type GetCACertificateRequest struct {
	CaId string
}

type GetCACertificateResponse struct {
	CertId           string `json:"certId"`
	Certificate      string `json:"certificate"`
	CertificateChain string `json:"certificateChain"`
	SerialNumber     string `json:"serialNumber"`
}

type GetSpecificCACertificateRequest struct {
	CaId   string
	CertId string
}

type GetSpecificCACertificateResponse struct {
	CertId           string  `json:"certId"`
	Certificate      string  `json:"certificate"`
	CertificateChain string  `json:"certificateChain"`
	SerialNumber     string  `json:"serialNumber"`
	NotBefore        *string `json:"notBefore,omitempty"`
	NotAfter         *string `json:"notAfter,omitempty"`
	MaxPathLength    *int64  `json:"maxPathLength,omitempty"`
	ParentCaId       *string `json:"parentCaId,omitempty"`
}

type CertificateBasicConstraints struct {
	IsCA       bool `json:"isCA"`
	PathLength *int `json:"pathLength,omitempty"`
}

type Certificate struct {
	Id                         string                       `json:"id"`
	ProjectId                  string                       `json:"projectId"`
	ProfileId                  string                       `json:"profileId"`
	OrderId                    string                       `json:"orderId,omitempty"`
	ApplicationId              string                       `json:"applicationId,omitempty"`
	Status                     string                       `json:"status"` // pending, issued, failed
	CommonName                 string                       `json:"commonName"`
	AltNames                   interface{}                  `json:"altNames,omitempty"`
	SerialNumber               string                       `json:"serialNumber,omitempty"`
	NotBefore                  string                       `json:"notBefore,omitempty"`
	NotAfter                   string                       `json:"notAfter,omitempty"`
	Certificate                string                       `json:"certificate,omitempty"`
	PrivateKey                 string                       `json:"privateKey,omitempty"`
	CertificateChain           string                       `json:"certificateChain,omitempty"`
	KeyAlgorithm               string                       `json:"keyAlgorithm,omitempty"`
	SignatureAlgorithm         string                       `json:"signatureAlgorithm,omitempty"`
	KeyUsages                  []string                     `json:"keyUsages,omitempty"`
	ExtendedKeyUsages          []string                     `json:"extendedKeyUsages,omitempty"`
	SubjectOrganization        string                       `json:"subjectOrganization,omitempty"`
	SubjectOrganizationalUnit  string                       `json:"subjectOrganizationalUnit,omitempty"`
	SubjectCountry             string                       `json:"subjectCountry,omitempty"`
	SubjectState               string                       `json:"subjectState,omitempty"`
	SubjectLocality            string                       `json:"subjectLocality,omitempty"`
	SubjectDomainComponents    string                       `json:"subjectDomainComponents,omitempty"`
	BasicConstraints           *CertificateBasicConstraints `json:"basicConstraints,omitempty"`
	CaId                       string                       `json:"caId,omitempty"`
	CaType                     *string                      `json:"caType,omitempty"`
	DeletedAt                  string                       `json:"deletedAt,omitempty"`
	HasPrivateKey              *bool                        `json:"hasPrivateKey,omitempty"`
	RenewedByCertificateId     string                       `json:"renewedByCertificateId,omitempty"`
	RenewedFromCertificateId   string                       `json:"renewedFromCertificateId,omitempty"`
	LatestRenewalCertificateId *string                      `json:"latestRenewalCertificateId,omitempty"`
	Metadata                   []MetaEntry                  `json:"metadata,omitempty"`
	FriendlyName               string                       `json:"friendlyName,omitempty"`
	Source                     string                       `json:"source,omitempty"`
	RevokedAt                  string                       `json:"revokedAt,omitempty"`
	FingerprintSha256          string                       `json:"fingerprintSha256,omitempty"`
	Subject                    *CertificateSubject          `json:"subject,omitempty"`
	Fingerprints               *CertificateFingerprints     `json:"fingerprints,omitempty"`
	CreatedAt                  string                       `json:"createdAt"`
	UpdatedAt                  string                       `json:"updatedAt"`
}

type CertificateSubject struct {
	Organization       string   `json:"organization,omitempty"`
	OrganizationalUnit string   `json:"organizationalUnit,omitempty"`
	Country            string   `json:"country,omitempty"`
	State              string   `json:"state,omitempty"`
	Locality           string   `json:"locality,omitempty"`
	DomainComponents   []string `json:"domainComponents,omitempty"`
}

type CertificateFingerprints struct {
	Sha256 string `json:"sha256"`
}

type CertificateAltName struct {
	Type  string `json:"type"` // e.g., "dns_name", "ip_address", "email", "uri"
	Value string `json:"value"`
}

type CertificateAttributes struct {
	TTL                string               `json:"ttl,omitempty"`
	CommonName         string               `json:"commonName,omitempty"`
	Organization       string               `json:"organization,omitempty"`
	OU                 string               `json:"ou,omitempty"`
	Country            string               `json:"country,omitempty"`
	Province           string               `json:"province,omitempty"`
	Locality           string               `json:"locality,omitempty"`
	DomainComponents   []string             `json:"domainComponents,omitempty"`
	KeyUsages          []string             `json:"keyUsages,omitempty"`
	ExtendedKeyUsages  []string             `json:"extendedKeyUsages,omitempty"`
	AltNames           []CertificateAltName `json:"altNames,omitempty"`
	SignatureAlgorithm string               `json:"signatureAlgorithm,omitempty"`
	KeyAlgorithm       string               `json:"keyAlgorithm,omitempty"`
	NotBefore          string               `json:"notBefore,omitempty"`
	NotAfter           string               `json:"notAfter,omitempty"`
}

type RequestCertificateRequest struct {
	ProfileId            string                 `json:"profileId"`
	ApplicationId        string                 `json:"applicationId,omitempty"`
	CSR                  string                 `json:"csr,omitempty"`
	Attributes           *CertificateAttributes `json:"attributes,omitempty"`
	RemoveRootsFromChain bool                   `json:"removeRootsFromChain,omitempty"`
	Metadata             []MetaEntry            `json:"metadata,omitempty"`
}

type CertificateResponse struct {
	CertificateId        string `json:"certificateId"`
	Certificate          string `json:"certificate"`
	IssuingCaCertificate string `json:"issuingCaCertificate"`
	CertificateChain     string `json:"certificateChain"`
	SerialNumber         string `json:"serialNumber"`
	PrivateKey           string `json:"privateKey"`
}

type RequestCertificateResponse struct {
	Certificate          CertificateResponse `json:"certificate"`
	CertificateRequestId string              `json:"certificateRequestId"`
}

type GetCertificateRequest struct {
	CertificateId  string
	IncludeDeleted bool
}

type GetCertificateResponse struct {
	Certificate Certificate `json:"certificate"`
}

type RenewCertificateRequest struct {
	CertificateId    string                 `json:"-"`
	RenewalKeySource string                 `json:"renewalKeySource,omitempty"`
	CSR              string                 `json:"csr,omitempty"`
	Attributes       *CertificateAttributes `json:"attributes,omitempty"`
}

type RenewCertificateResponse struct {
	CertificateId        string `json:"certificateId"`
	CertificateRequestId string `json:"certificateRequestId"`
	Certificate          string `json:"certificate"`
	CertificateChain     string `json:"certificateChain"`
	IssuingCaCertificate string `json:"issuingCaCertificate"`
	SerialNumber         string `json:"serialNumber"`
	PrivateKey           string `json:"privateKey"`
}

type UpdateCertificateMetadataRequest struct {
	CertificateId string      `json:"-"`
	Metadata      []MetaEntry `json:"metadata"`
}

type RevokeCertificateRequest struct {
	CertificateId    string `json:"-"`
	RevocationReason string `json:"revocationReason"`
}

type DeleteCertificateRequest struct {
	CertificateId string
}

type GetCertificateBundleResponse struct {
	Certificate      string `json:"certificate"`
	CertificateChain string `json:"certificateChain"`
	PrivateKey       string `json:"privateKey"`
	SerialNumber     string `json:"serialNumber"`
}

type GetCertificateBodyResponse struct {
	Certificate      string `json:"certificate"`
	CertificateChain string `json:"certificateChain"`
	SerialNumber     string `json:"serialNumber"`
}

type GetCertificateRequestStatusRequest struct {
	RequestId string
}

type GetCertificateRequestStatusResponse struct {
	Status           string  `json:"status"`
	Certificate      *string `json:"certificate,omitempty"`
	CertificateId    *string `json:"certificateId,omitempty"`
	CertificateChain *string `json:"certificateChain,omitempty"`
	PrivateKey       *string `json:"privateKey,omitempty"`
	SerialNumber     *string `json:"serialNumber,omitempty"`
	ErrorMessage     *string `json:"errorMessage,omitempty"`
	CreatedAt        string  `json:"createdAt"`
	UpdatedAt        string  `json:"updatedAt"`
}

type OrgRole struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Slug        string `json:"slug"`
	// Permissions can have multiple structures
	Permissions []map[string]any `json:"permissions"`
}

type CreateOrgRoleRequest struct {
	Slug        string           `json:"slug"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Permissions []map[string]any `json:"permissions"`
}

type CreateOrgRoleResponse struct {
	Role OrgRole `json:"role"`
}

type UpdateOrgRoleRequest struct {
	RoleId      string
	Slug        string           `json:"slug,omitempty"`
	Name        string           `json:"name,omitempty"`
	Description string           `json:"description,omitempty"`
	Permissions []map[string]any `json:"permissions,omitempty"`
}

type UpdateOrgRoleResponse struct {
	Role OrgRole `json:"role"`
}

type DeleteOrgRoleRequest struct {
	RoleId string
}

type DeleteOrgRoleResponse struct {
	Role OrgRole `json:"role"`
}

type GetOrgRoleBySlugRequest struct {
	RoleSlug string
}

type GetOrgRoleBySlugResponse struct {
	Role OrgRole `json:"role"`
}

type GetOrgRoleByIdRequest struct {
	RoleId string
}

type GetOrgRoleByIdResponse struct {
	Role OrgRole `json:"role"`
}

// ProjectScopedIdentity

type ProjectScopedIdentity struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name"`
	OrgID               string      `json:"orgId"`
	ProjectID           string      `json:"projectId"`
	HasDeleteProtection bool        `json:"hasDeleteProtection"`
	IsDisabled          bool        `json:"isDisabled"`
	AuthMethods         []string    `json:"authMethods"`
	CreatedAt           time.Time   `json:"createdAt"`
	UpdatedAt           time.Time   `json:"updatedAt"`
	Metadata            []MetaEntry `json:"metadata"`
}

type CreateProjectScopedIdentityRequest struct {
	ProjectID           string                              `json:"-"`
	Name                string                              `json:"name"`
	HasDeleteProtection bool                                `json:"hasDeleteProtection"`
	IsDisabled          *bool                               `json:"isDisabled,omitempty"`
	Metadata            []CreateMetaEntry                   `json:"metadata,omitempty"`
	Roles               []CreateProjectIdentityRequestRoles `json:"roles,omitempty"`
}

type CreateProjectScopedIdentityResponse struct {
	Identity ProjectScopedIdentity `json:"identity"`
}

type GetProjectScopedIdentityRequest struct {
	ProjectID  string
	IdentityID string
}

type GetProjectScopedIdentityResponse struct {
	Identity ProjectScopedIdentity `json:"identity"`
}

type UpdateProjectScopedIdentityRequest struct {
	ProjectID           string            `json:"-"`
	IdentityID          string            `json:"-"`
	Name                string            `json:"name,omitempty"`
	HasDeleteProtection bool              `json:"hasDeleteProtection"`
	Metadata            []CreateMetaEntry `json:"metadata"`
}

type UpdateProjectScopedIdentityResponse struct {
	Identity ProjectScopedIdentity `json:"identity"`
}

// UpdateProjectScopedIdentityStatusRequest disables or enables a project-scoped identity.
// IsDisabled has no omitempty, because false (enable) is a value the endpoint must receive.
type UpdateProjectScopedIdentityStatusRequest struct {
	ProjectID  string `json:"-"`
	IdentityID string `json:"-"`
	IsDisabled bool   `json:"isDisabled"`
}

type DeleteProjectScopedIdentityRequest struct {
	ProjectID  string
	IdentityID string
}

type DeleteProjectScopedIdentityResponse struct {
	Identity ProjectScopedIdentity `json:"identity"`
}

type UpdateProjectScopedIdentityRolesRequest struct {
	ProjectID  string                              `json:"-"`
	IdentityID string                              `json:"-"`
	Roles      []CreateProjectIdentityRequestRoles `json:"roles"`
}

type PkiApplication struct {
	Id          string    `json:"id"`
	ProjectId   string    `json:"projectId"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CreatePkiApplicationRequest struct {
	Name        string   `json:"name"`
	Description *string  `json:"description,omitempty"`
	ProfileIds  []string `json:"profileIds,omitempty"`
}

type CreatePkiApplicationResponse struct {
	Application PkiApplication `json:"application"`
}

type GetPkiApplicationRequest struct {
	ApplicationId string
}

type GetPkiApplicationResponse struct {
	Application PkiApplication `json:"application"`
}

type UpdatePkiApplicationRequest struct {
	ApplicationId string  `json:"-"`
	Name          string  `json:"name,omitempty"`
	Description   *string `json:"description"`
}

type UpdatePkiApplicationResponse struct {
	Application PkiApplication `json:"application"`
}

type DeletePkiApplicationRequest struct {
	ApplicationId string
}

type DeletePkiApplicationResponse struct {
	Application PkiApplication `json:"application"`
}

type PkiApplicationProfile struct {
	ApplicationId      string    `json:"applicationId"`
	ProfileId          string    `json:"profileId"`
	ProfileSlug        string    `json:"profileSlug"`
	ProfileDescription *string   `json:"profileDescription,omitempty"`
	EstConfigId        *string   `json:"estConfigId,omitempty"`
	ApiConfigId        *string   `json:"apiConfigId,omitempty"`
	AcmeConfigId       *string   `json:"acmeConfigId,omitempty"`
	ScepConfigId       *string   `json:"scepConfigId,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type ListPkiApplicationProfilesRequest struct {
	ApplicationId string
}

type ListPkiApplicationProfilesResponse struct {
	Profiles []PkiApplicationProfile `json:"profiles"`
}

type AttachPkiApplicationProfilesRequest struct {
	ApplicationId string   `json:"-"`
	ProfileIds    []string `json:"profileIds"`
}

type AttachPkiApplicationProfilesResponse struct {
	Profiles []PkiApplicationProfile `json:"profiles"`
}

type DetachPkiApplicationProfileRequest struct {
	ApplicationId string
	ProfileId     string
}

type DetachPkiApplicationProfileResponse struct {
	ApplicationId string `json:"applicationId"`
	ProfileId     string `json:"profileId"`
}

type PkiApplicationMemberDetails struct {
	Email    *string `json:"email,omitempty"`
	Username *string `json:"username,omitempty"`
}

type PkiApplicationMember struct {
	MembershipId    string                       `json:"membershipId"`
	ApplicationId   string                       `json:"applicationId"`
	ActorUserId     *string                      `json:"actorUserId,omitempty"`
	ActorIdentityId *string                      `json:"actorIdentityId,omitempty"`
	ActorGroupId    *string                      `json:"actorGroupId,omitempty"`
	Role            string                       `json:"role"`
	CustomRoleId    *string                      `json:"customRoleId,omitempty"`
	CreatedAt       time.Time                    `json:"createdAt"`
	UpdatedAt       time.Time                    `json:"updatedAt"`
	Details         *PkiApplicationMemberDetails `json:"details,omitempty"`
}

type AddPkiApplicationUserMembersRequest struct {
	ApplicationId string   `json:"-"`
	Emails        []string `json:"emails,omitempty"`
	Role          string   `json:"role"`
}

type AddPkiApplicationUserMembersResponse struct {
	Memberships []PkiApplicationMember `json:"memberships"`
	Skipped     []string               `json:"skipped"`
	Unresolved  []string               `json:"unresolved"`
}

type ListPkiApplicationUserMembersRequest struct {
	ApplicationId string
}

type ListPkiApplicationUserMembersResponse struct {
	Memberships []PkiApplicationMember `json:"memberships"`
}

type UpdatePkiApplicationUserMemberRoleRequest struct {
	ApplicationId string `json:"-"`
	UserId        string `json:"-"`
	Role          string `json:"role"`
}

type UpdatePkiApplicationUserMemberRoleResponse struct {
	Membership PkiApplicationMember `json:"membership"`
}

type RemovePkiApplicationUserMemberRequest struct {
	ApplicationId string
	UserId        string
}

type RemovePkiApplicationUserMemberResponse struct {
	MembershipId  string `json:"membershipId"`
	ApplicationId string `json:"applicationId"`
}

type ListPkiApplicationGroupMembersRequest struct {
	ApplicationId string
}

type ListPkiApplicationGroupMembersResponse struct {
	Memberships []PkiApplicationMember `json:"memberships"`
}

type AddPkiApplicationGroupMemberRequest struct {
	ApplicationId string `json:"-"`
	GroupId       string `json:"-"`
	Role          string `json:"role"`
}

type AddPkiApplicationGroupMemberResponse struct {
	Membership PkiApplicationMember `json:"membership"`
}

type UpdatePkiApplicationGroupMemberRoleRequest struct {
	ApplicationId string `json:"-"`
	GroupId       string `json:"-"`
	Role          string `json:"role"`
}

type UpdatePkiApplicationGroupMemberRoleResponse struct {
	Membership PkiApplicationMember `json:"membership"`
}

type RemovePkiApplicationGroupMemberRequest struct {
	ApplicationId string
	GroupId       string
}

type RemovePkiApplicationGroupMemberResponse struct {
	MembershipId  string `json:"membershipId"`
	ApplicationId string `json:"applicationId"`
}

type ListPkiApplicationIdentityMembersRequest struct {
	ApplicationId string
}

type ListPkiApplicationIdentityMembersResponse struct {
	Memberships []PkiApplicationMember `json:"memberships"`
}

type AddPkiApplicationIdentityMemberRequest struct {
	ApplicationId string `json:"-"`
	IdentityId    string `json:"-"`
	Role          string `json:"role"`
}

type AddPkiApplicationIdentityMemberResponse struct {
	Membership PkiApplicationMember `json:"membership"`
}

type UpdatePkiApplicationIdentityMemberRoleRequest struct {
	ApplicationId string `json:"-"`
	IdentityId    string `json:"-"`
	Role          string `json:"role"`
}

type UpdatePkiApplicationIdentityMemberRoleResponse struct {
	Membership PkiApplicationMember `json:"membership"`
}

type RemovePkiApplicationIdentityMemberRequest struct {
	ApplicationId string
	IdentityId    string
}

type RemovePkiApplicationIdentityMemberResponse struct {
	MembershipId  string `json:"membershipId"`
	ApplicationId string `json:"applicationId"`
}

type PkiApplicationApiEnrollment struct {
	Id              string `json:"id"`
	AutoRenew       bool   `json:"autoRenew"`
	RenewBeforeDays *int   `json:"renewBeforeDays,omitempty"`
}

type PkiApplicationEstEnrollmentState struct {
	Id                           string `json:"id"`
	DisableBootstrapCaValidation bool   `json:"disableBootstrapCaValidation"`
	EstEndpointUrl               string `json:"estEndpointUrl"`
}

type PkiApplicationAcmeEnrollmentState struct {
	Id                           string `json:"id"`
	SkipDnsOwnershipVerification bool   `json:"skipDnsOwnershipVerification"`
	SkipEabBinding               bool   `json:"skipEabBinding"`
	DirectoryUrl                 string `json:"directoryUrl"`
}

type PkiApplicationScepEnrollmentState struct {
	Id                            string    `json:"id"`
	ChallengeType                 string    `json:"challengeType"`
	IncludeCaCertInResponse       bool      `json:"includeCaCertInResponse"`
	AllowCertBasedRenewal         bool      `json:"allowCertBasedRenewal"`
	SignRaWithCa                  bool      `json:"signRaWithCa"`
	DynamicChallengeExpiryMinutes *int      `json:"dynamicChallengeExpiryMinutes,omitempty"`
	DynamicChallengeMaxPending    *int      `json:"dynamicChallengeMaxPending,omitempty"`
	ScepEndpointUrl               string    `json:"scepEndpointUrl"`
	ChallengeEndpointUrl          *string   `json:"challengeEndpointUrl,omitempty"`
	RaCertificatePem              string    `json:"raCertificatePem"`
	RaCertExpiresAt               time.Time `json:"raCertExpiresAt"`
}

type GetPkiApplicationEnrollmentRequest struct {
	ApplicationId string
	ProfileId     string
}

type GetPkiApplicationEnrollmentResponse struct {
	ApplicationId  string                             `json:"applicationId"`
	ProfileId      string                             `json:"profileId"`
	Api            *PkiApplicationApiEnrollment       `json:"api,omitempty"`
	Est            *PkiApplicationEstEnrollmentState  `json:"est,omitempty"`
	Acme           *PkiApplicationAcmeEnrollmentState `json:"acme,omitempty"`
	Scep           *PkiApplicationScepEnrollmentState `json:"scep,omitempty"`
	EstConfigured  bool                               `json:"estConfigured"`
	AcmeConfigured bool                               `json:"acmeConfigured"`
	ScepConfigured bool                               `json:"scepConfigured"`
}

type SetPkiApplicationApiEnrollmentRequest struct {
	ApplicationId   string `json:"-"`
	ProfileId       string `json:"-"`
	AutoRenew       bool   `json:"autoRenew"`
	RenewBeforeDays *int   `json:"renewBeforeDays,omitempty"`
}

type SetPkiApplicationApiEnrollmentResponse struct {
	ApplicationId string                      `json:"applicationId"`
	ProfileId     string                      `json:"profileId"`
	Api           PkiApplicationApiEnrollment `json:"api"`
}

type ClearPkiApplicationApiEnrollmentRequest struct {
	ApplicationId string
	ProfileId     string
}

type ClearPkiApplicationApiEnrollmentResponse struct {
	ApplicationId string `json:"applicationId"`
	ProfileId     string `json:"profileId"`
}

type SetPkiApplicationEstEnrollmentRequest struct {
	ApplicationId                string  `json:"-"`
	ProfileId                    string  `json:"-"`
	Passphrase                   string  `json:"passphrase"`
	DisableBootstrapCaValidation *bool   `json:"disableBootstrapCaValidation,omitempty"`
	CaChain                      *string `json:"caChain,omitempty"`
}

type PkiApplicationEstEnrollment struct {
	Id                           string `json:"id"`
	DisableBootstrapCaValidation bool   `json:"disableBootstrapCaValidation"`
}

type SetPkiApplicationEstEnrollmentResponse struct {
	ApplicationId string                      `json:"applicationId"`
	ProfileId     string                      `json:"profileId"`
	Est           PkiApplicationEstEnrollment `json:"est"`
}

type ClearPkiApplicationEstEnrollmentRequest struct {
	ApplicationId string
	ProfileId     string
}

type ClearPkiApplicationEstEnrollmentResponse struct {
	ApplicationId string `json:"applicationId"`
	ProfileId     string `json:"profileId"`
}

type SetPkiApplicationAcmeEnrollmentRequest struct {
	ApplicationId                string `json:"-"`
	ProfileId                    string `json:"-"`
	SkipDnsOwnershipVerification *bool  `json:"skipDnsOwnershipVerification,omitempty"`
	SkipEabBinding               *bool  `json:"skipEabBinding,omitempty"`
}

type PkiApplicationAcmeEnrollment struct {
	Id                           string `json:"id"`
	SkipDnsOwnershipVerification bool   `json:"skipDnsOwnershipVerification"`
	SkipEabBinding               bool   `json:"skipEabBinding"`
}

type SetPkiApplicationAcmeEnrollmentResponse struct {
	ApplicationId string                       `json:"applicationId"`
	ProfileId     string                       `json:"profileId"`
	Acme          PkiApplicationAcmeEnrollment `json:"acme"`
}

type ClearPkiApplicationAcmeEnrollmentRequest struct {
	ApplicationId string
	ProfileId     string
}

type ClearPkiApplicationAcmeEnrollmentResponse struct {
	ApplicationId string `json:"applicationId"`
	ProfileId     string `json:"profileId"`
}

type RevealPkiApplicationAcmeEabSecretRequest struct {
	ApplicationId string
	ProfileId     string
}

type RevealPkiApplicationAcmeEabSecretResponse struct {
	ApplicationId string `json:"applicationId"`
	ProfileId     string `json:"profileId"`
	EabKid        string `json:"eabKid"`
	EabSecret     string `json:"eabSecret"`
}

type SetPkiApplicationScepEnrollmentRequest struct {
	ApplicationId                 string `json:"-"`
	ProfileId                     string `json:"-"`
	ChallengeType                 string `json:"challengeType,omitempty"`
	ChallengePassword             string `json:"challengePassword,omitempty"`
	IncludeCaCertInResponse       *bool  `json:"includeCaCertInResponse,omitempty"`
	AllowCertBasedRenewal         *bool  `json:"allowCertBasedRenewal,omitempty"`
	SignRaWithCa                  *bool  `json:"signRaWithCa,omitempty"`
	DynamicChallengeExpiryMinutes *int   `json:"dynamicChallengeExpiryMinutes,omitempty"`
	DynamicChallengeMaxPending    *int   `json:"dynamicChallengeMaxPending,omitempty"`
}

type PkiApplicationScepEnrollment struct {
	Id            string `json:"id"`
	ChallengeType string `json:"challengeType"`
}

type SetPkiApplicationScepEnrollmentResponse struct {
	ApplicationId string                       `json:"applicationId"`
	ProfileId     string                       `json:"profileId"`
	Scep          PkiApplicationScepEnrollment `json:"scep"`
}

type ClearPkiApplicationScepEnrollmentRequest struct {
	ApplicationId string
	ProfileId     string
}

type ClearPkiApplicationScepEnrollmentResponse struct {
	ApplicationId string `json:"applicationId"`
	ProfileId     string `json:"profileId"`
}

type CertManagerMembershipRole struct {
	Id                       string     `json:"id"`
	Role                     string     `json:"role"`
	CustomRoleId             *string    `json:"customRoleId,omitempty"`
	CustomRoleName           *string    `json:"customRoleName,omitempty"`
	CustomRoleSlug           *string    `json:"customRoleSlug,omitempty"`
	IsTemporary              bool       `json:"isTemporary"`
	TemporaryMode            *string    `json:"temporaryMode,omitempty"`
	TemporaryRange           *string    `json:"temporaryRange,omitempty"`
	TemporaryAccessStartTime *time.Time `json:"temporaryAccessStartTime,omitempty"`
	TemporaryAccessEndTime   *time.Time `json:"temporaryAccessEndTime,omitempty"`
}

type CertManagerMembershipRoleUpdate struct {
	Role                     string    `json:"role"`
	IsTemporary              bool      `json:"isTemporary"`
	TemporaryMode            string    `json:"temporaryMode,omitempty"`
	TemporaryRange           string    `json:"temporaryRange,omitempty"`
	TemporaryAccessStartTime time.Time `json:"temporaryAccessStartTime,omitempty"`
}

type CertManagerUserMembership struct {
	ID     string                      `json:"id"`
	UserID string                      `json:"userId"`
	Roles  []CertManagerMembershipRole `json:"roles"`
	User   struct {
		ID        string `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Username  string `json:"username"`
	} `json:"user"`
	CreatedAt time.Time `json:"createdAt"`
}

type ListCertManagerUsersResponse struct {
	Memberships []CertManagerUserMembership `json:"memberships"`
}

type GetCertManagerUserRequest struct {
	UserId string
}

type GetCertManagerUserResponse struct {
	Membership CertManagerUserMembership `json:"membership"`
}

type InviteCertManagerUsersRequest struct {
	Emails    []string `json:"emails,omitempty"`
	Usernames []string `json:"usernames,omitempty"`
	RoleSlugs []string `json:"roleSlugs,omitempty"`
}

type CertManagerUserMembershipBasic struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
}

type InviteCertManagerUsersResponse struct {
	Memberships []CertManagerUserMembershipBasic `json:"memberships"`
}

type UpdateCertManagerUserRequest struct {
	UserId string                            `json:"-"`
	Roles  []CertManagerMembershipRoleUpdate `json:"roles"`
}

type UpdateCertManagerUserResponse struct {
	Roles []CertManagerMembershipRole `json:"roles"`
}

type RemoveCertManagerUserRequest struct {
	UserId string
}

type RemoveCertManagerUserResponse struct {
	Membership CertManagerUserMembershipBasic `json:"membership"`
}

type CertManagerGroupSummary struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Slug  string  `json:"slug"`
	OrgID *string `json:"orgId,omitempty"`
}

type CertManagerGroupMembership struct {
	ID        string                      `json:"id"`
	GroupId   string                      `json:"groupId"`
	Group     CertManagerGroupSummary     `json:"group"`
	Roles     []CertManagerMembershipRole `json:"roles"`
	CreatedAt time.Time                   `json:"createdAt"`
	UpdatedAt time.Time                   `json:"updatedAt"`
}

type GetCertManagerGroupRequest struct {
	GroupId string
}

type GetCertManagerGroupResponse struct {
	GroupMembership CertManagerGroupMembership `json:"groupMembership"`
}

type AddCertManagerGroupRequest struct {
	GroupId string                            `json:"-"`
	Roles   []CertManagerMembershipRoleUpdate `json:"roles,omitempty"`
}

type AddCertManagerGroupResponse struct {
	GroupMembership CertManagerGroupMembership `json:"groupMembership"`
}

type UpdateCertManagerGroupRequest struct {
	GroupId string                            `json:"-"`
	Roles   []CertManagerMembershipRoleUpdate `json:"roles"`
}

type UpdateCertManagerGroupResponse struct {
	Roles []CertManagerMembershipRole `json:"roles"`
}

type RemoveCertManagerGroupRequest struct {
	GroupId string
}

type RemoveCertManagerGroupResponseMembership struct {
	ID        string    `json:"id"`
	GroupId   string    `json:"groupId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type RemoveCertManagerGroupResponse struct {
	GroupMembership RemoveCertManagerGroupResponseMembership `json:"groupMembership"`
}

type CertManagerIdentitySummary struct {
	Name      string  `json:"name"`
	ID        string  `json:"id"`
	OrgID     *string `json:"orgId,omitempty"`
	ProjectID *string `json:"projectId,omitempty"`
}

type CertManagerIdentityMembership struct {
	ID         string                      `json:"id"`
	IdentityId string                      `json:"identityId"`
	Identity   CertManagerIdentitySummary  `json:"identity"`
	Roles      []CertManagerMembershipRole `json:"roles"`
	CreatedAt  time.Time                   `json:"createdAt"`
	UpdatedAt  time.Time                   `json:"updatedAt"`
}

type GetCertManagerIdentityRequest struct {
	IdentityId string
}

type GetCertManagerIdentityResponse struct {
	IdentityMembership CertManagerIdentityMembership `json:"identityMembership"`
}

type AddCertManagerIdentityRequest struct {
	IdentityId string                            `json:"-"`
	Roles      []CertManagerMembershipRoleUpdate `json:"roles,omitempty"`
}

type CertManagerIdentityMembershipBasic struct {
	ID         string `json:"id"`
	IdentityId string `json:"identityId"`
}

type AddCertManagerIdentityResponse struct {
	IdentityMembership CertManagerIdentityMembershipBasic `json:"identityMembership"`
}

type UpdateCertManagerIdentityRequest struct {
	IdentityId string                            `json:"-"`
	Roles      []CertManagerMembershipRoleUpdate `json:"roles"`
}

type UpdateCertManagerIdentityResponse struct {
	IdentityMembership CertManagerIdentityMembershipBasic `json:"identityMembership"`
}

type RemoveCertManagerIdentityRequest struct {
	IdentityId string
}

type RemoveCertManagerIdentityResponse struct {
	IdentityMembership CertManagerIdentityMembershipBasic `json:"identityMembership"`
}

// Gateway

// Gateway holds the gateway fields the provider resolves by name. The list endpoint returns more
// per gateway; only these two are read.
type Gateway struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

const (
	GatewayAuthMethodAws        = "aws"
	GatewayAuthMethodGcp        = "gcp"
	GatewayAuthMethodKubernetes = "kubernetes"
	GatewayAuthMethodToken      = "token"
	GatewayAuthMethodIdentity   = "identity"
)

const (
	GatewayGcpAuthTypeGce = "gce"
	GatewayGcpAuthTypeIam = "iam"
)

const (
	GatewayKubernetesTokenReviewModeApi     = "api"
	GatewayKubernetesTokenReviewModeGateway = "gateway"
)

// Flattened union: Method says which fields carry a value.
type GatewayAuthMethodConfig struct {
	ID string `json:"id"`

	StsEndpoint          string `json:"stsEndpoint"`
	AllowedPrincipalArns string `json:"allowedPrincipalArns"`
	AllowedAccountIds    string `json:"allowedAccountIds"`

	Type                   string `json:"type"`
	AllowedServiceAccounts string `json:"allowedServiceAccounts"`
	AllowedProjects        string `json:"allowedProjects"`
	AllowedZones           string `json:"allowedZones"`

	KubernetesHost       string  `json:"kubernetesHost"`
	TokenReviewMode      string  `json:"tokenReviewMode"`
	GatewayID            *string `json:"gatewayId"`
	GatewayPoolID        *string `json:"gatewayPoolId"`
	AllowedNamespaces    string  `json:"allowedNamespaces"`
	AllowedNames         string  `json:"allowedNames"`
	AllowedAudience      string  `json:"allowedAudience"`
	VerifyTlsCertificate bool    `json:"verifyTlsCertificate"`
	CaCertificate        string  `json:"caCertificate"`
	HasTokenReviewerJwt  bool    `json:"hasTokenReviewerJwt"`

	IdentityID   string  `json:"identityId"`
	IdentityName *string `json:"identityName"`
}

type GatewayAuthMethod struct {
	Method string                  `json:"method"`
	Config GatewayAuthMethodConfig `json:"config"`
}

// Pointers so an explicitly empty allowlist is sent rather than defaulted server-side.
type GatewayAuthMethodInput struct {
	Method string `json:"method"`

	StsEndpoint          *string `json:"stsEndpoint,omitempty"`
	AllowedPrincipalArns *string `json:"allowedPrincipalArns,omitempty"`
	AllowedAccountIds    *string `json:"allowedAccountIds,omitempty"`

	Type                   *string `json:"type,omitempty"`
	AllowedServiceAccounts *string `json:"allowedServiceAccounts,omitempty"`
	AllowedProjects        *string `json:"allowedProjects,omitempty"`
	AllowedZones           *string `json:"allowedZones,omitempty"`

	KubernetesHost       *string `json:"kubernetesHost,omitempty"`
	CaCertificate        *string `json:"caCertificate,omitempty"`
	TokenReviewerJwt     *string `json:"tokenReviewerJwt,omitempty"`
	TokenReviewMode      *string `json:"tokenReviewMode,omitempty"`
	GatewayID            *string `json:"gatewayId,omitempty"`
	GatewayPoolID        *string `json:"gatewayPoolId,omitempty"`
	AllowedNamespaces    *string `json:"allowedNamespaces,omitempty"`
	AllowedNames         *string `json:"allowedNames,omitempty"`
	AllowedAudience      *string `json:"allowedAudience,omitempty"`
	VerifyTlsCertificate *bool   `json:"verifyTlsCertificate,omitempty"`
}

type GatewayDetails struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	AuthMethod GatewayAuthMethod `json:"authMethod"`
}

type CreateGatewayRequest struct {
	Name       string                 `json:"name"`
	AuthMethod GatewayAuthMethodInput `json:"authMethod"`
}

type UpdateGatewayRequest struct {
	ID         string                  `json:"-"`
	Name       *string                 `json:"name,omitempty"`
	AuthMethod *GatewayAuthMethodInput `json:"authMethod,omitempty"`
}

type MintGatewayEnrollmentTokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expiresAt"`
}

// Organization

// Organization holds the organization fields the provider can resolve for the
// identity's root organization and its sub-organizations.
type Organization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// Sub-organization

type SubOrganization struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	ParentOrgID string `json:"parentOrgId"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type CreateSubOrganizationRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug,omitempty"`
}

type CreateSubOrganizationResponse struct {
	Organization SubOrganization `json:"organization"`
}

type ListSubOrganizationsResponse struct {
	Organizations []SubOrganization `json:"organizations"`
	TotalCount    int               `json:"totalCount"`
}

type UpdateSubOrganizationRequest struct {
	SubOrgID string `json:"-"`
	Name     string `json:"name,omitempty"`
	Slug     string `json:"slug,omitempty"`
}

type UpdateSubOrganizationResponse struct {
	Organization SubOrganization `json:"organization"`
}

type DeleteSubOrganizationRequest struct {
	SubOrgID string
}

type DeleteSubOrganizationResponse struct {
	Organization SubOrganization `json:"organization"`
}

// Sub-org group links

type AvailableGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type ListAvailableGroupsResponse struct {
	Groups []AvailableGroup `json:"groups"`
}

type OrgGroupMembershipGroup struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	OrgID string `json:"orgId"`
}

// Shared by the group and identity links, the API uses one role shape for both.
type OrgMembershipRole struct {
	ID                       string     `json:"id"`
	Role                     string     `json:"role"`
	CustomRoleID             *string    `json:"customRoleId"`
	CustomRoleSlug           *string    `json:"customRoleSlug"`
	IsTemporary              bool       `json:"isTemporary"`
	TemporaryMode            *string    `json:"temporaryMode"`
	TemporaryRange           *string    `json:"temporaryRange"`
	TemporaryAccessStartTime *time.Time `json:"temporaryAccessStartTime"`
	TemporaryAccessEndTime   *time.Time `json:"temporaryAccessEndTime"`
}

type OrgGroupMembership struct {
	ID      string                  `json:"id"`
	GroupID string                  `json:"groupId"`
	Group   OrgGroupMembershipGroup `json:"group"`
	Roles   []OrgMembershipRole     `json:"roles"`
}

// The API rejects temporary fields on a permanent role, even empty ones, so they're omitted.
type OrgMembershipRoleRequest struct {
	Role                     string     `json:"role"`
	IsTemporary              bool       `json:"isTemporary"`
	TemporaryMode            string     `json:"temporaryMode,omitempty"`
	TemporaryRange           string     `json:"temporaryRange,omitempty"`
	TemporaryAccessStartTime *time.Time `json:"temporaryAccessStartTime,omitempty"`
}

type CreateOrgGroupMembershipRequest struct {
	GroupID string                     `json:"-"`
	Roles   []OrgMembershipRoleRequest `json:"roles"`
}

type UpdateOrgGroupMembershipRequest struct {
	GroupID string                     `json:"-"`
	Roles   []OrgMembershipRoleRequest `json:"roles"`
}

type OrgGroupMembershipResponse struct {
	GroupMembership OrgGroupMembership `json:"groupMembership"`
}

type ListOrgGroupMembershipsResponse struct {
	GroupMemberships []OrgGroupMembership `json:"groupMemberships"`
	TotalCount       int                  `json:"totalCount"`
}

// Sub-org identity links

type OrgIdentityMembershipIdentity struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	OrgID string `json:"orgId"`
}

type OrgIdentityMembership struct {
	ID       string                        `json:"id"`
	Identity OrgIdentityMembershipIdentity `json:"identity"`
	Roles    []OrgMembershipRole           `json:"roles"`
}

type CreateOrgIdentityMembershipRequest struct {
	IdentityID string                     `json:"-"`
	Roles      []OrgMembershipRoleRequest `json:"roles"`
}

type UpdateOrgIdentityMembershipRequest struct {
	IdentityID string                     `json:"-"`
	Roles      []OrgMembershipRoleRequest `json:"roles"`
}

type OrgIdentityMembershipResponse struct {
	IdentityMembership OrgIdentityMembership `json:"identityMembership"`
}

type IdentityTlsCertAuth struct {
	ID                           string                  `json:"id"`
	AccessTokenTTL               int64                   `json:"accessTokenTTL"`
	AccessTokenMaxTTL            int64                   `json:"accessTokenMaxTTL"`
	AccessTokenNumUsesLimit      int64                   `json:"accessTokenNumUsesLimit"`
	AccessTokenTrustedIPS        []IdentityAuthTrustedIp `json:"accessTokenTrustedIps"`
	CreatedAt                    string                  `json:"createdAt"`
	UpdatedAt                    string                  `json:"updatedAt"`
	IdentityID                   string                  `json:"identityId"`
	AllowedCommonNames           *string                 `json:"allowedCommonNames"`
	AllowedSubjectAltNames       []string                `json:"allowedSubjectAltNames"`
	VerifyClientCertificateChain bool                    `json:"verifyClientCertificateChain"`
	CaCertificate                string                  `json:"caCertificate"`
}

type CreateIdentityTlsCertAuthRequest struct {
	IdentityID                   string                         `json:"-"`
	CaCertificate                string                         `json:"caCertificate"`
	AllowedCommonNames           *string                        `json:"allowedCommonNames"`
	AllowedSubjectAltNames       []string                       `json:"allowedSubjectAltNames"`
	VerifyClientCertificateChain *bool                          `json:"verifyClientCertificateChain,omitempty"`
	AccessTokenTrustedIPS        []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL               *int64                         `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL            *int64                         `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit      *int64                         `json:"accessTokenNumUsesLimit,omitempty"`
}

type CreateIdentityTlsCertAuthResponse struct {
	IdentityTlsCertAuth IdentityTlsCertAuth `json:"identityTlsCertAuth"`
}

type UpdateIdentityTlsCertAuthRequest struct {
	IdentityID                   string                         `json:"-"`
	CaCertificate                string                         `json:"caCertificate,omitempty"`
	AllowedCommonNames           *string                        `json:"allowedCommonNames"`
	AllowedSubjectAltNames       []string                       `json:"allowedSubjectAltNames"`
	VerifyClientCertificateChain *bool                          `json:"verifyClientCertificateChain,omitempty"`
	AccessTokenTrustedIPS        []IdentityAuthTrustedIpRequest `json:"accessTokenTrustedIps,omitempty"`
	AccessTokenTTL               *int64                         `json:"accessTokenTTL,omitempty"`
	AccessTokenMaxTTL            *int64                         `json:"accessTokenMaxTTL,omitempty"`
	AccessTokenNumUsesLimit      *int64                         `json:"accessTokenNumUsesLimit,omitempty"`
}

type UpdateIdentityTlsCertAuthResponse struct {
	IdentityTlsCertAuth IdentityTlsCertAuth `json:"identityTlsCertAuth"`
}

type GetIdentityTlsCertAuthRequest struct {
	IdentityID string `json:"-"`
}

type GetIdentityTlsCertAuthResponse struct {
	IdentityTlsCertAuth IdentityTlsCertAuth `json:"identityTlsCertAuth"`
}

type RevokeIdentityTlsCertAuthRequest struct {
	IdentityID string `json:"-"`
}

type RevokeIdentityTlsCertAuthResponse struct {
	IdentityTlsCertAuth IdentityTlsCertAuth `json:"identityTlsCertAuth"`
}

// Secret approval request types - used when a change policy is in place.
type SecretApprovalResponse struct {
	ID string `json:"id"`
}

type GetSecretApprovalRequestByIDRequest struct {
	ID string
}

type SecretApprovalCommitSecret struct {
	ID string `json:"id"`
}

type SecretApprovalCommit struct {
	Op        string                      `json:"op"`
	SecretKey string                      `json:"secretKey"`
	Secret    *SecretApprovalCommitSecret `json:"secret"`
}

type SecretApprovalRequestDetails struct {
	HasMerged bool                   `json:"hasMerged"`
	Status    string                 `json:"status"`
	Commits   []SecretApprovalCommit `json:"commits"`
}

type GetSecretApprovalRequestByIDResponse struct {
	Approval SecretApprovalRequestDetails `json:"approval"`
}

type AlertChannelRecipient struct {
	PrincipalType string `json:"principalType"`
	PrincipalID   string `json:"principalId"`
}

type AlertChannel struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	ChannelType string                  `json:"channelType"`
	Enabled     bool                    `json:"enabled"`
	Config      map[string]any          `json:"config"`
	Recipients  []AlertChannelRecipient `json:"recipients"`
}

type Alert struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Description  *string         `json:"description"`
	ResourceType string          `json:"resourceType"`
	ResourceID   *string         `json:"resourceId"`
	EventType    string          `json:"eventType"`
	Condition    json.RawMessage `json:"condition"`
	Enabled      bool            `json:"enabled"`
	OrgID        string          `json:"orgId"`
	ProjectID    *string         `json:"projectId"`
	Channels     []AlertChannel  `json:"channels"`
}

type AlertChannelInput struct {
	ID          *string                 `json:"id,omitempty"`
	Name        string                  `json:"name"`
	ChannelType string                  `json:"channelType"`
	Enabled     bool                    `json:"enabled"`
	Config      map[string]any          `json:"config"`
	Recipients  []AlertChannelRecipient `json:"recipients"`
}

type CreateAlertRequest struct {
	Name         string              `json:"name"`
	Description  *string             `json:"description,omitempty"`
	ResourceType string              `json:"resourceType"`
	ResourceID   *string             `json:"resourceId,omitempty"`
	EventType    string              `json:"eventType"`
	Condition    any                 `json:"condition"`
	Enabled      bool                `json:"enabled"`
	ProjectID    *string             `json:"projectId,omitempty"`
	Channels     []AlertChannelInput `json:"channels"`
}

type CreateAlertResponse struct {
	Alert Alert `json:"alert"`
}

type ListAlertsRequest struct {
	ResourceType string
	ResourceID   string
	ProjectID    *string
}

type ListAlertsResponse struct {
	Alerts []Alert `json:"alerts"`
}

type GetAlertByIDRequest struct {
	ID string
}

type GetAlertByIDResponse struct {
	Alert Alert `json:"alert"`
}

type UpdateAlertRequest struct {
	ID          string              `json:"-"`
	Name        string              `json:"name"`
	Description *string             `json:"description"`
	Condition   any                 `json:"condition"`
	Enabled     bool                `json:"enabled"`
	Channels    []AlertChannelInput `json:"channels"`
}

type UpdateAlertResponse struct {
	Alert Alert `json:"alert"`
}

type DeleteAlertRequest struct {
	ID string
}

type DeleteAlertResponse struct {
	Alert struct {
		ID string `json:"id"`
	} `json:"alert"`
}

type SecretValidationRuleEnvironment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type SecretValidationRuleStringConstraints struct {
	MinLength      *int64  `json:"minLength,omitempty"`
	MaxLength      *int64  `json:"maxLength,omitempty"`
	RegexPattern   *string `json:"regexPattern,omitempty"`
	RequiredPrefix *string `json:"requiredPrefix,omitempty"`
	RequiredSuffix *string `json:"requiredSuffix,omitempty"`
}

type SecretValidationRuleValueConstraints struct {
	SecretValidationRuleStringConstraints
	UniqueAcrossLastVersions *int64 `json:"uniqueAcrossLastVersions,omitempty"`
	UniqueWithinScope        *bool  `json:"uniqueWithinScope,omitempty"`
}

type SecretValidationRule struct {
	ID          string                           `json:"id"`
	Name        string                           `json:"name"`
	Description *string                          `json:"description"`
	ProjectID   string                           `json:"projectId"`
	SecretPath  string                           `json:"secretPath"`
	IsActive    *bool                            `json:"isActive"`
	CreatedAt   string                           `json:"createdAt"`
	UpdatedAt   string                           `json:"updatedAt"`
	Environment *SecretValidationRuleEnvironment `json:"environment"`
	Type        SecretValidationRuleType         `json:"type"`

	KeyConstraints      *SecretValidationRuleStringConstraints `json:"keyConstraints,omitempty"`
	ValueConstraints    *SecretValidationRuleValueConstraints  `json:"valueConstraints,omitempty"`
	Providers           []string                               `json:"providers,omitempty"`
	PasswordConstraints *SecretValidationRuleStringConstraints `json:"passwordConstraints,omitempty"`
}

type CreateSecretValidationRuleRequest struct {
	Type SecretValidationRuleType `json:"-"`

	Name        string
	ProjectID   string
	SecretPath  string
	Description *string
	Environment *string
	IsActive    bool

	Constraints map[string]any
}

type CreateSecretValidationRuleResponse struct {
	SecretValidationRule SecretValidationRule `json:"secretValidationRule"`
}

type GetSecretValidationRuleByIdRequest struct {
	Type SecretValidationRuleType
	ID   string
}

type GetSecretValidationRuleByIdResponse struct {
	SecretValidationRule SecretValidationRule `json:"secretValidationRule"`
}

type UpdateSecretValidationRuleRequest struct {
	Type SecretValidationRuleType
	ID   string

	Name        string
	Description *string
	Environment *string
	SecretPath  string
	IsActive    bool

	Constraints map[string]any
}

type UpdateSecretValidationRuleResponse struct {
	SecretValidationRule SecretValidationRule `json:"secretValidationRule"`
}

type DeleteSecretValidationRuleRequest struct {
	Type SecretValidationRuleType
	ID   string
}

type DeleteSecretValidationRuleResponse struct {
	SecretValidationRule SecretValidationRule `json:"secretValidationRule"`
}

type ListSecretValidationRulesRequest struct {
	Type      SecretValidationRuleType
	ProjectID string
}

type ListAllSecretValidationRulesRequest struct {
	ProjectID string
}

type ListSecretValidationRulesResponse struct {
	SecretValidationRules []SecretValidationRule `json:"secretValidationRules"`
}

type ApprovalPolicyApprover struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type ApprovalPolicyStep struct {
	Name              *string                  `json:"name,omitempty"`
	RequiredApprovals int64                    `json:"requiredApprovals"`
	NotifyApprovers   *bool                    `json:"notifyApprovers,omitempty"`
	Approvers         []ApprovalPolicyApprover `json:"approvers"`
}

type CertRequestApprovalPolicyCondition struct {
	ProfileNames []string `json:"profileNames"`
}

type CertRequestApprovalPolicy struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Conditions struct {
		Conditions []CertRequestApprovalPolicyCondition `json:"conditions"`
	} `json:"conditions"`
	BypassForMachineIdentities *bool                `json:"bypassForMachineIdentities"`
	MaxRequestTTL              *string              `json:"maxRequestTtl"`
	ScopeType                  *string              `json:"scopeType"`
	ScopeID                    *string              `json:"scopeId"`
	Steps                      []ApprovalPolicyStep `json:"steps"`
}

type CreateCertRequestApprovalPolicyRequest struct {
	Scope                      string                               `json:"scope"`
	ScopeID                    string                               `json:"scopeId"`
	Name                       string                               `json:"name"`
	Conditions                 []CertRequestApprovalPolicyCondition `json:"conditions"`
	Steps                      []ApprovalPolicyStep                 `json:"steps"`
	BypassForMachineIdentities bool                                 `json:"bypassForMachineIdentities"`
	MaxRequestTTL              *string                              `json:"maxRequestTtl,omitempty"`
}

type GetCertRequestApprovalPolicyRequest struct {
	ID string
}

type UpdateCertRequestApprovalPolicyRequest struct {
	ID                         string                               `json:"-"`
	Name                       string                               `json:"name"`
	Conditions                 []CertRequestApprovalPolicyCondition `json:"conditions"`
	Steps                      []ApprovalPolicyStep                 `json:"steps"`
	BypassForMachineIdentities bool                                 `json:"bypassForMachineIdentities"`
	// Sent as null to clear a stored TTL.
	MaxRequestTTL *string `json:"maxRequestTtl"`
}

type DeleteCertRequestApprovalPolicyRequest struct {
	ID string
}

type CertRequestApprovalPolicyResponse struct {
	Policy CertRequestApprovalPolicy `json:"policy"`
}

type PamFolder struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type CreatePamFolderRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type GetPamFolderRequest struct {
	ID string
}

type UpdatePamFolderRequest struct {
	ID   string `json:"-"`
	Name string `json:"name"`
	// Sent as null to clear a stored description.
	Description *string `json:"description"`
}

type DeletePamFolderRequest struct {
	ID string
}

type PamFolderResponse struct {
	Folder PamFolder `json:"folder"`
}

type PamAccountTemplate struct {
	ID                    string         `json:"id"`
	Name                  string         `json:"name"`
	Description           *string        `json:"description"`
	Type                  string         `json:"type"`
	Policies              map[string]any `json:"policies"`
	Settings              map[string]any `json:"settings"`
	GatewayID             *string        `json:"gatewayId"`
	GatewayPoolID         *string        `json:"gatewayPoolId"`
	RecordingConnectionID *string        `json:"recordingConnectionId"`
}

type CreatePamAccountTemplateRequest struct {
	Name                  string         `json:"name"`
	Description           *string        `json:"description,omitempty"`
	Type                  string         `json:"type"`
	Policies              map[string]any `json:"policies"`
	Settings              map[string]any `json:"settings"`
	GatewayID             *string        `json:"gatewayId,omitempty"`
	GatewayPoolID         *string        `json:"gatewayPoolId,omitempty"`
	RecordingConnectionID *string        `json:"recordingConnectionId,omitempty"`
}

type GetPamAccountTemplateRequest struct {
	ID string
}

type UpdatePamAccountTemplateRequest struct {
	ID       string         `json:"-"`
	Name     string         `json:"name"`
	Policies map[string]any `json:"policies"`
	Settings map[string]any `json:"settings"`
	// Sent as null to clear a stored value.
	Description           *string `json:"description"`
	GatewayID             *string `json:"gatewayId"`
	GatewayPoolID         *string `json:"gatewayPoolId"`
	RecordingConnectionID *string `json:"recordingConnectionId"`
}

type DeletePamAccountTemplateRequest struct {
	ID string
}

type PamAccountTemplateResponse struct {
	Template PamAccountTemplate `json:"template"`
}

type PamAccount struct {
	ID                string         `json:"id"`
	Name              string         `json:"name"`
	Description       *string        `json:"description"`
	FolderID          *string        `json:"folderId"`
	TemplateID        string         `json:"templateId"`
	GatewayID         *string        `json:"gatewayId"`
	GatewayPoolID     *string        `json:"gatewayPoolId"`
	AccountType       string         `json:"accountType"`
	ConnectionDetails map[string]any `json:"connectionDetails"`
	// Secrets are never returned.
	Credentials map[string]any `json:"credentials"`
}

type CreatePamAccountRequest struct {
	AccountType       string         `json:"-"`
	Name              string         `json:"name"`
	Description       *string        `json:"description,omitempty"`
	FolderID          string         `json:"folderId"`
	TemplateID        string         `json:"templateId"`
	ConnectionDetails map[string]any `json:"connectionDetails"`
	Credentials       map[string]any `json:"credentials"`
	GatewayID         *string        `json:"gatewayId,omitempty"`
	GatewayPoolID     *string        `json:"gatewayPoolId,omitempty"`
}

type GetPamAccountRequest struct {
	ID string
}

type UpdatePamAccountRequest struct {
	AccountType string
	ID          string
	// Changed fields only. A nil value clears the field.
	Body map[string]any
}

type DeletePamAccountRequest struct {
	AccountType string
	ID          string
}

type PamAccountResponse struct {
	Account PamAccount `json:"account"`
}

type PamAccountRotation struct {
	RotationAccountID *string `json:"rotationAccountId"`
}

type GetPamAccountRotationRequest struct {
	AccountID string
}

type GetPamAccountRotationResponse struct {
	Rotation PamAccountRotation `json:"rotation"`
}

type SetPamAccountRotationAccountRequest struct {
	AccountID string `json:"-"`
	// Sent as null to clear the rotation account.
	RotationAccountID *string `json:"rotationAccountId"`
}

type PamMemberKind string

const (
	PamMemberKindUser     PamMemberKind = "users"
	PamMemberKindGroup    PamMemberKind = "groups"
	PamMemberKindIdentity PamMemberKind = "identities"
)

// An empty Resource means the PAM product itself.
type PamMembershipScope struct {
	Resource   string
	ResourceID string
}

const (
	PamMembershipResourceFolder  = "folders"
	PamMembershipResourceAccount = "accounts"
)

type PamMember struct {
	MembershipID string     `json:"membershipId"`
	UserID       *string    `json:"userId"`
	GroupID      *string    `json:"groupId"`
	IdentityID   *string    `json:"identityId"`
	Role         string     `json:"role"`
	ExpiresAt    *time.Time `json:"expiresAt"`
	Email        *string    `json:"email"`
	Username     *string    `json:"username"`
}

type ListPamMembersRequest struct {
	Scope PamMembershipScope
	Kind  PamMemberKind
}

type ListPamMembersResponse struct {
	Members []PamMember `json:"members"`
}

type AddPamMemberRequest struct {
	Scope    PamMembershipScope `json:"-"`
	Kind     PamMemberKind      `json:"-"`
	MemberID string             `json:"-"`
	Role     string             `json:"role"`
}

type AddPamProductUsersRequest struct {
	Emails []string `json:"emails"`
	Role   string   `json:"role"`
}

type AddPamProductUsersResponse struct {
	Memberships []PamMember `json:"memberships"`
	// Users that were already members of the product.
	Skipped []string `json:"skipped"`
}

type UpdatePamMemberRoleRequest struct {
	Scope    PamMembershipScope `json:"-"`
	Kind     PamMemberKind      `json:"-"`
	MemberID string             `json:"-"`
	Role     string             `json:"role"`
}

type RemovePamMemberRequest struct {
	Scope    PamMembershipScope
	Kind     PamMemberKind
	MemberID string
}

type PamAccessApprovalPolicyAccessDuration struct {
	Min string `json:"min"`
	Max string `json:"max"`
}

type PamAccessApprovalPolicyConstraints struct {
	AccessDuration PamAccessApprovalPolicyAccessDuration `json:"accessDuration"`
}

type PamAccessApprovalPolicy struct {
	ID          string                   `json:"id"`
	Name        string                   `json:"name"`
	ScopeID     *string                  `json:"scopeId"`
	Steps       []ApprovalPolicyStep     `json:"steps"`
	Bypassers   []ApprovalPolicyApprover `json:"bypassers"`
	Constraints struct {
		Constraints PamAccessApprovalPolicyConstraints `json:"constraints"`
	} `json:"constraints"`
}

type CreatePamAccessApprovalPolicyRequest struct {
	Scope       string                             `json:"scope"`
	ScopeID     string                             `json:"scopeId"`
	Name        string                             `json:"name"`
	Constraints PamAccessApprovalPolicyConstraints `json:"constraints"`
	Steps       []ApprovalPolicyStep               `json:"steps"`
	Bypassers   []ApprovalPolicyApprover           `json:"bypassers"`
}

type ListPamAccessApprovalPoliciesRequest struct {
	FolderID string
}

type ListPamAccessApprovalPoliciesResponse struct {
	Policies []PamAccessApprovalPolicy `json:"policies"`
}

// UpdatePamAccessApprovalPolicyRequest leaves out the name and autoApproval, so the API keeps the stored ones.
type UpdatePamAccessApprovalPolicyRequest struct {
	ID          string                             `json:"-"`
	Constraints PamAccessApprovalPolicyConstraints `json:"constraints"`
	Steps       []ApprovalPolicyStep               `json:"steps"`
	// Sent as an empty list to clear the stored bypassers.
	Bypassers []ApprovalPolicyApprover `json:"bypassers"`
}

type DeletePamAccessApprovalPolicyRequest struct {
	ID string
}

type PamAccessApprovalPolicyResponse struct {
	Policy PamAccessApprovalPolicy `json:"policy"`
}

type EmailDomainVerificationRecord struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

type EmailDomain struct {
	ID                 string                        `json:"id"`
	Domain             string                        `json:"domain"`
	VerificationRecord EmailDomainVerificationRecord `json:"verificationRecord"`
	Status             string                        `json:"status"`
}

type CreateEmailDomainRequest struct {
	Domain string `json:"domain"`
}

type CreateEmailDomainResponse struct {
	EmailDomain EmailDomain `json:"emailDomain"`
}

type ListEmailDomainsResponse struct {
	EmailDomains []EmailDomain `json:"emailDomains"`
}

type GetEmailDomainByIDRequest struct {
	ID string
}

type DeleteEmailDomainRequest struct {
	ID string
}

type VerifyEmailDomainRequest struct {
	ID string
}

type VerifyEmailDomainResponse struct {
	EmailDomain EmailDomain `json:"emailDomain"`
}

type OidcConfig struct {
	ID                     string   `json:"id"`
	OrgID                  string   `json:"orgId"`
	ConfigurationType      string   `json:"configurationType"`
	DiscoveryURL           string   `json:"discoveryURL"`
	Issuer                 string   `json:"issuer"`
	AuthorizationEndpoint  string   `json:"authorizationEndpoint"`
	TokenEndpoint          string   `json:"tokenEndpoint"`
	JwksUri                string   `json:"jwksUri"`
	UserinfoEndpoint       string   `json:"userinfoEndpoint"`
	ClientID               string   `json:"clientId"`
	ClientSecret           string   `json:"clientSecret"`
	AllowedEmailDomains    string   `json:"allowedEmailDomains"`
	JwtSignatureAlgorithm  string   `json:"jwtSignatureAlgorithm"`
	ManageGroupMemberships bool     `json:"manageGroupMemberships"`
	IsActive               bool     `json:"isActive"`
	MfaClaimName           string   `json:"mfaClaimName"`
	MfaAmrValues           []string `json:"mfaAmrValues"`
}

type CreateOidcConfigRequest struct {
	ConfigurationType      string   `json:"configurationType"`
	DiscoveryURL           string   `json:"discoveryURL,omitempty"`
	Issuer                 string   `json:"issuer,omitempty"`
	AuthorizationEndpoint  string   `json:"authorizationEndpoint,omitempty"`
	TokenEndpoint          string   `json:"tokenEndpoint,omitempty"`
	JwksUri                string   `json:"jwksUri,omitempty"`
	UserinfoEndpoint       string   `json:"userinfoEndpoint,omitempty"`
	ClientID               string   `json:"clientId"`
	ClientSecret           string   `json:"clientSecret"`
	AllowedEmailDomains    string   `json:"allowedEmailDomains"`
	JwtSignatureAlgorithm  string   `json:"jwtSignatureAlgorithm"`
	ManageGroupMemberships bool     `json:"manageGroupMemberships"`
	IsActive               bool     `json:"isActive"`
	MfaClaimName           string   `json:"mfaClaimName"`
	MfaAmrValues           []string `json:"mfaAmrValues,omitempty"`
}

type UpdateOidcConfigRequest struct {
	ConfigurationType      string   `json:"configurationType"`
	DiscoveryURL           string   `json:"discoveryURL,omitempty"`
	Issuer                 string   `json:"issuer,omitempty"`
	AuthorizationEndpoint  string   `json:"authorizationEndpoint,omitempty"`
	TokenEndpoint          string   `json:"tokenEndpoint,omitempty"`
	JwksUri                string   `json:"jwksUri,omitempty"`
	UserinfoEndpoint       string   `json:"userinfoEndpoint,omitempty"`
	ClientID               string   `json:"clientId"`
	ClientSecret           string   `json:"clientSecret"`
	AllowedEmailDomains    string   `json:"allowedEmailDomains"`
	JwtSignatureAlgorithm  string   `json:"jwtSignatureAlgorithm"`
	ManageGroupMemberships bool     `json:"manageGroupMemberships"`
	IsActive               bool     `json:"isActive"`
	MfaClaimName           string   `json:"mfaClaimName"`
	MfaAmrValues           []string `json:"mfaAmrValues"`
}

type OrgSsoSettings struct {
	OrgID                 string      `json:"orgId"`
	AuthEnforced          bool        `json:"authEnforced"`
	GoogleSsoAuthEnforced bool        `json:"googleSsoAuthEnforced"`
	BypassOrgAuthEnabled  bool        `json:"bypassOrgAuthEnabled"`
	SsoMfaTrust           SsoMfaTrust `json:"ssoMfaTrust"`
}

type GetOrgSsoSettingsResponse struct {
	SsoSettings OrgSsoSettings `json:"ssoSettings"`
}

type UpdateOrgSsoSettingsRequest struct {
	AuthEnforced          bool        `json:"authEnforced"`
	GoogleSsoAuthEnforced bool        `json:"googleSsoAuthEnforced"`
	BypassOrgAuthEnabled  bool        `json:"bypassOrgAuthEnabled"`
	SsoMfaTrust           SsoMfaTrust `json:"ssoMfaTrust"`
}

type UpdateOrgSsoSettingsResponse struct {
	SsoSettings OrgSsoSettings `json:"ssoSettings"`
}

type SamlConfig struct {
	ID                 string   `json:"id"`
	OrgID              string   `json:"orgId"`
	AuthProvider       string   `json:"authProvider"`
	IsActive           bool     `json:"isActive"`
	EntryPoint         string   `json:"entryPoint"`
	Issuer             string   `json:"issuer"`
	Cert               string   `json:"cert"`
	EnableGroupSync    bool     `json:"enableGroupSync"`
	MfaSignalAttribute *string  `json:"mfaSignalAttribute"`
	MfaAuthnContexts   []string `json:"mfaAuthnContexts"`
	MfaAttributeValues []string `json:"mfaAttributeValues"`
	AcsURL             string   `json:"acsUrl"`
	SpEntityID         string   `json:"spEntityId"`
}

type SamlConfigRequest struct {
	AuthProvider       string   `json:"authProvider"`
	IsActive           bool     `json:"isActive"`
	EntryPoint         string   `json:"entryPoint"`
	Issuer             string   `json:"issuer"`
	Cert               string   `json:"cert"`
	EnableGroupSync    bool     `json:"enableGroupSync"`
	MfaSignalAttribute *string  `json:"mfaSignalAttribute"`
	MfaAuthnContexts   []string `json:"mfaAuthnContexts"`
	MfaAttributeValues []string `json:"mfaAttributeValues"`
}

type LdapConfig struct {
	ID                      string `json:"id"`
	OrgID                   string `json:"orgId"`
	IsActive                bool   `json:"isActive"`
	URL                     string `json:"url"`
	BindDN                  string `json:"bindDN"`
	BindPass                string `json:"bindPass"`
	UniqueUserAttribute     string `json:"uniqueUserAttribute"`
	SearchBase              string `json:"searchBase"`
	SearchFilter            string `json:"searchFilter"`
	GroupSearchBase         string `json:"groupSearchBase"`
	GroupSearchFilter       string `json:"groupSearchFilter"`
	CaCert                  string `json:"caCert"`
	ClientCertificate       string `json:"clientCertificate"`
	HasClientKeyCertificate bool   `json:"hasClientKeyCertificate"`
}

type LdapConfigRequest struct {
	IsActive             bool    `json:"isActive"`
	URL                  string  `json:"url"`
	BindDN               string  `json:"bindDN"`
	BindPass             *string `json:"bindPass,omitempty"`
	UniqueUserAttribute  string  `json:"uniqueUserAttribute"`
	SearchBase           string  `json:"searchBase"`
	SearchFilter         string  `json:"searchFilter"`
	GroupSearchBase      string  `json:"groupSearchBase"`
	GroupSearchFilter    string  `json:"groupSearchFilter"`
	CaCert               string  `json:"caCert"`
	ClientCertificate    string  `json:"clientCertificate"`
	ClientKeyCertificate *string `json:"clientKeyCertificate,omitempty"`
}

type LdapGroupMapGroup struct {
	Slug string `json:"slug"`
}

type LdapGroupMap struct {
	ID          string            `json:"id"`
	LdapGroupCN string            `json:"ldapGroupCN"`
	Group       LdapGroupMapGroup `json:"group"`
}

type CreateLdapGroupMapRequest struct {
	LdapConfigID string `json:"-"`
	LdapGroupCN  string `json:"ldapGroupCN"`
	GroupSlug    string `json:"groupSlug"`
}

type DeleteLdapGroupMapRequest struct {
	LdapConfigID string
	GroupMapID   string
}
