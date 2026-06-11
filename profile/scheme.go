package profile

// Item defines a single data item in a load profile scheme.
type Item struct {
	DI       string
	Name     string
	Bytes    int
	Decimals int
	Unit     string
}

// Scheme defines a load profile recording scheme.
type Scheme struct {
	ID          int
	Name        string
	IntervalMin int
	DataItems   []Item
	RecordBytes int
}

// Scheme1 records active energy only.
var Scheme1 = Scheme{
	ID:          1,
	Name:        "有功电能",
	IntervalMin: 15,
	DataItems: []Item{
		{DI: "00010000", Name: "正向有功电能", Bytes: 4, Decimals: 2, Unit: "kWh"},
	},
	RecordBytes: 6 + 4, // 5 (timestamp MMDDhhmm) + 1 (interval) + 4 (data)
}

// Scheme2 records active and reactive energy.
var Scheme2 = Scheme{
	ID:          2,
	Name:        "有功+无功电能",
	IntervalMin: 15,
	DataItems: []Item{
		{DI: "00010000", Name: "正向有功电能", Bytes: 4, Decimals: 2, Unit: "kWh"},
		{DI: "00050000", Name: "正向无功电能", Bytes: 4, Decimals: 2, Unit: "kvarh"},
	},
	RecordBytes: 6 + 4 + 4, // 6 (header) + 4 + 4
}

// Scheme3 records energy and power.
var Scheme3 = Scheme{
	ID:          3,
	Name:        "电能+功率",
	IntervalMin: 15,
	DataItems: []Item{
		{DI: "00010000", Name: "正向有功电能", Bytes: 4, Decimals: 2, Unit: "kWh"},
		{DI: "00050000", Name: "正向无功电能", Bytes: 4, Decimals: 2, Unit: "kvarh"},
		{DI: "02030000", Name: "有功功率", Bytes: 3, Decimals: 4, Unit: "kW"},
	},
	RecordBytes: 6 + 4 + 4 + 3, // 6 (header) + 4 + 4 + 3
}

// schemes maps scheme ID to Scheme.
var schemes = map[int]*Scheme{
	1: &Scheme1,
	2: &Scheme2,
	3: &Scheme3,
}

// GetScheme returns a scheme by ID.
func GetScheme(id int) (*Scheme, bool) {
	s, ok := schemes[id]
	return s, ok
}
