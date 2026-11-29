package storagecache_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storagecache/2024-07-01/autoexportjobs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ManagedLustreFileSystemAutoExportJobResource struct{}

func (r ManagedLustreFileSystemAutoExportJobResource) Exists(ctx context.Context, clients *clients.Client, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := autoexportjobs.ParseAutoExportJobID(state.ID)
	if err != nil {
		return nil, err
	}

	client := clients.StorageCache.AutoExportJobs
	resp, err := client.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}
	return pointer.To(resp.Model != nil), nil
}

func TestAccManagedLustreFileSystemExportJob_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_managed_lustre_file_system_auto_export_job", "test")
	r := ManagedLustreFileSystemAutoExportJobResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccManagedLustreFileSystemExportJob_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_managed_lustre_file_system_auto_export_job", "test")
	r := ManagedLustreFileSystemAutoExportJobResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccManagedLustreFileSystemExportJob_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_managed_lustre_file_system_auto_export_job", "test")
	r := ManagedLustreFileSystemAutoExportJobResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccManagedLustreFileSystemExportJob_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_managed_lustre_file_system_auto_export_job", "test")
	r := ManagedLustreFileSystemAutoExportJobResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func (r ManagedLustreFileSystemAutoExportJobResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_managed_lustre_file_system_auto_export_job" "test" {
  name                          = "acctest-amlfsaej-%d"
  managed_lustre_file_system_id = azurerm_managed_lustre_file_system.test.id
  location                      = azurerm_resource_group.test.location

  auto_export_prefixes = ["/"]
}
`, r.completeAutoJob(data), data.RandomInteger)
}

func (r ManagedLustreFileSystemAutoExportJobResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_managed_lustre_file_system_auto_export_job" "test" {
  name                          = "acctest-amlfsaej-%d"
  managed_lustre_file_system_id = azurerm_managed_lustre_file_system.test.id
  location                      = azurerm_resource_group.test.location

  auto_export_prefixes = ["/"]
  admin_status_enabled = false
}
`, r.completeAutoJob(data), data.RandomInteger)
}

func (r ManagedLustreFileSystemAutoExportJobResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_managed_lustre_file_system_auto_export_job" "test" {
  name                          = "acctest-amlfsaej-%d"
  managed_lustre_file_system_id = azurerm_managed_lustre_file_system.test.id
  location                      = azurerm_resource_group.test.location

  auto_export_prefixes = ["/export"]
  admin_status_enabled = false
}
`, r.completeAutoJob(data), data.RandomInteger)
}

func (r ManagedLustreFileSystemAutoExportJobResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_managed_lustre_file_system_auto_export_job" "import" {
  name                          = azurerm_managed_lustre_file_system_auto_export_job.test.name
  managed_lustre_file_system_id = azurerm_managed_lustre_file_system_auto_export_job.test.managed_lustre_file_system_id
  location                      = azurerm_managed_lustre_file_system_auto_export_job.test.location

  auto_export_prefixes = azurerm_managed_lustre_file_system_auto_export_job.test.auto_export_prefixes
}
`, r.basic(data))
}

func (r ManagedLustreFileSystemAutoExportJobResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-amlfs-%d"
  location = "%s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctest-vnet-%d"
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "test" {
  name                 = "acctest-subnet-%d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/24"]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger, data.RandomInteger)
}

func (r ManagedLustreFileSystemAutoExportJobResource) templateForAutoJob(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_storage_account" "test" {
  name                            = "acctestsa%s"
  resource_group_name             = azurerm_resource_group.test.name
  location                        = azurerm_resource_group.test.location
  account_tier                    = "Standard"
  account_replication_type        = "LRS"
  allow_nested_items_to_be_public = false
}

resource "azurerm_storage_container" "test" {
  name               = "acctestsc"
  storage_account_id = azurerm_storage_account.test.id
}

resource "azurerm_storage_container" "test2" {
  name               = "acctestsc2"
  storage_account_id = azurerm_storage_account.test.id
}

data "azuread_service_principal" "test" {
  display_name = "HPC Cache Resource Provider"
}

resource "azurerm_role_assignment" "test" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Contributor"
  principal_id         = data.azuread_service_principal.test.object_id
}

resource "azurerm_role_assignment" "test2" {
  scope                = azurerm_storage_account.test.id
  role_definition_name = "Storage Blob Data Contributor"
  principal_id         = data.azuread_service_principal.test.object_id
}

resource "time_sleep" "wait_for_role_assignments" {
  create_duration = "30s"

  depends_on = [azurerm_role_assignment.test, azurerm_role_assignment.test2]
}
`, r.template(data), data.RandomString)
}

func (r ManagedLustreFileSystemAutoExportJobResource) completeAutoJob(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_managed_lustre_file_system" "test" {
  name                   = "acctest-amlfs-%d"
  resource_group_name    = azurerm_resource_group.test.name
  location               = azurerm_resource_group.test.location
  sku_name               = "AMLFS-Durable-Premium-250"
  subnet_id              = azurerm_subnet.test.id
  storage_capacity_in_tb = 8
  zones                  = ["1"]

  maintenance_window {
    day_of_week        = "Friday"
    time_of_day_in_utc = "22:00"
  }

  hsm_setting {
    container_id         = azurerm_storage_container.test.id
    logging_container_id = azurerm_storage_container.test2.id
  }

  depends_on = [time_sleep.wait_for_role_assignments]
}
`, r.templateForAutoJob(data), data.RandomInteger)
}
