package provider_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/dagster-io/terraform-provider-dagsterplus/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccSecretResource_basic(t *testing.T) {
	rName := "ACC_TF_" + strings.ToUpper(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSecretDestroyed(rName),
		Steps: []resource.TestStep{
			// Create and Read
			{
				Config: providerConfig() + testAccSecretConfig(rName, "initial-value"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "secret_name", rName),
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "secret_value", "initial-value"),
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "full_deployment_scope", "true"),
					resource.TestCheckResourceAttrSet("dagsterplus_secret.test", "id"),
				),
			},
			// Update secret value
			{
				Config: providerConfig() + testAccSecretConfig(rName, "updated-value"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "secret_value", "updated-value"),
				),
			},
			// Import
			{
				ResourceName:      "dagsterplus_secret.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccSecretResource_deployment verifies that a secret with `deployment` set
// is created in that deployment (not in the provider's default deployment),
// can be read back through the data source, and imports with the
// "<deployment>/<secret_id>" ID format.
func TestAccSecretResource_deployment(t *testing.T) {
	rName := "ACC_TF_" + strings.ToUpper(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))
	deployment := testAccDeployment2()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccDeployment2PreCheck(t)
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckSecretDestroyedIn(deployment, rName),
			testAccCheckSecretDestroyedIn("", rName),
		),
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + testAccSecretDeploymentConfig(deployment, rName, "initial-value"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "deployment", deployment),
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "secret_name", rName),
					resource.TestCheckResourceAttrSet("dagsterplus_secret.test", "id"),
					resource.TestCheckResourceAttrPair("data.dagsterplus_secret.test", "id", "dagsterplus_secret.test", "id"),
					resource.TestCheckResourceAttr("data.dagsterplus_secret.test", "secret_value", "initial-value"),
					testAccCheckSecretExistsIn(deployment, rName, true),
					testAccCheckSecretExistsIn("", rName, false),
				),
			},
			{
				Config: providerConfig() + testAccSecretDeploymentConfig(deployment, rName, "updated-value"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "secret_value", "updated-value"),
				),
			},
			{
				ResourceName:      "dagsterplus_secret.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["dagsterplus_secret.test"]
					if !ok {
						return "", fmt.Errorf("resource not found: dagsterplus_secret.test")
					}
					return deployment + "/" + rs.Primary.ID, nil
				},
			},
		},
	})
}

func testAccSecretDeploymentConfig(deployment, name, value string) string {
	return fmt.Sprintf(`
resource "dagsterplus_secret" "test" {
  deployment            = %q
  secret_name           = %q
  secret_value          = %q
  full_deployment_scope = true
}

data "dagsterplus_secret" "test" {
  deployment  = dagsterplus_secret.test.deployment
  secret_name = dagsterplus_secret.test.secret_name
}
`, deployment, name, value)
}

func testAccCheckSecretExistsIn(deployment, name string, want bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		c := client.New(
			os.Getenv("DAGSTER_CLOUD_ORGANIZATION"),
			os.Getenv("DAGSTER_CLOUD_API_TOKEN"),
			"",
		)
		_, err := c.GetSecretByName(context.Background(), deployment, name)
		found := err == nil
		if err != nil && !strings.Contains(err.Error(), "not found") {
			return fmt.Errorf("looking up secret %q in deployment %q: %w", name, deployment, err)
		}
		if found != want {
			return fmt.Errorf("secret %q in deployment %q: found=%t, want %t", name, deployment, found, want)
		}
		return nil
	}
}

func testAccCheckSecretDestroyedIn(deployment, name string) resource.TestCheckFunc {
	return testAccCheckSecretExistsIn(deployment, name, false)
}

// TestAccSecretResource_writeOnly moves a secret from secret_value to
// secret_value_wo, and verifies that the value stays out of state and only
// changes with secret_value_wo_version.
func TestAccSecretResource_writeOnly(t *testing.T) {
	rName := "ACC_TF_" + strings.ToUpper(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))
	config := func(value string, version int, local bool) string {
		return providerConfig() + fmt.Sprintf(`
resource "dagsterplus_secret" "test" {
  secret_name             = %q
  secret_value_wo         = %q
  secret_value_wo_version = %d
  full_deployment_scope   = true
  local_deployment_scope  = %t
}
`, rName, value, version, local)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSecretDestroyed(rName),
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + testAccSecretConfig(rName, "wo-value-0"),
				Check:  resource.TestCheckResourceAttr("dagsterplus_secret.test", "secret_value", "wo-value-0"),
			},
			// Move to the write-only attribute.
			{
				Config: config("wo-value-1", 1, false),
				Check:  testAccCheckSecretWriteOnly(rName, "wo-value-1"),
			},
			// A new value without a new version is not sent, even when another
			// attribute is updated.
			{
				Config: config("wo-value-2", 1, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretWriteOnly(rName, "wo-value-1"),
					resource.TestCheckResourceAttr("dagsterplus_secret.test", "local_deployment_scope", "true"),
				),
			},
			{
				Config: config("wo-value-2", 2, true),
				Check:  testAccCheckSecretWriteOnly(rName, "wo-value-2"),
			},
		},
	})
}

// testAccCheckSecretWriteOnly verifies the value held by Dagster+, and that no
// secret value is present in state.
func testAccCheckSecretWriteOnly(name, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for k, v := range s.RootModule().Resources["dagsterplus_secret.test"].Primary.Attributes {
			if strings.Contains(v, "wo-value") {
				return fmt.Errorf("secret value found in state attribute %q", k)
			}
		}
		c := client.New(
			os.Getenv("DAGSTER_CLOUD_ORGANIZATION"),
			os.Getenv("DAGSTER_CLOUD_API_TOKEN"),
			"",
		)
		secret, err := c.GetSecretByName(context.Background(), "", name)
		if err != nil {
			return err
		}
		if secret.SecretValue != want {
			return fmt.Errorf("secret value = %q, want %q", secret.SecretValue, want)
		}
		return nil
	}
}

// TestAccSecretResource_disappears verifies Terraform detects drift when the secret is
// deleted outside of Terraform.
func TestAccSecretResource_disappears(t *testing.T) {
	rName := "ACC_TF_" + strings.ToUpper(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSecretDestroyed(rName),
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + testAccSecretConfig(rName, "initial-value"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("dagsterplus_secret.test", "id"),
					testAccSecretDisappears("dagsterplus_secret.test"),
				),
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func testAccSecretDisappears(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		c := client.New(
			os.Getenv("DAGSTER_CLOUD_ORGANIZATION"),
			os.Getenv("DAGSTER_CLOUD_API_TOKEN"),
			"",
		)
		return c.DeleteSecret(context.Background(), rs.Primary.Attributes["deployment"], rs.Primary.ID)
	}
}

func testAccSecretConfig(name, value string) string {
	return fmt.Sprintf(`
resource "dagsterplus_secret" "test" {
  secret_name          = %q
  secret_value         = %q
  full_deployment_scope = true
}
`, name, value)
}

func testAccCheckSecretDestroyed(name string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		c := client.New(
			os.Getenv("DAGSTER_CLOUD_ORGANIZATION"),
			os.Getenv("DAGSTER_CLOUD_API_TOKEN"),
			"",
		)
		secrets, err := c.ListSecrets(context.Background(), "")
		if err != nil {
			return fmt.Errorf("listing secrets: %w", err)
		}
		for _, s := range secrets {
			if s.SecretName == name {
				return fmt.Errorf("secret %q still exists with ID %q", name, s.ID)
			}
		}
		return nil
	}
}
