package parser

import (
	"strings"
	"testing"
	"time"

	"udi-sonar-radar/internal/models"
)

func TestUDIParser_ParseFromString(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100
DI002,PI002,BATCH002,SERIAL002,2024-01-16 14:20:00,李四,消耗,MC002,50
DI003,PI003,BATCH003,SERIAL003,2024/01/17 09:00:00,王五,使用,MC003,30`

	parser := NewUDIParser()
	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("期望3条记录，实际得到%d条", len(records))
	}

	// 验证第一条记录
	record := records[0]
	if record.BatchNo != "BATCH001" {
		t.Errorf("期望批次号BATCH001，实际%s", record.BatchNo)
	}
	if record.DI != "DI001" {
		t.Errorf("期望DI为DI001，实际%s", record.DI)
	}
	if record.PI != "PI001" {
		t.Errorf("期望PI为PI001，实际%s", record.PI)
	}
	if record.DeviceSerial != "SERIAL001" {
		t.Errorf("期望设备序列号为SERIAL001，实际%s", record.DeviceSerial)
	}
	expectedTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	if !record.ReportTime.Equal(expectedTime) {
		t.Errorf("期望报到时间为%s，实际%s", expectedTime, record.ReportTime)
	}
	if record.Reporter != "张三" {
		t.Errorf("期望报到人为张三，实际%s", record.Reporter)
	}
	if record.ReportType != "入库" {
		t.Errorf("期望报到类型为入库，实际%s", record.ReportType)
	}
	if record.MaterialCode != "MC001" {
		t.Errorf("期望物资编码为MC001，实际%s", record.MaterialCode)
	}
	if record.Quantity != 100 {
		t.Errorf("期望报到数量为100，实际%f", record.Quantity)
	}
}

func TestUDIParser_ParseFromString_DifferentDateFormats(t *testing.T) {
	testCases := []struct {
		name     string
		csv      string
		expected time.Time
	}{
		{
			name: "标准格式 hyphen",
			csv: `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100`,
			expected: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		},
		{
			name: "斜杠格式",
			csv: `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024/01/15 10:30:00,张三,入库,MC001,100`,
			expected: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		},
		{
			name: "点分隔格式",
			csv: `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024.01.15 10:30:00,张三,入库,MC001,100`,
			expected: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			parser := NewUDIParser()
			records, err := parser.ParseFromString(tc.csv)
			if err != nil {
				t.Fatalf("解析失败: %v", err)
			}
			if len(records) != 1 {
				t.Fatalf("期望1条记录，实际得到%d条", len(records))
			}
			// 比较日期部分（忽略时区差异）
			if records[0].ReportTime.Year() != tc.expected.Year() ||
				records[0].ReportTime.Month() != tc.expected.Month() ||
				records[0].ReportTime.Day() != tc.expected.Day() {
				t.Errorf("期望日期为%s，实际%s", tc.expected, records[0].ReportTime)
			}
		})
	}
}

func TestUDIParser_ParseFromString_EmptyQuantity(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,`

	parser := NewUDIParser()
	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("期望1条记录，实际得到%d条", len(records))
	}

	// 空数量应默认为0
	if records[0].Quantity != 0 {
		t.Errorf("期望空数量默认为0，实际%f", records[0].Quantity)
	}
}

func TestUDIParser_ParseFromString_MissingBatchNo(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}

	// 验证错误消息
	if !strings.Contains(err.Error(), "批次号不能为空") {
		t.Errorf("期望错误消息包含'批次号不能为空'，实际: %s", err.Error())
	}
}

func TestUDIParser_ParseFromString_MissingReportTime(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,,张三,入库,MC001,100`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}

	// 验证错误消息
	if !strings.Contains(err.Error(), "报到时间不能为空") {
		t.Errorf("期望错误消息包含'报到时间不能为空'，实际: %s", err.Error())
	}
}

func TestUDIParser_ParseFromString_InvalidTimeFormat(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-99-99 10:30:00,张三,入库,MC001,100`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}

	// 验证错误消息
	if !strings.Contains(err.Error(), "无法解析时间格式") {
		t.Errorf("期望错误消息包含'无法解析时间格式'，实际: %s", err.Error())
	}
}

func TestUDIParser_ParseFromString_InvalidQuantity(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,abc`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}

	// 验证错误消息
	if !strings.Contains(err.Error(), "无法解析数量") {
		t.Errorf("期望错误消息包含'无法解析数量'，实际: %s", err.Error())
	}
}

func TestUDIParser_ParseFromString_NegativeQuantity(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,-10`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}

	// 验证错误消息
	if !strings.Contains(err.Error(), "数量不能为负数") {
		t.Errorf("期望错误消息包含'数量不能为负数'，实际: %s", err.Error())
	}
}

func TestUDIParser_ParseFromString_EmptyFile(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}
}

func TestUDIParser_ParseFromString_OnlyHeader(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}
}

func TestUDIParser_ParseFromString_OptionalFields(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100`

	parser := NewUDIParser()
	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("期望1条记录，实际得到%d条", len(records))
	}

	// 验证所有可选字段
	record := records[0]
	if record.DI != "DI001" {
		t.Errorf("期望DI为DI001，实际%s", record.DI)
	}
	if record.PI != "PI001" {
		t.Errorf("期望PI为PI001，实际%s", record.PI)
	}
	if record.DeviceSerial != "SERIAL001" {
		t.Errorf("期望设备序列号为SERIAL001，实际%s", record.DeviceSerial)
	}
	if record.Reporter != "张三" {
		t.Errorf("期望报到人为张三，实际%s", record.Reporter)
	}
	if record.ReportType != "入库" {
		t.Errorf("期望报到类型为入库，实际%s", record.ReportType)
	}
	if record.MaterialCode != "MC001" {
		t.Errorf("期望物资编码为MC001，实际%s", record.MaterialCode)
	}
}

func TestUDIParser_CustomColumnMap(t *testing.T) {
	csvContent := `device_id,production_id,lot_number,serial,report_dt,operator,type,material,qty
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100`

	customMap := UDIColumnMap{
		DI:           "device_id",
		PI:           "production_id",
		BatchNo:      "lot_number",
		DeviceSerial: "serial",
		ReportTime:   "report_dt",
		Reporter:     "operator",
		ReportType:   "type",
		MaterialCode: "material",
		Quantity:     "qty",
	}

	parser := NewUDIParserWithMap(customMap)
	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("期望1条记录，实际得到%d条", len(records))
	}

	record := records[0]
	if record.BatchNo != "BATCH001" {
		t.Errorf("期望批次号BATCH001，实际%s", record.BatchNo)
	}
	if record.DI != "DI001" {
		t.Errorf("期望DI为DI001，实际%s", record.DI)
	}
	if record.PI != "PI001" {
		t.Errorf("期望PI为PI001，实际%s", record.PI)
	}
}

func TestUDIParser_MissingRequiredColumn(t *testing.T) {
	csvContent := `DI,PI,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100`

	parser := NewUDIParser()
	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}

	// 验证错误消息
	if !strings.Contains(err.Error(), "缺少必需列") {
		t.Errorf("期望错误消息包含'缺少必需列'，实际: %s", err.Error())
	}
}

func TestUDIParser_IsMissingFieldError(t *testing.T) {
	parser := NewUDIParser()

	// 测试缺失批次号错误
	_, err := parser.ParseFromString(`DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100`)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}
	if !IsMissingFieldError(err) {
		t.Errorf("期望IsMissingFieldError返回true，实际false")
	}

	// 测试时间格式错误（不应被识别为缺失字段）
	_, err = parser.ParseFromString(`DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,invalid-time,张三,入库,MC001,100`)
	if err == nil {
		t.Fatal("期望返回错误，但没有错误")
	}
	if IsMissingFieldError(err) {
		t.Errorf("期望IsMissingFieldError返回false，实际true")
	}
}

func TestUDIParser_AllOptionalFieldsEmpty(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,,2024-01-15 10:30:00,,,MC001,`

	parser := NewUDIParser()
	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("期望1条记录，实际得到%d条", len(records))
	}

	record := records[0]
	if record.BatchNo != "BATCH001" {
		t.Errorf("期望批次号BATCH001，实际%s", record.BatchNo)
	}
	if record.DI != "DI001" {
		t.Errorf("期望DI为DI001，实际%s", record.DI)
	}
	if record.PI != "PI001" {
		t.Errorf("期望PI为PI001，实际%s", record.PI)
	}
	if record.DeviceSerial != "" {
		t.Errorf("期望设备序列号为空，实际%s", record.DeviceSerial)
	}
	if record.Reporter != "" {
		t.Errorf("期望报到人为空，实际%s", record.Reporter)
	}
	if record.ReportType != "" {
		t.Errorf("期望报到类型为空，实际%s", record.ReportType)
	}
	if record.MaterialCode != "MC001" {
		t.Errorf("期望物资编码为MC001，实际%s", record.MaterialCode)
	}
	if record.Quantity != 0 {
		t.Errorf("期望报到数量为0，实际%f", record.Quantity)
	}
}

func TestUDIParser_ReturnsCorrectModelType(t *testing.T) {
	csvContent := `DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量
DI001,PI001,BATCH001,SERIAL001,2024-01-15 10:30:00,张三,入库,MC001,100`

	parser := NewUDIParser()
	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	for _, record := range records {
		if _, ok := interface{}(record).(models.UDIReportRecord); !ok {
			t.Error("返回的记录类型不是models.UDIReportRecord")
		}
	}
}
