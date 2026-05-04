package parser

import (
	"strings"
	"testing"
	"time"
)

func TestConsumeParser_ParseFromString(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,M001,P001,D001,内科,10,2024-01-15 10:30:00,张三
BATCH002,M002,P002,D002,外科,20,2024-01-16 14:20:00,李四
BATCH003,M003,P003,D003,儿科,15,2024-01-17 09:00:00,王五`

	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("期望3条记录，实际%d条", len(records))
	}

	// 验证第一条记录
	record := records[0]
	if record.BatchNo != "BATCH001" {
		t.Errorf("批次号期望BATCH001，实际%s", record.BatchNo)
	}
	if record.MaterialCode != "M001" {
		t.Errorf("物资编码期望M001，实际%s", record.MaterialCode)
	}
	if record.PatientID != "P001" {
		t.Errorf("患者ID期望P001，实际%s", record.PatientID)
	}
	if record.DeptCode != "D001" {
		t.Errorf("科室编码期望D001，实际%s", record.DeptCode)
	}
	if record.DeptName != "内科" {
		t.Errorf("科室名称期望内科，实际%s", record.DeptName)
	}
	if record.Quantity != 10 {
		t.Errorf("消耗数量期望10，实际%f", record.Quantity)
	}
	if record.ConsumeTime.Hour() != 10 || record.ConsumeTime.Minute() != 30 {
		t.Errorf("消耗时间不正确: %v", record.ConsumeTime)
	}
	if record.Operator != "张三" {
		t.Errorf("操作人期望张三，实际%s", record.Operator)
	}
}

func TestConsumeParser_ParseRow_MissingBatchNo(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
,M001,P001,D001,内科,10,2024-01-15 10:30:00,张三`

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}

	if !strings.Contains(err.Error(), "批次号不能为空") {
		t.Errorf("错误信息不包含'批次号不能为空': %v", err)
	}
}

func TestConsumeParser_ParseRow_MissingMaterialCode(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,,P001,D001,内科,10,2024-01-15 10:30:00,张三`

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}

	if !strings.Contains(err.Error(), "物资编码不能为空") {
		t.Errorf("错误信息不包含'物资编码不能为空': %v", err)
	}
}

func TestConsumeParser_ParseRow_MissingConsumeTime(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,M001,P001,D001,内科,10,,张三`

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}

	if !strings.Contains(err.Error(), "消耗时间不能为空") {
		t.Errorf("错误信息不包含'消耗时间不能为空': %v", err)
	}
}

func TestConsumeParser_ParseRow_InvalidQuantity(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,M001,P001,D001,内科,abc,2024-01-15 10:30:00,张三`

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}

	if !strings.Contains(err.Error(), "无法解析数量") {
		t.Errorf("错误信息不包含'无法解析数量': %v", err)
	}
}

func TestConsumeParser_ParseRow_NegativeQuantity(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,M001,P001,D001,内科,-10,2024-01-15 10:30:00,张三`

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}

	if !strings.Contains(err.Error(), "数量不能为负数") {
		t.Errorf("错误信息不包含'数量不能为负数': %v", err)
	}
}

func TestConsumeParser_ParseRow_InvalidTimeFormat(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,M001,P001,D001,内科,10,2024/01/15,张三`

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}

	// 应该能解析 2024/01/02 这种格式
	if !strings.Contains(err.Error(), "无法解析时间格式") {
		t.Errorf("错误信息不包含'无法解析时间格式': %v", err)
	}
}

func TestConsumeParser_ParseRow_EmptyQuantity(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,M001,P001,D001,内科,,2024-01-15 10:30:00,张三`

	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("期望1条记录，实际%d条", len(records))
	}

	// 空数量默认为0
	if records[0].Quantity != 0 {
		t.Errorf("消耗数量期望0（默认值），实际%f", records[0].Quantity)
	}
}

func TestConsumeParser_ParseRow_OptionalFields(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := `批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人
BATCH001,M001,,,测试科,10,2024-01-15 10:30:00,`

	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("期望1条记录，实际%d条", len(records))
	}

	record := records[0]
	if record.PatientID != "" {
		t.Errorf("患者ID期望空，实际%s", record.PatientID)
	}
	if record.DeptCode != "" {
		t.Errorf("科室编码期望空，实际%s", record.DeptCode)
	}
	if record.DeptName != "测试科" {
		t.Errorf("科室名称期望测试科，实际%s", record.DeptName)
	}
	if record.Operator != "" {
		t.Errorf("操作人期望空，实际%s", record.Operator)
	}
}

func TestConsumeParser_MultipleTimeFormats(t *testing.T) {
	parser := NewConsumeParser()

	testCases := []struct {
		timeStr   string
		expectOK bool
		year      int
		month    time.Month
		day      int
	}{
		{"2024-01-15 10:30:00", true, 2024, time.January, 15},
		{"2024-01-15T10:30:00", true, 2024, time.January, 15},
		{"2024-01-15 10:30", true, 2024, time.January, 15},
		{"2024/01/15 10:30:00", true, 2024, time.January, 15},
		{"2024/01/15", true, 2024, time.January, 15},
		{"2024.01.15", true, 2024, time.January, 15},
		{"2024-01-15", true, 2024, time.January, 15},
		{"invalid-time", false, 0, 0, 0},
	}

	for _, tc := range testCases {
		csvContent := "批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人\n" +
			"BATCH001,M001,P001,D001,测试科,10," + tc.timeStr + ",张三"

		records, err := parser.ParseFromString(csvContent)

		if tc.expectOK {
			if err != nil {
				t.Errorf("时间格式%s期望解析成功，实际错误: %v", tc.timeStr, err)
			} else if records[0].ConsumeTime.Year() != tc.year {
				t.Errorf("时间格式%s年份不匹配，期望%d实际%d", tc.timeStr, tc.year, records[0].ConsumeTime.Year())
			}
		} else {
			if err == nil {
				t.Errorf("时间格式%s期望解析失败，实际成功", tc.timeStr)
			}
		}
	}
}

func TestConsumeParser_CustomColumnMap(t *testing.T) {
	customMap := ConsumeColumnMap{
		BatchNo:      "批号",
		MaterialCode: "编码",
		PatientID:    "病历号",
		DeptCode:     "科室",
		DeptName:     "科室名",
		Quantity:     "用量",
		ConsumeTime:  "时间",
		Operator:     "护士",
	}

	parser := NewConsumeParserWithMap(customMap)

	csvContent := `批号,编码,病历号,科室,科室名,用量,时间,护士
BATCH001,M001,P001,D001,内科,10,2024-01-15 10:30:00,张三`

	records, err := parser.ParseFromString(csvContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("期望1条记录，实际%d条", len(records))
	}

	if records[0].BatchNo != "BATCH001" {
		t.Errorf("批次号不匹配")
	}
	if records[0].MaterialCode != "M001" {
		t.Errorf("物资编码不匹配")
	}
}

func TestConsumeParser_EmptyFile(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := ""

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}
}

func TestConsumeParser_HeaderOnly(t *testing.T) {
	parser := NewConsumeParser()

	csvContent := "批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人"

	_, err := parser.ParseFromString(csvContent)
	if err == nil {
		t.Fatal("期望返回错误，实际为nil")
	}
}

func TestConsumeParser_IsMissingFieldError(t *testing.T) {
	parser := NewConsumeParser()

	testCases := []struct {
		errMsg    string
		expectOK  bool
	}{
		{"批次号不能为空", true},
		{"物资编码不能为空", true},
		{"消耗时间不能为空", true},
		{"其他错误", false},
	}

	for _, tc := range testCases {
		err := &ValidationError{Row: 1, Field: "test", Message: tc.errMsg}
		result := parser.IsMissingFieldError(err)
		if result != tc.expectOK {
			t.Errorf("IsMissingFieldError(%s) 期望%v，实际%v", tc.errMsg, tc.expectOK, result)
		}
	}
}