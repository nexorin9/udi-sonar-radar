package renderer

import (
	"strings"
	"testing"

	"udi-sonar-radar/internal/models"
)

func TestDefaultLedgerConfig(t *testing.T) {
	config := DefaultLedgerConfig()
	if config.Title != "UDI三联追溯差异台账" {
		t.Error("DefaultLedgerConfig title mismatch")
	}
	if config.OutputDir != "./output" {
		t.Error("DefaultLedgerConfig output dir mismatch")
	}
}

func TestSummarizeGaps(t *testing.T) {
	gaps := []*models.GapRecord{
		{GapType: models.GapType_ConsumeWithoutHRP, Severity: 3},
		{GapType: models.GapType_ConsumeWithoutHRP, Severity: 2},
		{GapType: models.GapType_HRPAfterConsume, Severity: 4},
		{GapType: models.GapType_HRPUDIMismatch, Severity: 5},
	}

	stats := summarizeGaps(gaps)

	if stats.Total != 4 {
		t.Errorf("Total = %d, want 4", stats.Total)
	}
	if stats.ConsumeWithoutHRP != 2 {
		t.Errorf("ConsumeWithoutHRP = %d, want 2", stats.ConsumeWithoutHRP)
	}
	if stats.HRPAfterConsume != 1 {
		t.Errorf("HRPAfterConsume = %d, want 1", stats.HRPAfterConsume)
	}
	if stats.HRPUDIMismatch != 1 {
		t.Errorf("HRPUDIMismatch = %d, want 1", stats.HRPUDIMismatch)
	}
}

func TestGroupByType(t *testing.T) {
	gaps := []*models.GapRecord{
		{GapType: models.GapType_ConsumeWithoutHRP},
		{GapType: models.GapType_ConsumeWithoutHRP},
		{GapType: models.GapType_HRPAfterConsume},
	}

	groups := groupByType(gaps)

	if len(groups[models.GapType_ConsumeWithoutHRP]) != 2 {
		t.Error("ConsumeWithoutHRP group size should be 2")
	}
	if len(groups[models.GapType_HRPAfterConsume]) != 1 {
		t.Error("HRPAfterConsume group size should be 1")
	}
	if len(groups[models.GapType_ConsumeAfterUDI]) != 0 {
		t.Error("ConsumeAfterUDI group should be empty")
	}
}

func TestGenerateLedgerMarkdown(t *testing.T) {
	config := DefaultLedgerConfig()

	// 测试空断点列表
	gaps := []*models.GapRecord{}
	result := GenerateLedgerMarkdown(gaps, config)

	if !strings.Contains(result, "UDI三联追溯差异台账") {
		t.Error("Missing title in ledger output")
	}
	if !strings.Contains(result, "总断点数") {
		t.Error("Missing statistics section")
	}
	if !strings.Contains(result, "会签栏") {
		t.Error("Missing signature section")
	}

	// 测试有断点的情况
	gaps = []*models.GapRecord{
		{
			GapType:    models.GapType_ConsumeWithoutHRP,
			Severity:   3,
			Description: "批次号A123消耗但无HRP入库",
			Suggestion: "请信息科核实是否漏录入库记录",
			ConsumeRecord: &models.ConsumeRecord{
				BatchNo:   "A123",
				DeptName:  "心内科",
			},
		},
	}

	result = GenerateLedgerMarkdown(gaps, config)

	if !strings.Contains(result, "有消耗无入库报到") {
		t.Error("Missing gap type in output")
	}
	if !strings.Contains(result, "批次号A123消耗但无HRP入库") {
		t.Error("Missing gap description")
	}
	if !strings.Contains(result, "心内科") {
		t.Error("Missing consume record detail")
	}
}

func TestGenerateLedgerMarkdown_SeverityFive(t *testing.T) {
	config := DefaultLedgerConfig()

	gaps := []*models.GapRecord{
		{
			GapType:    models.GapType_HRPUDIMismatch,
			Severity:   5,
			Description: "批次号B456入库数量与UDI报到数量严重不匹配",
			Suggestion: "严重差异，请立即核查！",
			HRPRecord: &models.HRPRecord{
				BatchNo: "B456",
				Quantity: 100,
			},
			UDIReportRecord: &models.UDIReportRecord{
				BatchNo: "B456",
				Quantity: 50,
			},
		},
	}

	result := GenerateLedgerMarkdown(gaps, config)

	if !strings.Contains(result, "严重程度: 5/5") {
		t.Error("Missing severity 5 indicator")
	}
	if !strings.Contains(result, "立即核查") {
		t.Error("Missing urgent suggestion")
	}
}

func TestOutputToFile(t *testing.T) {
	// 测试占位符实现不panic
	err := OutputToFile("test content", "test.txt")
	// 这个测试主要验证函数存在且可调用
	if err != nil {
		t.Error("OutputToFile should return nil")
	}
}

func TestCleanOutputDir(t *testing.T) {
	// 测试占位符实现不panic
	err := CleanOutputDir("./output")
	if err != nil {
		t.Error("CleanOutputDir should return nil")
	}
}