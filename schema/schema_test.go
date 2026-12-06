package schema_test

import (
	"testing"

	"github.com/jeffWelling/vkj/schema"
)

func TestAnnotateAvailabilityUsesMethodAndNormalizedRoute(t *testing.T) {
	leaf := map[string]interface{}{"name": "create"}
	project := map[string]interface{}{"name": "project", "commands": []map[string]interface{}{leaf}}
	doc := map[string]interface{}{"commands": []map[string]interface{}{project}}

	schema.AnnotateAvailability(doc, map[string]bool{"POST /projects": true}, "token")
	if leaf["availability"] != "available" || leaf["available"] != true {
		t.Fatalf("annotation = %#v", leaf)
	}
	api, ok := leaf["api"].(map[string]string)
	if !ok || api["method"] != "POST" || api["path"] != "/api/v1/projects" {
		t.Fatalf("api mapping = %#v", leaf["api"])
	}
}

func TestAnnotateAvailabilityRejectsWrongMethod(t *testing.T) {
	leaf := map[string]interface{}{"name": "create"}
	project := map[string]interface{}{"name": "project", "commands": []map[string]interface{}{leaf}}
	doc := map[string]interface{}{"commands": []map[string]interface{}{project}}

	schema.AnnotateAvailability(doc, map[string]bool{"PUT /projects": true}, "token")
	if leaf["availability"] != "unavailable" || leaf["available"] != false {
		t.Fatalf("annotation = %#v", leaf)
	}
}

func TestAnnotateAvailabilityMatchesGenericReactionRoute(t *testing.T) {
	leaf := map[string]interface{}{"name": "add"}
	reaction := map[string]interface{}{"name": "reaction", "commands": []map[string]interface{}{leaf}}
	doc := map[string]interface{}{"commands": []map[string]interface{}{reaction}}
	routes := map[string]bool{"POST /{entitykind}/{entityid}/reactions": true}

	schema.AnnotateAvailability(doc, routes, "token")
	if leaf["availability"] != "available" || leaf["available"] != true {
		t.Fatalf("annotation = %#v", leaf)
	}
}

func TestAnnotateAvailabilityMarksUnknownWithoutRoutes(t *testing.T) {
	leaf := map[string]interface{}{"name": "create"}
	project := map[string]interface{}{"name": "project", "commands": []map[string]interface{}{leaf}}
	doc := map[string]interface{}{"commands": []map[string]interface{}{project}}
	schema.AnnotateAvailability(doc, nil, "token")
	if leaf["availability"] != "unknown" {
		t.Fatalf("availability = %#v", leaf["availability"])
	}
}

func TestAnnotateAvailabilityMarksUnsupportedShareUpdate(t *testing.T) {
	leaf := map[string]interface{}{"name": "update"}
	share := map[string]interface{}{"name": "share", "commands": []map[string]interface{}{leaf}}
	doc := map[string]interface{}{"commands": []map[string]interface{}{share}}
	schema.AnnotateAvailability(doc, map[string]bool{"GET /projects/{project}/shares/{share}": true}, "token")
	if leaf["availability"] != "unavailable" || leaf["available"] != false {
		t.Fatalf("annotation = %#v", leaf)
	}
}
