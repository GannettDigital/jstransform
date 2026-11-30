package generate

import (
	"go/ast"
	"go/parser"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBuildAvroHelperFunctions(t *testing.T) {
	tests := []struct {
		description string
		name        string
		filename    string
		importPath  string
		wantPath    string
	}{
		{
			description: "simple avro file",
			name:        "Simple",
			filename:    "simple.go",
			wantPath:    "simple_avro.go",
		},
		{
			description: "simple avro file with named nested structs",
			name:        "Simple",
			filename:    "nonest/simple.go",
			importPath:  "github.com/GannettDigital/jstransform/generate/avro_test_data/nonest",
			wantPath:    "nonest/simple_avro.go",
		},
		{
			description: "fields with repeated field names",
			name:        "Repeats",
			filename:    "repeats.go",
			wantPath:    "repeats_avro.go",
		},
		{
			description: "complex avro file",
			name:        "Complex",
			filename:    "complex.go",
			wantPath:    "complex_avro.go",
		},
		{
			description: "complex avro file with named nested structs",
			name:        "Complex",
			filename:    "nonest/complex.go",
			importPath:  "github.com/GannettDigital/jstransform/generate/avro_test_data/nonest",
			wantPath:    "nonest/complex_avro.go",
		},
		{
			description: "variations on Arrays",
			name:        "Arrays",
			filename:    "arrays.go",
			wantPath:    "arrays_avro.go",
		},
		{
			description: "nested array structs",
			name:        "Nested",
			filename:    "nested.go",
			wantPath:    "nested_avro.go",
		},
		{
			description: "nested array structs with named nested structs",
			name:        "Nested",
			filename:    "nonest/nested.go",
			importPath:  "github.com/GannettDigital/jstransform/generate/avro_test_data/nonest",
			wantPath:    "nonest/nested_avro.go",
		},
		{
			description: "variations on Times",
			name:        "Times",
			filename:    "times.go",
			wantPath:    "times_avro.go",
		},
	}

	testPath := "./avro_test_data"
	defaultImportPath := "github.com/GannettDigital/jstransform/generate/avro_test_data"
	for _, test := range tests {
		testImportPath := defaultImportPath
		if test.importPath != "" {
			testImportPath = test.importPath
		}
		if err := buildAvroHelperFunctions(test.name, filepath.Join(testPath, test.filename), testImportPath); err != nil {
			t.Errorf("Test %q - failed: %v", test.description, err)
		}

		git := exec.CommandContext(t.Context(), "git", "diff", "--quiet", test.wantPath) //nolint:gosec // G204: Subprocess launched with a potential tainted input or cmd arguments (gosec)
		git.Dir = testPath
		if err := git.Run(); err != nil {
			t.Errorf("Test %q - failed git diff of generated file: %v", test.description, err)
		}
	}
}

func TestStructToFilename(t *testing.T) {
	tests := []struct {
		description string
		structName  string
		wantPath    string
	}{
		{
			description: "Simple",
			structName:  "Simple",
			wantPath:    "simple.go",
		},
		{
			description: "CamelCase",
			structName:  "CamelCase",
			wantPath:    "camelCase.go",
		},
		{
			description: "Snake_Case",
			structName:  "Snake_Case",
			wantPath:    "snake_Case.go",
		},
	}

	for _, test := range tests {
		if got := structToFilename(test.structName); got != test.wantPath {
			t.Errorf("Test %q - got unexpected path %q", test.description, got)
		}
	}
}

func TestAvroDateHelpers(t *testing.T) {
	dEpoch := NewDate(1970, time.January, 1)
	dNext := NewDate(1970, time.January, 2)
	dPre := NewDate(1969, time.December, 31)
	dZero := Date{}

	if got := AvroDate(dEpoch); got != 0 {
		t.Errorf("AvroDate(epoch) = %d, want 0", got)
	}
	if got := AvroDate(dNext); got != 1 {
		t.Errorf("AvroDate(1970-01-02) = %d, want 1", got)
	}
	if got := AvroDate(dPre); got != -1 {
		t.Errorf("AvroDate(1969-12-31) = %d, want -1", got)
	}
	dPreNonMidnight := Date{Time: time.Date(1969, time.December, 31, 12, 0, 0, 0, time.UTC)}
	if got := AvroDate(dPreNonMidnight); got != -1 {
		t.Errorf("AvroDate(1969-12-31 12:00:00) = %d, want -1", got)
	}
	if got := AvroDate(dZero); got != 0 {
		t.Errorf("AvroDate(zero) = %d, want 0", got)
	}

	if got := AvroOptionalDate(nil); got != 0 {
		t.Errorf("AvroOptionalDate(nil) = %d, want 0", got)
	}
	if got := AvroOptionalDate(&dNext); got != 1 {
		t.Errorf("AvroOptionalDate(&1970-01-02) = %d, want 1", got)
	}

	gotSlice := AvroDateSlice([]Date{dPre, dEpoch, dNext})
	wantSlice := []int32{-1, 0, 1}
	if !reflect.DeepEqual(gotSlice, wantSlice) {
		t.Errorf("AvroDateSlice = %v, want %v", gotSlice, wantSlice)
	}

	gotOptSlice := AvroOptionalDateSlice([]*Date{nil, &dNext, nil})
	wantOptSlice := []int32{1}
	if !reflect.DeepEqual(gotOptSlice, wantOptSlice) {
		t.Errorf("AvroOptionalDateSlice = %v, want %v", gotOptSlice, wantOptSlice)
	}
	if got := AvroOptionalDateSlice([]*Date{nil}); got != nil {
		t.Errorf("AvroOptionalDateSlice([nil]) = %v, want nil", got)
	}
}

func TestGenerateFieldValueInt32AndDate(t *testing.T) {
	fm, err := newAvroFieldMapper("Example", "example.go")
	if err != nil {
		t.Fatalf("newAvroFieldMapper failed: %v", err)
	}

	parseExpr := func(typeSrc string) ast.Expr {
		expr, err := parser.ParseExpr(typeSrc)
		if err != nil {
			t.Fatalf("ParseExpr(%q) failed: %v", typeSrc, err)
		}
		return expr
	}

	tests := []struct {
		name        string
		avroType    ast.Expr
		genType     ast.Expr
		wantMapping string
	}{
		{
			name:        "Count",
			avroType:    ast.NewIdent("int32"),
			genType:     ast.NewIdent("int32"),
			wantMapping: "z.Count",
		},
		{
			name:        "Date",
			avroType:    ast.NewIdent("int32"),
			genType:     parseExpr("generate.Date"),
			wantMapping: "generate.AvroDate(z.Date)",
		},
		{
			name:        "OptionalDate",
			avroType:    ast.NewIdent("int32"),
			genType:     parseExpr("*generate.Date"),
			wantMapping: "generate.AvroOptionalDate(z.OptionalDate)",
		},
		{
			name:        "Dates",
			avroType:    &ast.ArrayType{Elt: ast.NewIdent("int32")},
			genType:     parseExpr("[]generate.Date"),
			wantMapping: "generate.AvroDateSlice(z.Dates)",
		},
		{
			name:        "OptionalDates",
			avroType:    &ast.ArrayType{Elt: ast.NewIdent("int32")},
			genType:     parseExpr("[]*generate.Date"),
			wantMapping: "generate.AvroOptionalDateSlice(z.OptionalDates)",
		},
		{
			name:        "NullableDate",
			avroType:    &ast.StarExpr{X: ast.NewIdent("UnionNullInt")},
			genType:     parseExpr("generate.Date"),
			wantMapping: "&example.UnionNullInt{Int: generate.AvroDate(z.NullableDate), UnionType: example.UnionNullIntTypeEnumInt}",
		},
		{
			name:        "NullableInt",
			avroType:    &ast.StarExpr{X: ast.NewIdent("UnionNullInt")},
			genType:     ast.NewIdent("int32"),
			wantMapping: "&example.UnionNullInt{Int: z.NullableInt, UnionType: example.UnionNullIntTypeEnumInt}",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			genField := &ast.Field{
				Names: []*ast.Ident{ast.NewIdent(tc.name)},
				Type:  tc.genType,
			}
			got, err := fm.generateFieldValue(tc.name, "", tc.avroType, genField)
			if err != nil {
				t.Fatalf("generateFieldValue(%q) failed: %v", tc.name, err)
			}
			if got.fieldMapping != tc.wantMapping {
				t.Errorf("got %q, want %q", got.fieldMapping, tc.wantMapping)
			}
		})
	}
}
