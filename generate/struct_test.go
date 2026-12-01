package generate

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/GannettDigital/jstransform/jsonschema"

	"github.com/stretchr/testify/assert"
)

func TestAddField(t *testing.T) {
	tests := []struct {
		description string
		fields      extractedFields
		tree        []string
		instance    jsonschema.Instance
		want        extractedFields
	}{
		{
			description: "Simple scalar field",
			fields:      make(map[string]*extractedField),
			tree:        []string{"field"},
			instance:    jsonschema.Instance{Type: []string{"string"}},
			want: extractedFields{
				"field": &extractedField{
					name:     "Field",
					jsonType: "string",
					jsonName: "field",
				},
			},
		},
		{
			description: "Array field",
			fields:      make(map[string]*extractedField),
			tree:        []string{"arrayfield"},
			instance:    jsonschema.Instance{Type: []string{"array"}, Items: []byte(`{ "type": "string" }`)},
			want: extractedFields{
				"arrayfield": &extractedField{
					name:     "Arrayfield",
					jsonType: "",
					jsonName: "arrayfield",
					array:    true,
				},
			},
		},
		{
			description: "Array field 2nd call",
			fields: extractedFields{
				"arrayfield": &extractedField{
					name:     "Arrayfield",
					jsonType: "",
					jsonName: "arrayfield",
					array:    true,
				},
			},
			tree:     []string{"arrayfield"},
			instance: jsonschema.Instance{Type: []string{"string"}},
			want: extractedFields{
				"arrayfield": &extractedField{
					name:     "Arrayfield",
					jsonType: "string",
					jsonName: "arrayfield",
					array:    true,
				},
			},
		},
		{
			description: "Struct field",
			fields:      make(map[string]*extractedField),
			tree:        []string{"structfield"},
			instance:    jsonschema.Instance{Type: []string{"object"}},
			want: extractedFields{
				"structfield": &extractedField{
					name:           "Structfield",
					jsonType:       "object",
					jsonName:       "structfield",
					fields:         make(map[string]*extractedField),
					requiredFields: make(map[string]bool),
				},
			},
		},
		{
			description: "Field in an existing child struct",
			fields: extractedFields{
				"structfield": &extractedField{
					name:           "Structfield",
					jsonType:       "object",
					jsonName:       "structfield",
					fields:         make(map[string]*extractedField),
					requiredFields: make(map[string]bool),
				},
			},
			tree:     []string{"structfield", "child"},
			instance: jsonschema.Instance{Type: []string{"string"}},
			want: extractedFields{
				"structfield": &extractedField{
					name:     "Structfield",
					jsonType: "object",
					jsonName: "structfield",
					fields: map[string]*extractedField{
						"child": {
							name:     "child",
							jsonType: "string",
							jsonName: "Child",
						},
					},
					requiredFields: make(map[string]bool),
				},
			},
		},
	}

	for _, test := range tests {
		if err := addField(test.fields, test.tree, test.instance, nil, ""); err != nil {
			t.Fatalf("Test %q - failed to add fields: %v", test.description, err)
		}

		if len(test.fields) != len(test.want) {
			t.Errorf("Test %q - got %d fields want %d", test.description, len(test.fields), len(test.want))
		}
		for key, field := range test.fields {
			got, want := field, test.want[key]
			if want == nil {
				t.Errorf("Test %q - got value for key %q, want nil", test.description, key)
				continue
			}

			if got.fields != nil && want.fields != nil {
				// Note this is not recursive so I need a better solution if I ever have tests going more than two layers
				if gotf, wantf := len(got.fields), len(want.fields); gotf != wantf {
					t.Errorf("Test %q - got %d child fields, want %d", test.description, gotf, wantf)
				}
				got.fields, want.fields = nil, nil
			}
			if !reflect.DeepEqual(*got, *want) {
				t.Errorf("Test %q - got %#v, want %#v", test.description, *got, *want)
			}
		}
	}
}

func TestExtractedFields_Sorted(t *testing.T) {
	a := &extractedField{name: "A"}
	b := &extractedField{name: "B"}
	c := &extractedField{name: "C"}
	tests := []struct {
		description string
		efs         extractedFields
		want        []*extractedField
	}{
		{
			description: "already sorted",
			efs:         extractedFields{"a": a, "b": b},
			want:        []*extractedField{a, b},
		},
		{
			description: "needs sorting",
			efs:         extractedFields{"C": c, "a": a, "b": b},
			want:        []*extractedField{a, b, c},
		},
	}

	for _, test := range tests {
		got := test.efs.Sorted()
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("Test %q - got %v, want %v", test.description, got, test.want)
		}
	}
}

func TestExtractedField_Write(t *testing.T) {
	a := &extractedField{name: "A", jsonName: "a", jsonType: "string", array: true}
	b := &extractedField{name: "B", jsonName: "b", jsonType: "boolean", array: false}
	tests := []struct {
		description            string
		ef                     *extractedField
		prefix                 string
		descriptionAsStructTag bool
		required               bool
		want                   string
	}{
		{
			description: "Write scalr with no prefix",
			ef:          &extractedField{name: "Field", jsonName: "field", jsonType: "number"},
			want:        "Field\tfloat64\t`json:\"field,omitempty\"`\n",
		},
		{
			description: "Write scalr with descrition as comment",
			ef:          &extractedField{name: "Field", jsonName: "field", jsonType: "number", description: "I expect a better description"},
			want:        "// I expect a better description\nField\tfloat64\t`json:\"field,omitempty\"`\n",
		},
		{
			description:            "Write scalr with descrition as struct tag",
			ef:                     &extractedField{name: "Field", jsonName: "field", jsonType: "number", description: "I expect a better description"},
			descriptionAsStructTag: true,
			want:                   "Field\tfloat64\t`json:\"field,omitempty\" description:\"I expect a better description\"`\n",
		},
		{
			description: "Write array scalr with prefix, required",
			ef:          &extractedField{name: "Field", jsonName: "field", jsonType: "number", array: true},
			prefix:      "\t",
			required:    true,
			want:        "\tField\t[]float64\t`json:\"field\"`\n",
		},
		{
			description: "Write struct",
			ef:          &extractedField{name: "Field", jsonName: "field", jsonType: "object", fields: extractedFields{"a": a, "b": b}},
			want:        "Field\tstruct {\n\tA\t[]string\t`json:\"a,omitempty\"`\n\tB\tbool\t`json:\"b,omitempty\"`\n\t}\t`json:\"field,omitzero\"`\n",
		},
		{
			description: "Write struct, required children",
			ef: &extractedField{
				name:           "Field",
				jsonName:       "field",
				jsonType:       "object",
				fields:         extractedFields{"a": a, "b": b},
				requiredFields: map[string]bool{"a": true, "b": true},
			},
			want: "Field\tstruct {\n\tA\t[]string\t`json:\"a\"`\n\tB\tbool\t`json:\"b\"`\n\t}\t`json:\"field,omitzero\"`\n",
		},
	}

	for _, test := range tests {
		buf := &bytes.Buffer{}
		emptyMap := make(map[string]*generatedStruct)
		if err := test.ef.write(buf, test.prefix, test.required, test.descriptionAsStructTag, false, nil, emptyMap); err != nil {
			t.Fatalf("Test %q - failed write: %v", test.description, err)
		}
		if got, want := buf.String(), test.want; got != want {
			t.Errorf("Test %q - got\n%s\nwant\n%s", test.description, got, want)
		}
	}
}

func TestGeneratedStruct(t *testing.T) {
	tests := []struct {
		description            string
		embeds                 []string
		schemaPath             string
		packageName            string
		oneOfType              string
		descriptionAsStructTag bool
		noNestedStruct         bool
		renameFieldMap         map[string]string
		wantFilePath           string
		wantWriteError         bool
	}{
		{
			description:            "Simple schema - no nest",
			schemaPath:             "struct_test_data/test_schema.json",
			packageName:            "nonest",
			oneOfType:              "simple",
			descriptionAsStructTag: true,
			noNestedStruct:         true,
			wantFilePath:           "struct_test_data/nonest/simple.go",
		},
		{
			description:    "Complex schema - no nest",
			embeds:         []string{"Simple"},
			schemaPath:     "struct_test_data/test_schema.json",
			packageName:    "nonest",
			noNestedStruct: true,
			oneOfType:      "complex",
			wantFilePath:   "struct_test_data/nonest/complex.go",
		},
		{
			description:            "Simple schema",
			schemaPath:             "struct_test_data/test_schema.json",
			packageName:            "test_data",
			oneOfType:              "simple",
			descriptionAsStructTag: true,
			wantFilePath:           "struct_test_data/simple.go",
		},
		{
			description: "Simple schema with field rename",
			schemaPath:  "struct_test_data/test_schema.json",
			packageName: "test_data",
			oneOfType:   "simple",
			renameFieldMap: map[string]string{
				"type":  "typeRenamed",
				"dates": "times",
			},
			wantFilePath: "struct_test_data/simple.go.out-rename-fields",
		},
		{
			description:            "valid schema with invalid go field names should fail",
			schemaPath:             "struct_test_data/needs_field_rename.json",
			packageName:            "test_data",
			oneOfType:              "rename",
			descriptionAsStructTag: true,
			wantWriteError:         true,
		},
		{
			description:            "valid schema with invalid go field names, renamed to work",
			schemaPath:             "struct_test_data/needs_field_rename.json",
			packageName:            "test_data",
			oneOfType:              "rename",
			descriptionAsStructTag: true,
			renameFieldMap: map[string]string{
				"1_1":  "OneToOne",
				"3_4":  "ThreeToFour",
				"4_3":  "FourToThree",
				"16_9": "SixteenToNine",
				"9_16": "NineToSixteen",
			},
			wantFilePath: "struct_test_data/needs_field_rename.go.out",
		},
		{
			description:  "Complex schema",
			embeds:       []string{"Simple"},
			schemaPath:   "struct_test_data/test_schema.json",
			packageName:  "test_data",
			oneOfType:    "complex",
			wantFilePath: "struct_test_data/complex.go",
		},
		{
			description:            "nested array structs schema - no nest",
			schemaPath:             "struct_test_data/nested.json",
			packageName:            "nonest",
			oneOfType:              "nested",
			descriptionAsStructTag: false,
			noNestedStruct:         true,
			wantFilePath:           "struct_test_data/nonest/nested.go",
		},
		{
			description:  "nested array structs schema",
			schemaPath:   "struct_test_data/nested.json",
			packageName:  "test_data",
			oneOfType:    "nested",
			wantFilePath: "struct_test_data/nested.go",
		},
	}

	for _, test := range tests {
		schema, err := jsonschema.SchemaFromFile(test.schemaPath, test.oneOfType)
		if err != nil {
			t.Fatalf("Test %q - SchemaFromFile failed: %v", test.description, err)
		}
		bArgs := BuildArgs{
			DescriptionAsStructTag: test.descriptionAsStructTag,
			FieldNameMap:           test.renameFieldMap,
			NoNestedStructs:        test.noNestedStruct,
		}
		g, err := newGeneratedGoFile(schema, test.oneOfType, test.packageName, test.embeds, bArgs)
		if err != nil {
			t.Fatalf("Test %q - failed: %v", test.description, err)
		}

		buf := &bytes.Buffer{}
		err = g.write(buf)
		switch {
		case !test.wantWriteError && err != nil:
			t.Fatalf("Test %q - failed write: %v", test.description, err)
		case test.wantWriteError && err == nil:
			t.Fatalf("Test %q - expected failure but succeeded to write", test.description)
		case test.wantWriteError:
			continue
		default:
			// Pass.
		}
		got := buf.Bytes()

		want, err := os.ReadFile(test.wantFilePath)
		if err != nil {
			t.Fatalf("Test %q - failed to read result file: %v", test.description, err)
		}

		assert.Equal(t, string(want), string(got), test.description)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Test %q - got\n%s\nwant\n%s", test.description, got, want)
		}
	}
}

func TestGoType(t *testing.T) {
	tests := []struct {
		description string
		jsonType    string
		array       bool
		required    bool
		pointers    bool
		fields      extractedFields
		want        string
	}{
		{
			description: "JSON boolean",
			jsonType:    "boolean",
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "bool",
		},
		{
			description: "JSON boolean",
			jsonType:    "boolean",
			array:       true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]bool",
		},
		{
			description: "JSON integer",
			jsonType:    "integer",
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "int64",
		},
		{
			description: "JSON integer",
			jsonType:    "integer",
			array:       true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]int64",
		},
		{
			description: "JSON number",
			jsonType:    "number",
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "float64",
		},
		{
			description: "JSON number",
			jsonType:    "number",
			array:       true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]float64",
		},
		{
			description: "JSON string",
			jsonType:    "string",
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "string",
		},
		{
			description: "JSON string",
			jsonType:    "string",
			array:       true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]string",
		},
		{
			description: "JSON object",
			jsonType:    "object",
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "struct",
		},
		{
			description: "JSON object",
			jsonType:    "object",
			array:       true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]struct",
		},
		{
			description: "JSON string date-time",
			jsonType:    "date-time",
			array:       false,
			required:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "time.Time",
		},
		{
			description: "JSON string date-time array",
			jsonType:    "date-time",
			array:       true,
			required:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]time.Time",
		},
		{
			description: "JSON string date-time, omitempty",
			jsonType:    "date-time",
			array:       false,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "time.Time",
		},
		{
			description: "JSON string date-time array, omitempty",
			jsonType:    "date-time",
			array:       true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]time.Time",
		},
		{
			description: "JSON string date-time, omitempty, pointers",
			jsonType:    "date-time",
			array:       false,
			pointers:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "*time.Time",
		},
		{
			description: "JSON string date-time array, omitempty, pointers",
			jsonType:    "date-time",
			array:       true,
			pointers:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]*time.Time",
		},
		{
			description: "JSON string date",
			jsonType:    "date",
			array:       false,
			required:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "generate.Date",
		},
		{
			description: "JSON string date array",
			jsonType:    "date",
			array:       true,
			required:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]generate.Date",
		},
		{
			description: "JSON string date, omitempty, pointers",
			jsonType:    "date",
			array:       false,
			pointers:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "*generate.Date",
		},
		{
			description: "JSON string date array, omitempty, pointers",
			jsonType:    "date",
			array:       true,
			pointers:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]*generate.Date",
		},
		{
			description: "JSON string duration",
			jsonType:    "duration",
			array:       false,
			required:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "generate.Duration",
		},
		{
			description: "JSON string duration array",
			jsonType:    "duration",
			array:       true,
			required:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]generate.Duration",
		},
		{
			description: "JSON string duration, omitempty, pointers",
			jsonType:    "duration",
			array:       false,
			pointers:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "*generate.Duration",
		},
		{
			description: "JSON string duration array, omitempty, pointers",
			jsonType:    "duration",
			array:       true,
			pointers:    true,
			fields: extractedFields{
				"string": {
					jsonType: "string",
				},
			},
			want: "[]*generate.Duration",
		},
	}

	for _, test := range tests {
		ef := extractedField{
			array:    test.array,
			jsonType: test.jsonType,
			fields:   test.fields,
		}
		emptyMap := make(map[string]*generatedStruct)
		got := ef.goType(test.required, test.pointers, emptyMap)
		if got != test.want {
			t.Errorf("Test %q - got %q, want %q", test.description, got, test.want)
		}
	}
}

func TestRefStructName(t *testing.T) {
	tests := []struct {
		rootName string
		fromRef  string
		nameMap  map[string]string
		want     string
	}{
		{
			rootName: "Asset",
			fromRef:  "#/definitions/channel",
			want:     "AssetChannel",
		},
		{
			rootName: "Asset",
			fromRef:  "#/properties/tags",
			want:     "AssetTags",
		},
		{
			rootName: "Asset",
			fromRef:  "./common.json#/definitions/channel",
			want:     "AssetChannel",
		},
		{
			rootName: "Asset",
			fromRef:  "./channel.json",
			want:     "AssetChannel",
		},
		{
			rootName: "Asset",
			fromRef:  "./types/ballot.json",
			want:     "AssetBallot",
		},
		{
			rootName: "Asset",
			fromRef:  "#/$defs/salary",
			want:     "AssetSalary",
		},
		{
			rootName: "Asset",
			fromRef:  "../shared/definitions.json#/definitions/sideOdds",
			want:     "AssetSideOdds",
		},
		{
			rootName: "Asset",
			fromRef:  "#/definitions/channel",
			nameMap:  map[string]string{"channel": "SharedChannel"},
			want:     "SharedChannel",
		},
	}

	for _, test := range tests {
		got := refStructName(test.rootName, test.fromRef, test.nameMap)
		if got != test.want {
			t.Errorf("refStructName(%q, %q) = %q, want %q", test.rootName, test.fromRef, got, test.want)
		}
	}
}

func TestSharedRefStructs(t *testing.T) {
	schemaJSON := `{
  "$schema": "http://json-schema.org/draft-04/schema#",
  "type": "object",
  "definitions": {
    "channel": {
      "type": "object",
      "properties": {
        "visible": { "type": "boolean" },
        "status": { "type": "string" },
        "meta": {
          "type": "object",
          "properties": {
            "source": { "type": "string" }
          }
        }
      }
    },
    "singleUse": {
      "type": "object",
      "properties": {
        "value": { "type": "string" }
      }
    }
  },
  "properties": {
    "channels": {
      "type": "object",
      "properties": {
        "ios": {
          "$ref": "#/definitions/channel",
          "description": "Channel info for iOS"
        },
        "android": {
          "$ref": "#/definitions/channel",
          "description": "Channel info for Android"
        }
      }
    },
    "channelList": {
      "type": "array",
      "items": {
        "$ref": "#/definitions/channel"
      }
    },
    "tags": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "id": { "type": "string" }
        }
      }
    },
    "otherTags": {
      "type": "array",
      "$ref": "#/properties/tags"
    },
    "onlyOnce": {
      "$ref": "#/definitions/singleUse"
    }
  }
}`
	dir := t.TempDir()
	schemaPath := filepath.Join(dir, "asset.json")
	if err := os.WriteFile(schemaPath, []byte(schemaJSON), 0o600); err != nil {
		t.Fatalf("failed writing temp schema: %v", err)
	}

	schema, err := jsonschema.SchemaFromFile(schemaPath, "")
	if err != nil {
		t.Fatalf("SchemaFromFile failed: %v", err)
	}

	gof, err := newGeneratedGoFile(schema, "Asset", "asset", nil, BuildArgs{
		NoNestedStructs: true,
	})
	if err != nil {
		t.Fatalf("newGeneratedGoFile failed: %v", err)
	}

	var buf bytes.Buffer
	if err := gof.write(&buf); err != nil {
		t.Fatalf("gof.write failed: %v", err)
	}
	got := buf.String()

	// Shared struct AssetChannel is generated once and reused for ios, android, and channelList.
	assert.Contains(t, got, "type AssetChannel struct {")
	assert.Contains(t, got, "type AssetChannelMeta struct {")
	assert.Contains(t, got, "Android AssetChannel `json:\"android,omitzero\"`")
	assert.Contains(t, got, "Ios AssetChannel `json:\"ios,omitzero\"`")
	assert.Contains(t, got, "ChannelList []AssetChannel   `json:\"channelList,omitempty\"`")
	// Distinct field descriptions are preserved.
	assert.Contains(t, got, "// Channel info for Android")
	assert.Contains(t, got, "// Channel info for iOS")
	// Duplicate per-field channel structs are NOT generated.
	assert.NotContains(t, got, "AssetChannelsAndroid")
	assert.NotContains(t, got, "AssetChannelsIos")
	assert.NotContains(t, got, "AssetChannelList")
	// Single-use $ref keeps its path-based name for backward compatibility.
	assert.Contains(t, got, "type AssetOnlyOnce struct {")
	assert.NotContains(t, got, "AssetSingleUse")
	assert.Contains(t, got, "OtherTags   []AssetOtherTags `json:\"otherTags,omitempty\"`")
}
