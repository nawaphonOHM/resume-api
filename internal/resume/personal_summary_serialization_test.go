// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

func personalSummaryTestItems() []*PersonalSummaryItem {
	return []*PersonalSummaryItem{
		{Title: "Introduction", Detail: "First detail", OrderNumber: 1},
		{Title: "Experience", Detail: "Second detail", OrderNumber: 2},
	}
}

func marshalPersonalSummaryTestDocument(t *testing.T, items []*PersonalSummaryItem) []byte {
	t.Helper()
	encoded, err := mongodb.Marshal(Document[[]*PersonalSummaryItem]{Value: items, Version: 1})
	assertNoError(t, err)
	return encoded
}

func decodePersonalSummaryBSONItems(t *testing.T, encoded []byte) mongodb.A {
	t.Helper()
	var raw mongodb.M
	assertNoError(t, mongodb.Unmarshal(encoded, &raw))
	items, ok := raw["value"].(mongodb.A)
	if !ok {
		t.Fatalf("expected BSON value array, got %#v", raw["value"])
	}
	return items
}

func personalSummaryBSONFields(t *testing.T, item any) map[string]any {
	t.Helper()
	document, ok := item.(mongodb.D)
	if !ok {
		t.Fatalf("expected BSON item to be an ordered document, got %#v", item)
	}
	fields := make(map[string]any, len(document))
	for _, field := range document {
		fields[field.Key] = field.Value
	}
	return fields
}

func assertPersonalSummaryBSONField(t *testing.T, fields map[string]any, key string, expected any) {
	t.Helper()
	value, ok := fields[key]
	if !ok || value != expected {
		t.Fatalf("expected BSON field %q to be %#v, got %#v", key, expected, value)
	}
}

func assertPersonalSummaryBSONFields(t *testing.T, encoded []byte, expected *PersonalSummaryItem) {
	t.Helper()
	items := decodePersonalSummaryBSONItems(t, encoded)
	if len(items) == 0 {
		t.Fatal("expected at least one BSON item")
	}
	fields := personalSummaryBSONFields(t, items[0])
	assertPersonalSummaryBSONField(t, fields, "title", expected.Title)
	assertPersonalSummaryBSONField(t, fields, "detail", expected.Detail)
	assertPersonalSummaryBSONField(t, fields, "order_number", int32(expected.OrderNumber))
}

func TestPersonalSummaryBSONFields(t *testing.T) {
	expected := personalSummaryTestItems()
	encoded := marshalPersonalSummaryTestDocument(t, expected)
	assertPersonalSummaryBSONFields(t, encoded, expected[0])
}

func TestPersonalSummaryBSONRoundTrip(t *testing.T) {
	expected := personalSummaryTestItems()
	encoded := marshalPersonalSummaryTestDocument(t, expected)
	var decoded Document[[]*PersonalSummaryItem]
	assertNoError(t, mongodb.Unmarshal(encoded, &decoded))
	if !reflect.DeepEqual(decoded.Value, expected) {
		t.Fatalf("expected decoded BSON items %#v, got %#v", expected, decoded.Value)
	}
}

func TestPersonalSummaryJSONFields(t *testing.T) {
	expected := personalSummaryTestItems()
	jsonData, err := json.Marshal(expected)
	assertNoError(t, err)
	const expectedJSON = `[{"title":"Introduction","detail":"First detail","order_number":1},` +
		`{"title":"Experience","detail":"Second detail","order_number":2}]`
	if string(jsonData) != expectedJSON {
		t.Fatalf("expected JSON %s, got %s", expectedJSON, jsonData)
	}
}
