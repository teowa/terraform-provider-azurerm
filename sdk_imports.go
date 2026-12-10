// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build sdk_imports

package main

// Keep the Cloud Health SDK vendored without loading it in normal provider builds.
import _ "github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01"
