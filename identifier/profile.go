package identifier

func registerProfileIdentifiers(r *Registry) {
	r.Register(Identifier{Code: "03000000", Name: "负荷记录起始时间", Category: CategoryProfile, Unit: "", Decimals: 0, Bytes: 5, DataType: DataTypeTime, Description: "负荷记录起始时间"})
	r.Register(Identifier{Code: "03000001", Name: "负荷记录间隔时间", Category: CategoryProfile, Unit: "", Decimals: 0, Bytes: 2, DataType: DataTypeBCD, Description: "负荷记录间隔时间"})
	r.Register(Identifier{Code: "03000002", Name: "负荷记录数据", Category: CategoryProfile, Unit: "", Decimals: 0, Bytes: 0, DataType: DataTypeBytes, Description: "负荷记录数据"})
	r.Register(Identifier{Code: "03010000", Name: "变负荷记录1", Category: CategoryProfile, Unit: "", Decimals: 0, Bytes: 0, DataType: DataTypeBytes, Description: "变负荷记录1"})
	r.Register(Identifier{Code: "03020000", Name: "变负荷记录2", Category: CategoryProfile, Unit: "", Decimals: 0, Bytes: 0, DataType: DataTypeBytes, Description: "变负荷记录2"})
	r.Register(Identifier{Code: "03030000", Name: "变负荷记录3", Category: CategoryProfile, Unit: "", Decimals: 0, Bytes: 0, DataType: DataTypeBytes, Description: "变负荷记录3"})
}
