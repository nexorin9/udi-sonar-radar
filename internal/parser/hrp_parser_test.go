package parser

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHRPParser_ParseFromString(t *testing.T) {
	parser := NewHRPParser()

	tests := []struct {
		name        string
		csv         string
		wantCount   int
		wantErr     bool
		errContains string
	}{
		{
			name: "正常CSV解析",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间,供应商,规格型号,单位
BATCH001,MAT001,心脏支架,100,2024-01-15 10:30:00,强生医疗,型号A,个
BATCH002,MAT002,人工关节,50,2024-01-16 14:20:00,史赛克,型号B,套`,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name: "不同日期格式",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间,供应商
BATCH003,MAT003,止血纱,200,2024/01/17 15:00:00,贝朗
BATCH004,MAT004,缝线,300,2024.01.18 09:30:00,强生`,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name: "只有日期没有时间",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
BATCH005,MAT005,注射器,500,2024-01-19`,
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "缺少批次号",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
,MAT001,心脏支架,100,2024-01-15 10:30:00`,
			wantErr:     true,
			errContains: "批次号不能为空",
		},
		{
			name: "缺少物资编码",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,,心脏支架,100,2024-01-15 10:30:00`,
			wantErr:     true,
			errContains: "物资编码不能为空",
		},
		{
			name: "数量格式错误",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,心脏支架,abc,2024-01-15 10:30:00`,
			wantErr:     true,
			errContains: "无法解析数量",
		},
		{
			name: "时间格式错误",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,心脏支架,100,2024年1月15日`,
			wantErr:     true,
			errContains: "无法解析时间格式",
		},
		{
			name: "缺少必需列",
			csv: `批次号,物资名称,供应商
BATCH001,心脏支架,强生医疗`,
			wantErr:     true,
			errContains: "缺少必需列",
		},
		{
			name: "空文件或只有表头",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
`,
			wantErr:     true,
			errContains: "",
		},
		{
			name: "可选字段可为空",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间,供应商,规格型号,单位
BATCH001,MAT001,,100,2024-01-15 10:30:00,,,`,
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "数量可以为小数",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,输液袋,100.5,2024-01-15 10:30:00`,
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "字段前后有空格",
			csv: `批次号,物资编码,物资名称,入库数量,入库时间
  BATCH001  ,  MAT001  ,  心脏支架  ,  100  ,  2024-01-15 10:30:00  `,
			wantCount: 1,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			records, err := parser.ParseFromString(tt.csv)

			if tt.wantErr {
				if err == nil {
					t.Errorf("期望有错误但没有发生")
					return
				}
				if tt.errContains != "" && !containsString(err.Error(), tt.errContains) {
					t.Errorf("错误信息不匹配: got %q, want contains %q", err.Error(), tt.errContains)
				}
				return
			}

			if err != nil {
				t.Errorf("不应有错误但发生了: %v", err)
				return
			}

			if len(records) != tt.wantCount {
				t.Errorf("记录数量不匹配: got %d, want %d", len(records), tt.wantCount)
			}
		})
	}
}

func TestHRPParser_Parse(t *testing.T) {
	parser := NewHRPParser()

	// 创建临时目录
	tmpDir := t.TempDir()

	t.Run("文件不存在", func(t *testing.T) {
		_, err := parser.Parse(filepath.Join(tmpDir, "notexist.csv"))
		if err == nil {
			t.Errorf("期望有错误但没有发生")
		}
	})

	t.Run("正常文件解析", func(t *testing.T) {
		csvContent := `批次号,物资编码,物资名称,入库数量,入库时间,供应商
BATCH001,MAT001,心脏支架,100,2024-01-15 10:30:00,强生医疗
BATCH002,MAT002,人工关节,50,2024-01-16 14:20:00,史赛克`

		filePath := filepath.Join(tmpDir, "hrp_test.csv")
		err := os.WriteFile(filePath, []byte(csvContent), 0644)
		if err != nil {
			t.Fatalf("创建测试文件失败: %v", err)
		}

		records, err := parser.Parse(filePath)
		if err != nil {
			t.Errorf("解析失败: %v", err)
			return
		}

		if len(records) != 2 {
			t.Errorf("记录数量不匹配: got %d, want %d", len(records), 2)
		}

		// 验证第一条记录
		record := records[0]
		if record.BatchNo != "BATCH001" {
			t.Errorf("批次号不匹配: got %q, want %q", record.BatchNo, "BATCH001")
		}
		if record.MaterialCode != "MAT001" {
			t.Errorf("物资编码不匹配: got %q, want %q", record.MaterialCode, "MAT001")
		}
		if record.MaterialName != "心脏支架" {
			t.Errorf("物资名称不匹配: got %q, want %q", record.MaterialName, "心脏支架")
		}
		if record.Quantity != 100 {
			t.Errorf("数量不匹配: got %f, want %f", record.Quantity, 100.0)
		}
		if record.Supplier != "强生医疗" {
			t.Errorf("供应商不匹配: got %q, want %q", record.Supplier, "强生医疗")
		}
	})
}

func TestHRPParser_CustomColumnMap(t *testing.T) {
	// 测试自定义列名映射
	customMap := HRPColumnMap{
		BatchNo:      "BATCH_NO",
		MaterialCode: "MAT_CD",
		MaterialName: "MAT_NAME",
		Quantity:     "QTY",
		InTime:       "IN_DT",
		Supplier:     "SUPPLIER",
		Spec:         "SPEC",
		Unit:         "UNIT",
	}

	parser := NewHRPParserWithMap(customMap)

	csv := `BATCH_NO,MAT_CD,MAT_NAME,QTY,IN_DT,SUPPLIER,SPEC,UNIT
BATCH001,MAT001,心脏支架,100,2024-01-15 10:30:00,强生医疗,型号A,个`

	records, err := parser.ParseFromString(csv)
	if err != nil {
		t.Errorf("解析失败: %v", err)
		return
	}

	if len(records) != 1 {
		t.Errorf("记录数量不匹配: got %d, want %d", len(records), 1)
	}

	if records[0].BatchNo != "BATCH001" {
		t.Errorf("批次号不匹配: got %q, want %q", records[0].BatchNo, "BATCH001")
	}
}

func TestHRPColumnMap_DefaultValues(t *testing.T) {
	defaultMap := DefaultHRPColumnMap

	if defaultMap.BatchNo != "批次号" {
		t.Errorf("默认批次号列名不匹配: got %q, want %q", defaultMap.BatchNo, "批次号")
	}
	if defaultMap.MaterialCode != "物资编码" {
		t.Errorf("默认物资编码列名不匹配: got %q, want %q", defaultMap.MaterialCode, "物资编码")
	}
	if defaultMap.Quantity != "入库数量" {
		t.Errorf("默认数量列名不匹配: got %q, want %q", defaultMap.Quantity, "入库数量")
	}
	if defaultMap.InTime != "入库时间" {
		t.Errorf("默认时间列名不匹配: got %q, want %q", defaultMap.InTime, "入库时间")
	}
}

func TestParseQuantity_NegativeValue(t *testing.T) {
	parser := NewHRPParser()

	csv := `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,心脏支架,-100,2024-01-15 10:30:00`

	_, err := parser.ParseFromString(csv)
	if err == nil {
		t.Errorf("期望有错误但没有发生（负数数量）")
		return
	}

	if !containsString(err.Error(), "数量不能为负数") {
		t.Errorf("错误信息不匹配: got %q", err.Error())
	}
}

func TestParseTime_MultipleFormats(t *testing.T) {
	parser := NewHRPParser()

	testCases := []struct {
		name     string
		timeStr  string
		wantDate string
	}{
		{"标准格式", "2024-01-15 10:30:00", "2024-01-15"},
		{"横杠日期", "2024-01-15", "2024-01-15"},
		{"斜杠日期", "2024/01/15 15:30:00", "2024-01-15"},
		{"点分隔日期", "2024.01.15 09:00:00", "2024-01-15"},
		{"ISO格式", "2024-01-15T10:30:00", "2024-01-15"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			csv := `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,心脏支架,100,` + tc.timeStr

			records, err := parser.ParseFromString(csv)
			if err != nil {
				t.Errorf("解析失败: %v", err)
				return
			}

			if len(records) != 1 {
				t.Errorf("记录数量不匹配: got %d, want %d", len(records), 1)
			}

			gotDate := records[0].InTime.Format("2006-01-02")
			if gotDate != tc.wantDate {
				t.Errorf("日期不匹配: got %q, want %q", gotDate, tc.wantDate)
			}
		})
	}
}

func TestIsMissingFieldError(t *testing.T) {
	parser := NewHRPParser()

	tests := []struct {
		name    string
		csv     string
		wantErr bool
	}{
		{"批次号缺失", `批次号,物资编码,物资名称,入库数量,入库时间
,MAT001,心脏支架,100,2024-01-15`, true},
		{"物资编码缺失", `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,,心脏支架,100,2024-01-15`, true},
		{"数量缺失", `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,心脏支架,,2024-01-15`, true},
		{"时间缺失", `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,心脏支架,100,`, true},
		{"所有字段正常", `批次号,物资编码,物资名称,入库数量,入库时间
BATCH001,MAT001,心脏支架,100,2024-01-15`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.ParseFromString(tt.csv)
			if tt.wantErr {
				if err == nil {
					t.Errorf("期望有错误但没有发生")
					return
				}
				if !IsMissingFieldError(err) {
					t.Errorf("IsMissingFieldError返回false但应该是true: %v", err)
				}
			} else {
				if err != nil {
					t.Errorf("不应有错误但发生了: %v", err)
				}
			}
		})
	}
}

func TestHRPParseResultValues(t *testing.T) {
	parser := NewHRPParser()

	csv := `批次号,物资编码,物资名称,入库数量,入库时间,供应商,规格型号,单位
BATCH001,MAT001,心脏支架,100.5,2024-01-15 10:30:00,强生医疗,规格A,个`

	records, err := parser.ParseFromString(csv)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("记录数量不匹配: got %d, want %d", len(records), 1)
	}

	record := records[0]

	// 验证批次号
	if record.BatchNo != "BATCH001" {
		t.Errorf("BatchNo: got %q, want %q", record.BatchNo, "BATCH001")
	}

	// 验证物资编码
	if record.MaterialCode != "MAT001" {
		t.Errorf("MaterialCode: got %q, want %q", record.MaterialCode, "MAT001")
	}

	// 验证物资名称
	if record.MaterialName != "心脏支架" {
		t.Errorf("MaterialName: got %q, want %q", record.MaterialName, "心脏支架")
	}

	// 验证数量（小数）
	if record.Quantity != 100.5 {
		t.Errorf("Quantity: got %f, want %f", record.Quantity, 100.5)
	}

	// 验证时间
	expectedTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.Local)
	if !record.InTime.Equal(expectedTime) {
		t.Errorf("InTime: got %v, want %v", record.InTime, expectedTime)
	}

	// 验证供应商
	if record.Supplier != "强生医疗" {
		t.Errorf("Supplier: got %q, want %q", record.Supplier, "强生医疗")
	}

	// 验证规格型号
	if record.Spec != "规格A" {
		t.Errorf("Spec: got %q, want %q", record.Spec, "规格A")
	}

	// 验证单位
	if record.Unit != "个" {
		t.Errorf("Unit: got %q, want %q", record.Unit, "个")
	}
}

// containsString 检查字符串s是否包含sub
func containsString(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsSubstring(s, sub))
}

func containsSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}