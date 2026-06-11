package identifier

import (
	"regexp"
	"strings"
	"testing"
)

func TestDefaultRegistryCount(t *testing.T) {
	r := NewDefaultRegistry()
	count := r.Count()
	if count < 100 {
		t.Errorf("DefaultRegistry should have at least 100 identifiers, got %d", count)
	}
}

func TestGetByCode(t *testing.T) {
	r := NewDefaultRegistry()

	tests := []struct {
		code string
		name string
		want bool
	}{
		{"00010000", "正向有功总电能", true},
		{"00020000", "反向有功总电能", true},
		{"02010100", "A相电压", true},
		{"02020100", "A相电流", true},
		{"04000101", "当前日期", true},
		{"FFFFFFFF", "", false},
		{"", "", false},
	}

	for _, tt := range tests {
		ident, ok := r.Get(tt.code)
		if ok != tt.want {
			t.Errorf("Get(%q) ok = %v, want %v", tt.code, ok, tt.want)
			continue
		}
		if ok && ident.Name != tt.name {
			t.Errorf("Get(%q) Name = %q, want %q", tt.code, ident.Name, tt.name)
		}
	}
}

func TestGetByCodeFields(t *testing.T) {
	r := NewDefaultRegistry()

	ident, ok := r.Get("00010000")
	if !ok {
		t.Fatal("expected to find identifier 00010000")
	}
	if ident.Category != CategoryEnergy {
		t.Errorf("Category = %q, want %q", ident.Category, CategoryEnergy)
	}
	if ident.Unit != "kWh" {
		t.Errorf("Unit = %q, want %q", ident.Unit, "kWh")
	}
	if ident.Decimals != 2 {
		t.Errorf("Decimals = %d, want %d", ident.Decimals, 2)
	}
	if ident.Bytes != 4 {
		t.Errorf("Bytes = %d, want %d", ident.Bytes, 4)
	}
	if ident.DataType != DataTypeBCD {
		t.Errorf("DataType = %q, want %q", ident.DataType, DataTypeBCD)
	}
	if ident.Writable {
		t.Errorf("Writable = true, want false")
	}
}

func TestGetByCodeWritable(t *testing.T) {
	r := NewDefaultRegistry()

	ident, ok := r.Get("04000101")
	if !ok {
		t.Fatal("expected to find identifier 04000101")
	}
	if !ident.Writable {
		t.Errorf("Writable = false, want true")
	}
}

func TestListByCategory(t *testing.T) {
	r := NewDefaultRegistry()

	categories := []Category{
		CategoryEnergy,
		CategoryDemand,
		CategoryVariable,
		CategoryFreeze,
		CategoryProfile,
		CategoryEvent,
		CategoryParameter,
	}

	for _, cat := range categories {
		list := r.ListByCategory(cat)
		if len(list) == 0 {
			t.Errorf("ListByCategory(%q) returned empty list", cat)
		}
		for _, ident := range list {
			if ident.Category != cat {
				t.Errorf("ListByCategory(%q) returned identifier with category %q", cat, ident.Category)
			}
		}
	}
}

func TestSearchByKeyword(t *testing.T) {
	r := NewDefaultRegistry()

	results := r.Search("有功总电能")
	if len(results) == 0 {
		t.Error("Search('有功总电能') returned no results")
	}

	for _, ident := range results {
		if !strings.Contains(ident.Name, "有功总电能") && !strings.Contains(ident.Description, "有功总电能") {
			t.Errorf("Search result %q does not match keyword '有功总电能'", ident.Name)
		}
	}
}

func TestSearchByKeywordVoltage(t *testing.T) {
	r := NewDefaultRegistry()

	results := r.Search("电压")
	if len(results) == 0 {
		t.Error("Search('电压') returned no results")
	}
}

func TestAllIdentifiersHaveValidHexCode(t *testing.T) {
	r := NewDefaultRegistry()
	hexPattern := regexp.MustCompile(`^[0-9A-Fa-f]{8}$`)

	all := r.All()
	for _, ident := range all {
		if !hexPattern.MatchString(ident.Code) {
			t.Errorf("Identifier %q has invalid code %q, expected 8-digit hex", ident.Name, ident.Code)
		}
	}
}

func TestAllIdentifiersHaveName(t *testing.T) {
	r := NewDefaultRegistry()
	all := r.All()
	for _, ident := range all {
		if ident.Name == "" {
			t.Errorf("Identifier with code %q has empty Name", ident.Code)
		}
	}
}

func TestAllIdentifiersHaveValidDataType(t *testing.T) {
	r := NewDefaultRegistry()
	validTypes := map[DataType]bool{
		DataTypeBCD:   true,
		DataTypeUint:  true,
		DataTypeInt:   true,
		DataTypeTime:  true,
		DataTypeEnum:  true,
		DataTypeBytes: true,
	}
	all := r.All()
	for _, ident := range all {
		if !validTypes[ident.DataType] {
			t.Errorf("Identifier %q has invalid DataType %q", ident.Name, ident.DataType)
		}
	}
}

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()
	if r.Count() != 0 {
		t.Errorf("NewRegistry should have 0 identifiers, got %d", r.Count())
	}
}

func TestRegisterAndGet(t *testing.T) {
	r := NewRegistry()
	ident := Identifier{
		Code:     "FF000000",
		Name:     "测试标识",
		Category: CategoryEnergy,
		Unit:     "kWh",
		Decimals: 2,
		Bytes:    4,
		DataType: DataTypeBCD,
	}
	r.Register(ident)

	got, ok := r.Get("FF000000")
	if !ok {
		t.Fatal("expected to find registered identifier")
	}
	if got.Name != "测试标识" {
		t.Errorf("Name = %q, want %q", got.Name, "测试标识")
	}
}

func TestAll(t *testing.T) {
	r := NewDefaultRegistry()
	all := r.All()
	if len(all) != r.Count() {
		t.Errorf("All() length %d != Count() %d", len(all), r.Count())
	}
}
