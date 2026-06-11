package identifier

func registerDemandIdentifiers(r *Registry) {
	// 正向有功最大需量
	r.Register(Identifier{Code: "01010000", Name: "正向有功总最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向有功总最大需量"})
	r.Register(Identifier{Code: "01010100", Name: "正向有功尖时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向有功尖时段最大需量"})
	r.Register(Identifier{Code: "01010200", Name: "正向有功峰时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向有功峰时段最大需量"})
	r.Register(Identifier{Code: "01010300", Name: "正向有功平时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向有功平时段最大需量"})
	r.Register(Identifier{Code: "01010400", Name: "正向有功谷时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向有功谷时段最大需量"})

	// 正向有功最大需量发生时间
	r.Register(Identifier{Code: "01010001", Name: "正向有功总最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "正向有功总最大需量发生时间"})
	r.Register(Identifier{Code: "01010101", Name: "正向有功尖时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "正向有功尖时段最大需量发生时间"})
	r.Register(Identifier{Code: "01010201", Name: "正向有功峰时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "正向有功峰时段最大需量发生时间"})
	r.Register(Identifier{Code: "01010301", Name: "正向有功平时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "正向有功平时段最大需量发生时间"})
	r.Register(Identifier{Code: "01010401", Name: "正向有功谷时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "正向有功谷时段最大需量发生时间"})

	// 反向有功最大需量
	r.Register(Identifier{Code: "01020000", Name: "反向有功总最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向有功总最大需量"})
	r.Register(Identifier{Code: "01020100", Name: "反向有功尖时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向有功尖时段最大需量"})
	r.Register(Identifier{Code: "01020200", Name: "反向有功峰时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向有功峰时段最大需量"})
	r.Register(Identifier{Code: "01020300", Name: "反向有功平时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向有功平时段最大需量"})
	r.Register(Identifier{Code: "01020400", Name: "反向有功谷时段最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向有功谷时段最大需量"})

	// 反向有功最大需量发生时间
	r.Register(Identifier{Code: "01020001", Name: "反向有功总最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "反向有功总最大需量发生时间"})
	r.Register(Identifier{Code: "01020101", Name: "反向有功尖时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "反向有功尖时段最大需量发生时间"})
	r.Register(Identifier{Code: "01020201", Name: "反向有功峰时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "反向有功峰时段最大需量发生时间"})
	r.Register(Identifier{Code: "01020301", Name: "反向有功平时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "反向有功平时段最大需量发生时间"})
	r.Register(Identifier{Code: "01020401", Name: "反向有功谷时段最大需量发生时间", Category: CategoryDemand, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeTime, Description: "反向有功谷时段最大需量发生时间"})

	// 组合有功最大需量
	r.Register(Identifier{Code: "01030000", Name: "组合有功1总最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "组合有功1总最大需量"})
	r.Register(Identifier{Code: "01040000", Name: "组合有功2总最大需量", Category: CategoryDemand, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "组合有功2总最大需量"})

	// 正向无功最大需量
	r.Register(Identifier{Code: "01050000", Name: "正向无功总最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向无功总最大需量"})
	r.Register(Identifier{Code: "01050100", Name: "正向无功尖时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向无功尖时段最大需量"})
	r.Register(Identifier{Code: "01050200", Name: "正向无功峰时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向无功峰时段最大需量"})
	r.Register(Identifier{Code: "01050300", Name: "正向无功平时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向无功平时段最大需量"})
	r.Register(Identifier{Code: "01050400", Name: "正向无功谷时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "正向无功谷时段最大需量"})

	// 反向无功最大需量
	r.Register(Identifier{Code: "01060000", Name: "反向无功总最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向无功总最大需量"})
	r.Register(Identifier{Code: "01060100", Name: "反向无功尖时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向无功尖时段最大需量"})
	r.Register(Identifier{Code: "01060200", Name: "反向无功峰时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向无功峰时段最大需量"})
	r.Register(Identifier{Code: "01060300", Name: "反向无功平时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向无功平时段最大需量"})
	r.Register(Identifier{Code: "01060400", Name: "反向无功谷时段最大需量", Category: CategoryDemand, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "反向无功谷时段最大需量"})
}
