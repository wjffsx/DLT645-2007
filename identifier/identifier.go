package identifier

import "strings"

// Category represents the classification of a data identifier.
type Category string

const (
	CategoryEnergy    Category = "energy"
	CategoryDemand    Category = "demand"
	CategoryVariable  Category = "variable"
	CategoryFreeze    Category = "freeze"
	CategoryProfile   Category = "profile"
	CategoryEvent     Category = "event"
	CategoryParameter Category = "parameter"
)

// DataType represents the encoding type of the identifier's data field.
type DataType string

const (
	DataTypeBCD   DataType = "bcd"
	DataTypeUint  DataType = "uint"
	DataTypeInt   DataType = "int"
	DataTypeTime  DataType = "time"
	DataTypeEnum  DataType = "enum"
	DataTypeBytes DataType = "bytes"
)

// Identifier represents a DL/T 645-2007 data identifier entry.
type Identifier struct {
	Code        string   // 8-digit hex string, e.g. "02010100"
	Name        string   // Chinese name
	Category    Category // Category
	Unit        string   // Unit (V, A, kW, kWh, etc.)
	Decimals    int      // Decimal places
	Bytes       int      // Data byte count
	DataType    DataType // Data type
	Description string   // Detailed description
	Writable    bool     // Whether writable
}

// Registry holds a collection of Identifier entries indexed by code.
type Registry struct {
	identifiers map[string]Identifier
}

// NewDefaultRegistry creates a Registry pre-loaded with all standard DL/T 645-2007 identifiers.
// Unlike NewRegistry which returns an empty registry, this function populates the registry
// with all built-in identifier definitions across all seven categories.
func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	registerEnergyIdentifiers(r)
	registerDemandIdentifiers(r)
	registerVariableIdentifiers(r)
	registerFreezeIdentifiers(r)
	registerProfileIdentifiers(r)
	registerEventIdentifiers(r)
	registerParameterIdentifiers(r)
	return r
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		identifiers: make(map[string]Identifier),
	}
}

// Register adds an Identifier to the registry. If an identifier with the same
// code already exists it is overwritten.
func (r *Registry) Register(ident Identifier) {
	r.identifiers[ident.Code] = ident
}

// Get retrieves an Identifier by its 8-digit hex code.
func (r *Registry) Get(code string) (Identifier, bool) {
	ident, ok := r.identifiers[code]
	return ident, ok
}

// ListByCategory returns all identifiers belonging to the given category.
func (r *Registry) ListByCategory(cat Category) []Identifier {
	var result []Identifier
	for _, ident := range r.identifiers {
		if ident.Category == cat {
			result = append(result, ident)
		}
	}
	return result
}

// Search returns identifiers whose Name or Description contains the keyword
// (case-insensitive match).
func (r *Registry) Search(keyword string) []Identifier {
	kw := strings.ToLower(keyword)
	var result []Identifier
	for _, ident := range r.identifiers {
		if strings.Contains(strings.ToLower(ident.Name), kw) ||
			strings.Contains(strings.ToLower(ident.Description), kw) {
			result = append(result, ident)
		}
	}
	return result
}

// All returns all registered identifiers.
func (r *Registry) All() []Identifier {
	result := make([]Identifier, 0, len(r.identifiers))
	for _, ident := range r.identifiers {
		result = append(result, ident)
	}
	return result
}

// Count returns the number of registered identifiers.
func (r *Registry) Count() int {
	return len(r.identifiers)
}
