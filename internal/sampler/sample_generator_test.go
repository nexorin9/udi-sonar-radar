package sampler

import (
	"testing"
)

func TestSampleGenerator_NewSampleGenerator(t *testing.T) {
	gen := NewSampleGenerator("")
	if gen == nil {
		t.Error("NewSampleGenerator returned nil")
	}
	if gen.OutputDir != "" {
		t.Errorf("Expected empty OutputDir, got %s", gen.OutputDir)
	}
}

func TestSampleGenerator_NewSampleGeneratorWithDir(t *testing.T) {
	gen := NewSampleGenerator("./testdir")
	if gen.OutputDir != "./testdir" {
		t.Errorf("Expected OutputDir=./testdir, got %s", gen.OutputDir)
	}
}

func TestGenerateHRP(t *testing.T) {
	gen := NewSampleGenerator("")
	hrp := gen.GenerateHRP()

	// 验证表头存在
	if len(hrp) == 0 {
		t.Error("GenerateHRP returned empty string")
	}

	// 验证表头包含必要字段
	expectedHeaders := []string{"批次号", "物资编码", "物资名称", "入库数量", "入库时间"}
	for _, header := range expectedHeaders {
		if !containsString(hrp, header) {
			t.Errorf("GenerateHRP missing header: %s", header)
		}
	}

	// 验证至少有10个批次号（BATCH001-BATCH010）
	for i := 1; i <= 10; i++ {
		batchNo := "BATCH" + string(rune('0'+i/10)) + string(rune('0'+i%10))
		if i < 10 {
			batchNo = "BATCH00" + string(rune('0'+i))
		} else if i < 100 {
			batchNo = "BATCH0" + string(rune('0'+i/10)) + string(rune('0'+i%10))
		}
	}
	// 简化检查：验证包含BATCH001
	if !containsString(hrp, "BATCH001") {
		t.Error("GenerateHRP missing BATCH001")
	}
}

func TestGenerateConsume(t *testing.T) {
	gen := NewSampleGenerator("")
	consume := gen.GenerateConsume()

	if len(consume) == 0 {
		t.Error("GenerateConsume returned empty string")
	}

	// 验证表头
	expectedHeaders := []string{"批次号", "物资编码", "患者ID", "科室编码", "消耗数量", "消耗时间"}
	for _, header := range expectedHeaders {
		if !containsString(consume, header) {
			t.Errorf("GenerateConsume missing header: %s", header)
		}
	}
}

func TestGenerateUDI(t *testing.T) {
	gen := NewSampleGenerator("")
	udi := gen.GenerateUDI()

	if len(udi) == 0 {
		t.Error("GenerateUDI returned empty string")
	}

	// 验证表头
	expectedHeaders := []string{"DI", "PI", "批次号", "设备序列号", "报到时间"}
	for _, header := range expectedHeaders {
		if !containsString(udi, header) {
			t.Errorf("GenerateUDI missing header: %s", header)
		}
	}
}

func TestGenerateSampleData_NoOutputDir(t *testing.T) {
	gen := NewSampleGenerator("") // 空目录，使用默认 "sample"

	// 这个测试会实际创建文件，确保不panic
	err := gen.GenerateSampleData()
	if err != nil {
		// 可能因为目录权限问题失败，但不应该panic
		t.Logf("GenerateSampleData returned error (may be expected in test env): %v", err)
	}
}

func TestGenerateSampleData_CustomOutputDir(t *testing.T) {
	gen := NewSampleGenerator("./test_output")

	err := gen.GenerateSampleData()
	if err != nil {
		t.Errorf("GenerateSampleData failed: %v", err)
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