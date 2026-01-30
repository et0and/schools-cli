// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/stainless-sdks/schools-cli/internal/mocktest"
)

func TestSchoolsRetrieve(t *testing.T) {
	t.Skip("Prism tests are disabled")
	mocktest.TestRunMockTestWithFlags(
		t,
		"schools", "retrieve",
		"--school-id", "schoolId",
	)
}

func TestSchoolsList(t *testing.T) {
	t.Skip("Prism tests are disabled")
	mocktest.TestRunMockTestWithFlags(
		t,
		"schools", "list",
		"--authority", "authority",
		"--city", "city",
		"--limit", "1",
		"--name", "name",
		"--org-type", "org_type",
		"--page", "1",
		"--status", "status",
		"--suburb", "suburb",
	)
}

func TestSchoolsByAuthority(t *testing.T) {
	t.Skip("Prism tests are disabled")
	mocktest.TestRunMockTestWithFlags(
		t,
		"schools", "by-authority",
		"--authority", "authority",
		"--limit", "1",
		"--page", "1",
	)
}

func TestSchoolsByCity(t *testing.T) {
	t.Skip("Prism tests are disabled")
	mocktest.TestRunMockTestWithFlags(
		t,
		"schools", "by-city",
		"--city", "city",
		"--limit", "1",
		"--page", "1",
	)
}

func TestSchoolsByStatus(t *testing.T) {
	t.Skip("Prism tests are disabled")
	mocktest.TestRunMockTestWithFlags(
		t,
		"schools", "by-status",
		"--status", "status",
		"--limit", "1",
		"--page", "1",
	)
}

func TestSchoolsBySuburb(t *testing.T) {
	t.Skip("Prism tests are disabled")
	mocktest.TestRunMockTestWithFlags(
		t,
		"schools", "by-suburb",
		"--suburb", "suburb",
		"--limit", "1",
		"--page", "1",
	)
}

func TestSchoolsSearch(t *testing.T) {
	t.Skip("Prism tests are disabled")
	mocktest.TestRunMockTestWithFlags(
		t,
		"schools", "search",
		"--q", "x",
		"--limit", "1",
		"--page", "1",
	)
}
