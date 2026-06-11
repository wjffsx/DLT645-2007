package identifier

func registerVariableIdentifiers(r *Registry) {
	// 电压
	r.Register(Identifier{Code: "02010100", Name: "A相电压", Category: CategoryVariable, Unit: "V", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "A相电压"})
	r.Register(Identifier{Code: "02010200", Name: "B相电压", Category: CategoryVariable, Unit: "V", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "B相电压"})
	r.Register(Identifier{Code: "02010300", Name: "C相电压", Category: CategoryVariable, Unit: "V", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "C相电压"})
	r.Register(Identifier{Code: "02010400", Name: "零序电压", Category: CategoryVariable, Unit: "V", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "零序电压"})

	// 电流
	r.Register(Identifier{Code: "02020100", Name: "A相电流", Category: CategoryVariable, Unit: "A", Decimals: 3, Bytes: 3, DataType: DataTypeBCD, Description: "A相电流"})
	r.Register(Identifier{Code: "02020200", Name: "B相电流", Category: CategoryVariable, Unit: "A", Decimals: 3, Bytes: 3, DataType: DataTypeBCD, Description: "B相电流"})
	r.Register(Identifier{Code: "02020300", Name: "C相电流", Category: CategoryVariable, Unit: "A", Decimals: 3, Bytes: 3, DataType: DataTypeBCD, Description: "C相电流"})
	r.Register(Identifier{Code: "02020400", Name: "零序电流", Category: CategoryVariable, Unit: "A", Decimals: 3, Bytes: 3, DataType: DataTypeBCD, Description: "零序电流"})

	// 有功功率
	r.Register(Identifier{Code: "02030000", Name: "瞬时有功总功率", Category: CategoryVariable, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "瞬时有功总功率"})
	r.Register(Identifier{Code: "02030100", Name: "A相有功功率", Category: CategoryVariable, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "A相有功功率"})
	r.Register(Identifier{Code: "02030200", Name: "B相有功功率", Category: CategoryVariable, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "B相有功功率"})
	r.Register(Identifier{Code: "02030300", Name: "C相有功功率", Category: CategoryVariable, Unit: "kW", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "C相有功功率"})

	// 无功功率
	r.Register(Identifier{Code: "02040000", Name: "瞬时无功总功率", Category: CategoryVariable, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "瞬时无功总功率"})
	r.Register(Identifier{Code: "02040100", Name: "A相无功功率", Category: CategoryVariable, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "A相无功功率"})
	r.Register(Identifier{Code: "02040200", Name: "B相无功功率", Category: CategoryVariable, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "B相无功功率"})
	r.Register(Identifier{Code: "02040300", Name: "C相无功功率", Category: CategoryVariable, Unit: "kvar", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "C相无功功率"})

	// 频率
	r.Register(Identifier{Code: "02050000", Name: "电网频率", Category: CategoryVariable, Unit: "Hz", Decimals: 2, Bytes: 2, DataType: DataTypeBCD, Description: "电网频率"})

	// 功率因数
	r.Register(Identifier{Code: "02060000", Name: "总功率因数", Category: CategoryVariable, Unit: "", Decimals: 4, Bytes: 2, DataType: DataTypeBCD, Description: "总功率因数"})
	r.Register(Identifier{Code: "02060100", Name: "A相功率因数", Category: CategoryVariable, Unit: "", Decimals: 4, Bytes: 2, DataType: DataTypeBCD, Description: "A相功率因数"})
	r.Register(Identifier{Code: "02060200", Name: "B相功率因数", Category: CategoryVariable, Unit: "", Decimals: 4, Bytes: 2, DataType: DataTypeBCD, Description: "B相功率因数"})
	r.Register(Identifier{Code: "02060300", Name: "C相功率因数", Category: CategoryVariable, Unit: "", Decimals: 4, Bytes: 2, DataType: DataTypeBCD, Description: "C相功率因数"})

	// 相角
	r.Register(Identifier{Code: "02070100", Name: "A相电压相角", Category: CategoryVariable, Unit: "°", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "A相电压相角"})
	r.Register(Identifier{Code: "02070200", Name: "B相电压相角", Category: CategoryVariable, Unit: "°", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "B相电压相角"})
	r.Register(Identifier{Code: "02070300", Name: "C相电压相角", Category: CategoryVariable, Unit: "°", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "C相电压相角"})
	r.Register(Identifier{Code: "02070400", Name: "A相电流相角", Category: CategoryVariable, Unit: "°", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "A相电流相角"})
	r.Register(Identifier{Code: "02070500", Name: "B相电流相角", Category: CategoryVariable, Unit: "°", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "B相电流相角"})
	r.Register(Identifier{Code: "02070600", Name: "C相电流相角", Category: CategoryVariable, Unit: "°", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "C相电流相角"})

	// 视在功率
	r.Register(Identifier{Code: "02080000", Name: "总视在功率", Category: CategoryVariable, Unit: "kVA", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "总视在功率"})
	r.Register(Identifier{Code: "02080100", Name: "A相视在功率", Category: CategoryVariable, Unit: "kVA", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "A相视在功率"})
	r.Register(Identifier{Code: "02080200", Name: "B相视在功率", Category: CategoryVariable, Unit: "kVA", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "B相视在功率"})
	r.Register(Identifier{Code: "02080300", Name: "C相视在功率", Category: CategoryVariable, Unit: "kVA", Decimals: 4, Bytes: 3, DataType: DataTypeBCD, Description: "C相视在功率"})

	// 运行状态字
	r.Register(Identifier{Code: "02800001", Name: "电表运行状态字1", Category: CategoryVariable, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeEnum, Description: "电表运行状态字1"})
	r.Register(Identifier{Code: "02800002", Name: "电表运行状态字2", Category: CategoryVariable, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeEnum, Description: "电表运行状态字2"})
	r.Register(Identifier{Code: "02800003", Name: "电网运行状态字", Category: CategoryVariable, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeEnum, Description: "电网运行状态字"})
}
