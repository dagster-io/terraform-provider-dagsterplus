package client

import (
	"context"
	"fmt"

	"github.com/dagster-io/terraform-provider-dagsterplus/internal/client/schema"
)

// Secret represents a Dagster+ environment secret.
type Secret struct {
	ID                            string
	SecretName                    string
	SecretValue                   string
	FullDeploymentScope           bool
	AllBranchDeploymentsScope     bool
	SpecificBranchDeploymentScope string
	LocalDeploymentScope          bool
	LocationNames                 []string
}

// CreateSecret creates a new secret in the given deployment. Pass deployment=""
// to use the provider's default endpoint (the organization's prod deployment).
func (c *Client) CreateSecret(ctx context.Context, deployment string, s Secret) (*Secret, error) {
	locationNames := make([]string, len(s.LocationNames))
	copy(locationNames, s.LocationNames)

	resp, err := schema.CreateSecret(ctx, c.gqlClient(deployment),
		s.SecretName, s.SecretValue,
		s.FullDeploymentScope, s.AllBranchDeploymentsScope,
		s.SpecificBranchDeploymentScope, s.LocalDeploymentScope,
		locationNames,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateSecret: %w", err)
	}

	switch r := resp.CreateSecret.(type) {
	case *schema.CreateSecretCreateSecretCreateOrUpdateSecretSuccess:
		return secretFromSecret(r.Secret.Id, r.Secret.SecretName, r.Secret.SecretValue,
			r.Secret.FullDeploymentScope, r.Secret.AllBranchDeploymentsScope,
			r.Secret.SpecificBranchDeploymentScope, r.Secret.LocalDeploymentScope,
			r.Secret.LocationNames), nil
	case *schema.CreateSecretCreateSecretTooManySecretsError:
		return nil, fmt.Errorf("CreateSecret: %s", r.Message)
	case *schema.CreateSecretCreateSecretInvalidSecretInputError:
		return nil, fmt.Errorf("CreateSecret: %s", r.Message)
	case *schema.CreateSecretCreateSecretSecretAlreadyExistsError:
		return nil, fmt.Errorf("CreateSecret: %s", r.Message)
	default:
		return nil, fmt.Errorf("CreateSecret: unexpected result type %T", resp.CreateSecret)
	}
}

// UpdateSecret updates an existing secret in the given deployment.
func (c *Client) UpdateSecret(ctx context.Context, deployment string, s Secret) (*Secret, error) {
	locationNames := make([]string, len(s.LocationNames))
	copy(locationNames, s.LocationNames)

	resp, err := schema.UpdateSecret(ctx, c.gqlClient(deployment),
		s.ID, s.SecretName, s.SecretValue,
		s.FullDeploymentScope, s.AllBranchDeploymentsScope,
		s.SpecificBranchDeploymentScope, s.LocalDeploymentScope,
		locationNames,
	)
	if err != nil {
		return nil, fmt.Errorf("UpdateSecret: %w", err)
	}

	switch r := resp.UpdateSecret.(type) {
	case *schema.UpdateSecretUpdateSecretCreateOrUpdateSecretSuccess:
		return secretFromSecret(r.Secret.Id, r.Secret.SecretName, r.Secret.SecretValue,
			r.Secret.FullDeploymentScope, r.Secret.AllBranchDeploymentsScope,
			r.Secret.SpecificBranchDeploymentScope, r.Secret.LocalDeploymentScope,
			r.Secret.LocationNames), nil
	case *schema.UpdateSecretUpdateSecretTooManySecretsError:
		return nil, fmt.Errorf("UpdateSecret: %s", r.Message)
	case *schema.UpdateSecretUpdateSecretInvalidSecretInputError:
		return nil, fmt.Errorf("UpdateSecret: %s", r.Message)
	default:
		return nil, fmt.Errorf("UpdateSecret: unexpected result type %T", resp.UpdateSecret)
	}
}

// DeleteSecret deletes a secret by ID from the given deployment.
func (c *Client) DeleteSecret(ctx context.Context, deployment, secretID string) error {
	resp, err := schema.DeleteSecret(ctx, c.gqlClient(deployment), secretID)
	if err != nil {
		return fmt.Errorf("DeleteSecret: %w", err)
	}

	switch resp.DeleteSecret.(type) {
	case *schema.DeleteSecretDeleteSecretDeleteSecretSuccess:
		return nil
	default:
		return fmt.Errorf("DeleteSecret: unexpected result type %T", resp.DeleteSecret)
	}
}

// GetSecretByID retrieves a secret by its ID from the given deployment.
func (c *Client) GetSecretByID(ctx context.Context, deployment, secretID string) (*Secret, error) {
	secrets, err := c.ListSecrets(ctx, deployment)
	if err != nil {
		return nil, err
	}
	for i := range secrets {
		if secrets[i].ID == secretID {
			return &secrets[i], nil
		}
	}
	return nil, fmt.Errorf("GetSecretByID: secret %q not found", secretID)
}

// GetSecretByName retrieves a secret by its name from the given deployment.
func (c *Client) GetSecretByName(ctx context.Context, deployment, name string) (*Secret, error) {
	resp, err := schema.ListSecrets(ctx, c.gqlClient(deployment), name)
	if err != nil {
		return nil, fmt.Errorf("GetSecretByName: %w", err)
	}

	switch r := resp.SecretsOrError.(type) {
	case *schema.ListSecretsSecretsOrErrorSecrets:
		for _, s := range r.Secrets {
			if s.SecretName == name {
				return secretFromSecret(s.Id, s.SecretName, s.SecretValue,
					s.FullDeploymentScope, s.AllBranchDeploymentsScope,
					s.SpecificBranchDeploymentScope, s.LocalDeploymentScope,
					s.LocationNames), nil
			}
		}
		return nil, fmt.Errorf("GetSecretByName: secret %q not found", name)
	default:
		return nil, fmt.Errorf("GetSecretByName: unexpected result type %T", resp.SecretsOrError)
	}
}

// ListSecrets returns all secrets in the given deployment.
func (c *Client) ListSecrets(ctx context.Context, deployment string) ([]Secret, error) {
	resp, err := schema.ListSecrets(ctx, c.gqlClient(deployment), "")
	if err != nil {
		return nil, fmt.Errorf("ListSecrets: %w", err)
	}

	switch r := resp.SecretsOrError.(type) {
	case *schema.ListSecretsSecretsOrErrorSecrets:
		result := make([]Secret, len(r.Secrets))
		for i, s := range r.Secrets {
			result[i] = *secretFromSecret(s.Id, s.SecretName, s.SecretValue,
				s.FullDeploymentScope, s.AllBranchDeploymentsScope,
				s.SpecificBranchDeploymentScope, s.LocalDeploymentScope,
				s.LocationNames)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("ListSecrets: unexpected result type %T", resp.SecretsOrError)
	}
}

func secretFromSecret(id, name, value string, fullDeploy, allBranch bool, specificBranch string, local bool, locationNames []string) *Secret {
	locs := make([]string, len(locationNames))
	copy(locs, locationNames)
	return &Secret{
		ID:                            id,
		SecretName:                    name,
		SecretValue:                   value,
		FullDeploymentScope:           fullDeploy,
		AllBranchDeploymentsScope:     allBranch,
		SpecificBranchDeploymentScope: specificBranch,
		LocalDeploymentScope:          local,
		LocationNames:                 locs,
	}
}
