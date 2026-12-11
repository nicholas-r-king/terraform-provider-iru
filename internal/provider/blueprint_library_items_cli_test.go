// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestTerraformCLIBlueprintLibraryItems(t *testing.T) {
	const blueprint = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	const item = "11111111-2222-4333-8444-555555555555"
	run, write := mockTerraform(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == "GET" && req.URL.Path == "/api/v1/blueprints/"+blueprint:
			_, _ = io.WriteString(w, `{"id":"`+blueprint+`","name":"Synthetic map","type":"map","enrollment_code":{"code":"do-not-retain"}}`)
		case req.Method == "GET" && req.URL.Path == "/api/v1/blueprints/"+blueprint+"/list-library-items":
			_, _ = io.WriteString(w, `{"count":1,"next":null,"results":[{"id":"`+strings.ToUpper(item)+`","name":"Synthetic item","assignment_node_id":"do-not-retain"}]}`)
		default:
			t.Error("membership lookup made wrong request or mutation")
			w.WriteHeader(403)
		}
	}))
	write(`data "iru_blueprint_library_items" "example" {
  blueprint_id = "` + strings.ToUpper(blueprint) + `"
}

check "membership" {
  assert {
    condition     = data.iru_blueprint_library_items.example.library_item_ids == toset(["` + item + `"])
    error_message = "membership drifted"
  }
}
`)
	run(0, "apply", "-auto-approve", "-no-color")
	run(0, "plan", "-no-color", "-detailed-exitcode")
	state := run(0, "show", "-json")
	if !strings.Contains(state, "Synthetic item") || !strings.Contains(state, `"blueprint_type":"map"`) || strings.Contains(state, "do-not-retain") {
		t.Fatal("membership state projection invalid")
	}
}

func TestTerraformCLIBlueprintLibraryItemsRejectsNames(t *testing.T) {
	run, write := mockTerraform(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("invalid Blueprint ID reached the API")
		w.WriteHeader(403)
	}))
	write("data \"iru_blueprint_library_items\" \"example\" {\n  blueprint_id = \"Production\"\n}\n")
	if out := run(1, "plan", "-no-color"); !strings.Contains(out, "Invalid Blueprint UUID") {
		t.Fatal("a Blueprint name must be refused before any request")
	}
}
