package models

import "time"

// HRPRecord HRP入库记录
type HRPRecord struct {
	BatchNo      string    // 批次号
	MaterialCode string    // 物资编码
	MaterialName string    // 物资名称
	Quantity     float64   // 入库数量
	InTime       time.Time // 入库时间
	Supplier     string    // 供应商
	Spec         string    // 规格型号
	Unit         string    // 单位
}

// ConsumeRecord 三级库消耗记录
type ConsumeRecord struct {
	BatchNo      string    // 批次号
	MaterialCode string    // 物资编码
	PatientID    string    // 患者ID
	DeptCode     string    // 科室编码
	DeptName     string    // 科室名称
	Quantity     float64   // 消耗数量
	ConsumeTime  time.Time // 消耗时间
	Operator     string    // 操作人
}

// UDIReportRecord UDI追溯平台报到记录
type UDIReportRecord struct {
	DI            string    // DI (Device Identifier)
	PI            string    // PI (Production Identifier)
	BatchNo       string    // 批次号
	DeviceSerial  string    // 设备序列号
	ReportTime    time.Time // 报到时间
	Reporter      string    // 报到人
	ReportType    string    // 报到类型（入库/消耗/使用）
	MaterialCode  string    // 物资编码
	Quantity      float64   // 报到数量
}

// GapType 断点类型枚举
type GapType int

const (
	// GapType_ConsumeWithoutHRP 有消耗无入库报到
	GapType_ConsumeWithoutHRP GapType = iota
	// GapType_HRPAfterConsume 入库晚于消耗
	GapType_HRPAfterConsume
	// GapType_ConsumeAfterUDI 消耗晚于UDI报到
	GapType_ConsumeAfterUDI
	// GapType_HRPUDIMismatch 入库与UDI数量不匹配
	GapType_HRPUDIMismatch
	// GapType_HRPWithoutConsume 无消耗有入库（超时未使用）
	GapType_HRPWithoutConsume
)

// GapTypeNames 断点类型名称映射
var GapTypeNames = map[GapType]string{
	GapType_ConsumeWithoutHRP:  "有消耗无入库报到",
	GapType_HRPAfterConsume:    "入库晚于消耗",
	GapType_ConsumeAfterUDI:     "消耗晚于UDI报到",
	GapType_HRPUDIMismatch:     "入库与UDI数量不匹配",
	GapType_HRPWithoutConsume:  "无消耗有入库",
}

// GapRecord 断点记录
type GapRecord struct {
	GapType      GapType          // 断点类型
	HRPRecord    *HRPRecord       // 关联的HRP记录（可能为空）
	ConsumeRecord *ConsumeRecord  // 关联的消耗记录（可能为空）
	UDIReportRecord *UDIReportRecord // 关联的UDI报到记录（可能为空）
	Description  string           // 差异描述
	Suggestion   string           // 建议操作
	Severity     int              // 严重程度 1-5，5最严重
}

// AlignedTriple 对齐的三条记录组合
type AlignedTriple struct {
	HRP      *HRPRecord
	Consume  *ConsumeRecord
	UDI      *UDIReportRecord
	HasHRP   bool
	HasConsume bool
	HasUDI   bool
}