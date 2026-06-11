package identifier

func registerFreezeIdentifiers(r *Registry) {
	// 日冻结正向有功电能
	r.Register(Identifier{Code: "00100000", Name: "日冻结正向有功总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结正向有功总电能"})
	r.Register(Identifier{Code: "00100100", Name: "日冻结正向有功尖时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结正向有功尖时段电能"})
	r.Register(Identifier{Code: "00100200", Name: "日冻结正向有功峰时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结正向有功峰时段电能"})
	r.Register(Identifier{Code: "00100300", Name: "日冻结正向有功平时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结正向有功平时段电能"})
	r.Register(Identifier{Code: "00100400", Name: "日冻结正向有功谷时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结正向有功谷时段电能"})

	// 日冻结反向有功电能
	r.Register(Identifier{Code: "00110000", Name: "日冻结反向有功总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结反向有功总电能"})
	r.Register(Identifier{Code: "00110100", Name: "日冻结反向有功尖时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结反向有功尖时段电能"})
	r.Register(Identifier{Code: "00110200", Name: "日冻结反向有功峰时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结反向有功峰时段电能"})
	r.Register(Identifier{Code: "00110300", Name: "日冻结反向有功平时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结反向有功平时段电能"})
	r.Register(Identifier{Code: "00110400", Name: "日冻结反向有功谷时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结反向有功谷时段电能"})

	// 日冻结组合有功电能
	r.Register(Identifier{Code: "00120000", Name: "日冻结组合有功1总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结组合有功1总电能"})
	r.Register(Identifier{Code: "00130000", Name: "日冻结组合有功2总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结组合有功2总电能"})

	// 日冻结无功电能
	r.Register(Identifier{Code: "00140000", Name: "日冻结正向无功总电能", Category: CategoryFreeze, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结正向无功总电能"})
	r.Register(Identifier{Code: "00150000", Name: "日冻结反向无功总电能", Category: CategoryFreeze, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "日冻结反向无功总电能"})

	// 月冻结正向有功电能
	r.Register(Identifier{Code: "00500000", Name: "月冻结正向有功总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结正向有功总电能"})
	r.Register(Identifier{Code: "00500100", Name: "月冻结正向有功尖时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结正向有功尖时段电能"})
	r.Register(Identifier{Code: "00500200", Name: "月冻结正向有功峰时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结正向有功峰时段电能"})
	r.Register(Identifier{Code: "00500300", Name: "月冻结正向有功平时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结正向有功平时段电能"})
	r.Register(Identifier{Code: "00500400", Name: "月冻结正向有功谷时段电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结正向有功谷时段电能"})

	// 月冻结反向有功电能
	r.Register(Identifier{Code: "00510000", Name: "月冻结反向有功总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结反向有功总电能"})

	// 月冻结组合有功电能
	r.Register(Identifier{Code: "00520000", Name: "月冻结组合有功1总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结组合有功1总电能"})
	r.Register(Identifier{Code: "00530000", Name: "月冻结组合有功2总电能", Category: CategoryFreeze, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结组合有功2总电能"})

	// 月冻结无功电能
	r.Register(Identifier{Code: "00540000", Name: "月冻结正向无功总电能", Category: CategoryFreeze, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结正向无功总电能"})
	r.Register(Identifier{Code: "00550000", Name: "月冻结反向无功总电能", Category: CategoryFreeze, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结反向无功总电能"})

	// 月冻结组合无功电能
	r.Register(Identifier{Code: "00560000", Name: "月冻结组合无功1总电能", Category: CategoryFreeze, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结组合无功1总电能"})
	r.Register(Identifier{Code: "00570000", Name: "月冻结组合无功2总电能", Category: CategoryFreeze, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "月冻结组合无功2总电能"})
}
