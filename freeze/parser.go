package freeze

import "github.com/wjffsx/DLT645-2007/encoding"

var freezeDISuffixes = []struct {
	suffix string
	target func(*Data) *float64
}{
	{"00000", func(d *Data) *float64 { return &d.ActiveEnergyForward }},
	{"00100", func(d *Data) *float64 { return &d.ActiveEnergyT1 }},
	{"00200", func(d *Data) *float64 { return &d.ActiveEnergyT2 }},
	{"00300", func(d *Data) *float64 { return &d.ActiveEnergyT3 }},
	{"00400", func(d *Data) *float64 { return &d.ActiveEnergyT4 }},
	{"10000", func(d *Data) *float64 { return &d.ActiveEnergyReverse }},
	{"40000", func(d *Data) *float64 { return &d.ReactiveEnergyForward }},
	{"50000", func(d *Data) *float64 { return &d.ReactiveEnergyReverse }},
}

var freezeDIPrefixes = []string{"001", "005"}

func ParseFreezeDataWithDate(data map[string][]byte, date string) *Data {
	result := &Data{Date: date}

	for _, prefix := range freezeDIPrefixes {
		for _, field := range freezeDISuffixes {
			key := prefix + field.suffix
			if raw, ok := data[key]; ok && len(raw) >= 4 {
				*field.target(result) = encoding.ParseValue(raw[:4], 2)
			}
		}
	}

	return result
}
