package identifier

func registerEnergyIdentifiers(r *Registry) {
	// 正向有功电能
	r.Register(Identifier{Code: "00010000", Name: "正向有功总电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向有功总电能"})
	r.Register(Identifier{Code: "00010100", Name: "正向有功尖时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向有功尖时段电能"})
	r.Register(Identifier{Code: "00010200", Name: "正向有功峰时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向有功峰时段电能"})
	r.Register(Identifier{Code: "00010300", Name: "正向有功平时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向有功平时段电能"})
	r.Register(Identifier{Code: "00010400", Name: "正向有功谷时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向有功谷时段电能"})

	// 反向有功电能
	r.Register(Identifier{Code: "00020000", Name: "反向有功总电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向有功总电能"})
	r.Register(Identifier{Code: "00020100", Name: "反向有功尖时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向有功尖时段电能"})
	r.Register(Identifier{Code: "00020200", Name: "反向有功峰时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向有功峰时段电能"})
	r.Register(Identifier{Code: "00020300", Name: "反向有功平时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向有功平时段电能"})
	r.Register(Identifier{Code: "00020400", Name: "反向有功谷时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向有功谷时段电能"})

	// 组合有功电能
	r.Register(Identifier{Code: "00030000", Name: "组合有功总电能1", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功总电能1"})
	r.Register(Identifier{Code: "00030100", Name: "组合有功1尖时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功1尖时段电能"})
	r.Register(Identifier{Code: "00030200", Name: "组合有功1峰时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功1峰时段电能"})
	r.Register(Identifier{Code: "00030300", Name: "组合有功1平时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功1平时段电能"})
	r.Register(Identifier{Code: "00030400", Name: "组合有功1谷时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功1谷时段电能"})

	r.Register(Identifier{Code: "00040000", Name: "组合有功总电能2", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功总电能2"})
	r.Register(Identifier{Code: "00040100", Name: "组合有功2尖时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功2尖时段电能"})
	r.Register(Identifier{Code: "00040200", Name: "组合有功2峰时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功2峰时段电能"})
	r.Register(Identifier{Code: "00040300", Name: "组合有功2平时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功2平时段电能"})
	r.Register(Identifier{Code: "00040400", Name: "组合有功2谷时段电能", Category: CategoryEnergy, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合有功2谷时段电能"})

	// 正向无功电能
	r.Register(Identifier{Code: "00050000", Name: "正向无功总电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向无功总电能"})
	r.Register(Identifier{Code: "00050100", Name: "正向无功尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向无功尖时段电能"})
	r.Register(Identifier{Code: "00050200", Name: "正向无功峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向无功峰时段电能"})
	r.Register(Identifier{Code: "00050300", Name: "正向无功平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向无功平时段电能"})
	r.Register(Identifier{Code: "00050400", Name: "正向无功谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "正向无功谷时段电能"})

	// 反向无功电能
	r.Register(Identifier{Code: "00060000", Name: "反向无功总电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向无功总电能"})
	r.Register(Identifier{Code: "00060100", Name: "反向无功尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向无功尖时段电能"})
	r.Register(Identifier{Code: "00060200", Name: "反向无功峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向无功峰时段电能"})
	r.Register(Identifier{Code: "00060300", Name: "反向无功平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向无功平时段电能"})
	r.Register(Identifier{Code: "00060400", Name: "反向无功谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "反向无功谷时段电能"})

	// 组合无功电能
	r.Register(Identifier{Code: "00070000", Name: "组合无功总电能1", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功总电能1"})
	r.Register(Identifier{Code: "00070100", Name: "组合无功1尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功1尖时段电能"})
	r.Register(Identifier{Code: "00070200", Name: "组合无功1峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功1峰时段电能"})
	r.Register(Identifier{Code: "00070300", Name: "组合无功1平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功1平时段电能"})
	r.Register(Identifier{Code: "00070400", Name: "组合无功1谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功1谷时段电能"})

	r.Register(Identifier{Code: "00080000", Name: "组合无功总电能2", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功总电能2"})
	r.Register(Identifier{Code: "00080100", Name: "组合无功2尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功2尖时段电能"})
	r.Register(Identifier{Code: "00080200", Name: "组合无功2峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功2峰时段电能"})
	r.Register(Identifier{Code: "00080300", Name: "组合无功2平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功2平时段电能"})
	r.Register(Identifier{Code: "00080400", Name: "组合无功2谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "组合无功2谷时段电能"})

	// 第一象限无功电能
	r.Register(Identifier{Code: "00090000", Name: "第一象限无功总电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第一象限无功总电能"})
	r.Register(Identifier{Code: "00090100", Name: "第一象限无功尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第一象限无功尖时段电能"})
	r.Register(Identifier{Code: "00090200", Name: "第一象限无功峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第一象限无功峰时段电能"})
	r.Register(Identifier{Code: "00090300", Name: "第一象限无功平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第一象限无功平时段电能"})
	r.Register(Identifier{Code: "00090400", Name: "第一象限无功谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第一象限无功谷时段电能"})

	// 第二象限无功电能
	r.Register(Identifier{Code: "000A0000", Name: "第二象限无功总电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第二象限无功总电能"})
	r.Register(Identifier{Code: "000A0100", Name: "第二象限无功尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第二象限无功尖时段电能"})
	r.Register(Identifier{Code: "000A0200", Name: "第二象限无功峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第二象限无功峰时段电能"})
	r.Register(Identifier{Code: "000A0300", Name: "第二象限无功平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第二象限无功平时段电能"})
	r.Register(Identifier{Code: "000A0400", Name: "第二象限无功谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第二象限无功谷时段电能"})

	// 第三象限无功电能
	r.Register(Identifier{Code: "000B0000", Name: "第三象限无功总电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第三象限无功总电能"})
	r.Register(Identifier{Code: "000B0100", Name: "第三象限无功尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第三象限无功尖时段电能"})
	r.Register(Identifier{Code: "000B0200", Name: "第三象限无功峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第三象限无功峰时段电能"})
	r.Register(Identifier{Code: "000B0300", Name: "第三象限无功平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第三象限无功平时段电能"})
	r.Register(Identifier{Code: "000B0400", Name: "第三象限无功谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第三象限无功谷时段电能"})

	// 第四象限无功电能
	r.Register(Identifier{Code: "000C0000", Name: "第四象限无功总电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第四象限无功总电能"})
	r.Register(Identifier{Code: "000C0100", Name: "第四象限无功尖时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第四象限无功尖时段电能"})
	r.Register(Identifier{Code: "000C0200", Name: "第四象限无功峰时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第四象限无功峰时段电能"})
	r.Register(Identifier{Code: "000C0300", Name: "第四象限无功平时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第四象限无功平时段电能"})
	r.Register(Identifier{Code: "000C0400", Name: "第四象限无功谷时段电能", Category: CategoryEnergy, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "第四象限无功谷时段电能"})
}
