package identifier

func registerParameterIdentifiers(r *Registry) {
	// 日期时间
	r.Register(Identifier{Code: "04000101", Name: "当前日期", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeTime, Description: "当前日期", Writable: true})
	r.Register(Identifier{Code: "04000102", Name: "当前时间", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 3, DataType: DataTypeTime, Description: "当前时间", Writable: true})
	r.Register(Identifier{Code: "04000103", Name: "当前日期时间", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeTime, Description: "当前日期时间", Writable: true})

	// 结算日
	r.Register(Identifier{Code: "04000201", Name: "第1结算日", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "第1结算日", Writable: true})
	r.Register(Identifier{Code: "04000202", Name: "第2结算日", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "第2结算日", Writable: true})

	// 密码与地址
	r.Register(Identifier{Code: "04000301", Name: "电表密码", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeBCD, Description: "电表密码", Writable: true})
	r.Register(Identifier{Code: "04000401", Name: "通信地址", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeBCD, Description: "通信地址", Writable: true})
	r.Register(Identifier{Code: "04000402", Name: "电表表号", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeBCD, Description: "电表表号"})
	r.Register(Identifier{Code: "04000403", Name: "用户编号", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 6, DataType: DataTypeBCD, Description: "用户编号"})

	// 起始读数
	r.Register(Identifier{Code: "04000501", Name: "有功电能起始读数", Category: CategoryParameter, Unit: "kWh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "有功电能起始读数", Writable: true})
	r.Register(Identifier{Code: "04000502", Name: "无功电能起始读数", Category: CategoryParameter, Unit: "kvarh", Decimals: 2, Bytes: 4, DataType: DataTypeBCD, Description: "无功电能起始读数", Writable: true})

	// 变比
	r.Register(Identifier{Code: "04000601", Name: "CT变比", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "CT变比", Writable: true})
	r.Register(Identifier{Code: "04000602", Name: "PT变比", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "PT变比", Writable: true})

	// 费率
	r.Register(Identifier{Code: "04000701", Name: "费率数", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeBCD, Description: "费率数", Writable: true})

	// 冻结
	r.Register(Identifier{Code: "04000801", Name: "冻结日", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "冻结日", Writable: true})

	// 负荷记录
	r.Register(Identifier{Code: "04000901", Name: "负荷记录间隔", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "负荷记录间隔", Writable: true})
	r.Register(Identifier{Code: "04000902", Name: "负荷记录方案", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeBCD, Description: "负荷记录方案", Writable: true})

	// 时区时段
	r.Register(Identifier{Code: "04000A01", Name: "年时区数", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeBCD, Description: "年时区数", Writable: true})
	r.Register(Identifier{Code: "04000A02", Name: "日时段数", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeBCD, Description: "日时段数", Writable: true})
	r.Register(Identifier{Code: "04000A03", Name: "费率数", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeBCD, Description: "费率数(时区时段表)", Writable: true})
	r.Register(Identifier{Code: "04000A04", Name: "第1时区起始日期及第1日时段表号", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeBCD, Description: "第1时区起始日期及第1日时段表号", Writable: true})
	r.Register(Identifier{Code: "04000A05", Name: "第2时区起始日期及第2日时段表号", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeBCD, Description: "第2时区起始日期及第2日时段表号", Writable: true})
	r.Register(Identifier{Code: "04000B01", Name: "第1日时段第1费率起始时间", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeBCD, Description: "第1日时段第1费率起始时间", Writable: true})
	r.Register(Identifier{Code: "04000B02", Name: "第1日时段第2费率起始时间", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeBCD, Description: "第1日时段第2费率起始时间", Writable: true})
	r.Register(Identifier{Code: "04000B03", Name: "第1日时段第3费率起始时间", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeBCD, Description: "第1日时段第3费率起始时间", Writable: true})
	r.Register(Identifier{Code: "04000B04", Name: "第1日时段第4费率起始时间", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 4, DataType: DataTypeBCD, Description: "第1日时段第4费率起始时间", Writable: true})

	// 电压电流限额
	r.Register(Identifier{Code: "04000C01", Name: "过压阈值", Category: CategoryParameter, Unit: "V", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "过压阈值", Writable: true})
	r.Register(Identifier{Code: "04000C02", Name: "欠压阈值", Category: CategoryParameter, Unit: "V", Decimals: 1, Bytes: 2, DataType: DataTypeBCD, Description: "欠压阈值", Writable: true})
	r.Register(Identifier{Code: "04000C03", Name: "过流阈值", Category: CategoryParameter, Unit: "A", Decimals: 3, Bytes: 3, DataType: DataTypeBCD, Description: "过流阈值", Writable: true})

	// 通信波特率
	r.Register(Identifier{Code: "04000D01", Name: "通信波特率", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeEnum, Description: "通信波特率", Writable: true})

	// 有功无功功率方向
	r.Register(Identifier{Code: "04000E01", Name: "有功功率方向", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeEnum, Description: "有功功率方向", Writable: true})
	r.Register(Identifier{Code: "04000E02", Name: "无功功率方向", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 1, DataType: DataTypeEnum, Description: "无功功率方向", Writable: true})

	// 需量周期参数
	r.Register(Identifier{Code: "04000F01", Name: "需量周期", Category: CategoryParameter, Unit: "min", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "需量周期", Writable: true})
	r.Register(Identifier{Code: "04000F02", Name: "需量滑差时间", Category: CategoryParameter, Unit: "min", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "需量滑差时间", Writable: true})
	r.Register(Identifier{Code: "04000F03", Name: "需量结算日", Category: CategoryParameter, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "需量结算日", Writable: true})
}
