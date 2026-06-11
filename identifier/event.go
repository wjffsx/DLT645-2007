package identifier

func registerEventIdentifiers(r *Registry) {
	// A相过流
	r.Register(Identifier{Code: "03010000", Name: "A相过流总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "A相过流总次数"})
	r.Register(Identifier{Code: "03010001", Name: "A相过流总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "A相过流总累计时间"})
	r.Register(Identifier{Code: "03010002", Name: "A相过流最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "A相过流最近1次发生时间"})
	r.Register(Identifier{Code: "03010003", Name: "A相过流最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "A相过流最近1次结束时间"})

	// 失压
	r.Register(Identifier{Code: "03020000", Name: "失压总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "失压总次数"})
	r.Register(Identifier{Code: "03020001", Name: "失压总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "失压总累计时间"})
	r.Register(Identifier{Code: "03020002", Name: "失压最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "失压最近1次发生时间"})
	r.Register(Identifier{Code: "03020003", Name: "失压最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "失压最近1次结束时间"})

	// 全失压
	r.Register(Identifier{Code: "03030000", Name: "全失压总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "全失压总次数"})
	r.Register(Identifier{Code: "03030001", Name: "全失压总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "全失压总累计时间"})
	r.Register(Identifier{Code: "03030002", Name: "全失压最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "全失压最近1次发生时间"})
	r.Register(Identifier{Code: "03030003", Name: "全失压最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "全失压最近1次结束时间"})

	// 断相
	r.Register(Identifier{Code: "03040000", Name: "断相总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "断相总次数"})
	r.Register(Identifier{Code: "03040001", Name: "断相总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "断相总累计时间"})
	r.Register(Identifier{Code: "03040002", Name: "断相最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "断相最近1次发生时间"})
	r.Register(Identifier{Code: "03040003", Name: "断相最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "断相最近1次结束时间"})

	// 失流
	r.Register(Identifier{Code: "03050000", Name: "失流总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "失流总次数"})
	r.Register(Identifier{Code: "03050001", Name: "失流总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "失流总累计时间"})
	r.Register(Identifier{Code: "03050002", Name: "失流最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "失流最近1次发生时间"})
	r.Register(Identifier{Code: "03050003", Name: "失流最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "失流最近1次结束时间"})

	// 电压逆相序
	r.Register(Identifier{Code: "03060000", Name: "电压逆相序总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "电压逆相序总次数"})
	r.Register(Identifier{Code: "03060001", Name: "电压逆相序总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "电压逆相序总累计时间"})
	r.Register(Identifier{Code: "03060002", Name: "电压逆相序最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "电压逆相序最近1次发生时间"})
	r.Register(Identifier{Code: "03060003", Name: "电压逆相序最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "电压逆相序最近1次结束时间"})

	// 电流逆相序
	r.Register(Identifier{Code: "03070000", Name: "电流逆相序总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "电流逆相序总次数"})
	r.Register(Identifier{Code: "03070001", Name: "电流逆相序总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "电流逆相序总累计时间"})
	r.Register(Identifier{Code: "03070002", Name: "电流逆相序最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "电流逆相序最近1次发生时间"})
	r.Register(Identifier{Code: "03070003", Name: "电流逆相序最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "电流逆相序最近1次结束时间"})

	// 过压
	r.Register(Identifier{Code: "03080000", Name: "过压总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "过压总次数"})
	r.Register(Identifier{Code: "03080001", Name: "过压总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "过压总累计时间"})
	r.Register(Identifier{Code: "03080002", Name: "过压最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "过压最近1次发生时间"})
	r.Register(Identifier{Code: "03080003", Name: "过压最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "过压最近1次结束时间"})

	// 欠压
	r.Register(Identifier{Code: "03090000", Name: "欠压总次数", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "欠压总次数"})
	r.Register(Identifier{Code: "03090001", Name: "欠压总累计时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeBCD, Description: "欠压总累计时间"})
	r.Register(Identifier{Code: "03090002", Name: "欠压最近1次发生时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "欠压最近1次发生时间"})
	r.Register(Identifier{Code: "03090003", Name: "欠压最近1次结束时间", Category: CategoryEvent, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "欠压最近1次结束时间"})
}
