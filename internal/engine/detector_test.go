package engine

import (
	"testing"
	"time"

	"udi-sonar-radar/internal/models"
)

func TestNewDetector(t *testing.T) {
	d := NewDetector(7)
	if d == nil {
		t.Fatal("NewDetector returned nil")
	}
	if d.timeWindow != 7*24*time.Hour {
		t.Errorf("expected timeWindow of 7 days, got %v", d.timeWindow)
	}
}

func TestDetectGaps_EmptyResult(t *testing.T) {
	d := NewDetector(7)
	result := &AlignResult{
		Triples:         make([]*models.AlignedTriple, 0),
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedConsume: make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	gaps := d.DetectGaps(result)
	if len(gaps) != 0 {
		t.Errorf("expected 0 gaps for empty result, got %d", len(gaps))
	}
}

func TestDetectGaps_ConsumeWithoutHRP(t *testing.T) {
	d := NewDetector(7)

	consumeTime := time.Now().Add(-24 * time.Hour)
	result := &AlignResult{
		Triples: []*models.AlignedTriple{
			{
				HRP:        nil,
				Consume: &models.ConsumeRecord{
					BatchNo:      "BATCH001",
					MaterialCode: "MAT001",
					MaterialName: "测试物资",
					PatientID:    "P001",
					DeptCode:     "D01",
					DeptName:     "测试科室",
					Quantity:     10,
					ConsumeTime:  consumeTime,
				},
				UDI:      nil,
				HasHRP:   false,
				HasConsume: true,
				HasUDI:   false,
			},
		},
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedConsume: make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	gaps := d.DetectGaps(result)
	found := false
	for _, gap := range gaps {
		if gap.GapType == models.GapType_ConsumeWithoutHRP {
			found = true
			if gap.Severity != 4 {
				t.Errorf("expected severity 4 for ConsumeWithoutHRP, got %d", gap.Severity)
			}
			if gap.Description == "" {
				t.Error("expected non-empty Description")
			}
			if gap.Suggestion == "" {
				t.Error("expected non-empty Suggestion")
			}
			if gap.ConsumeRecord == nil {
				t.Error("expected ConsumeRecord to be set")
			}
		}
	}
	if !found {
		t.Error("expected to find GapType_ConsumeWithoutHRP gap")
	}
}

func TestDetectGaps_HRPAfterConsume(t *testing.T) {
	d := NewDetector(7)

	consumeTime := time.Now().Add(-48 * time.Hour)
	hrpTime := consumeTime.Add(10 * 24 * time.Hour) // 入库晚于消耗超过7天

	result := &AlignResult{
		Triples: []*models.AlignedTriple{
			{
				HRP: &models.HRPRecord{
					BatchNo:      "BATCH002",
					MaterialCode: "MAT002",
					MaterialName: "测试物资2",
					Quantity:     20,
					InTime:       hrpTime,
					Supplier:     "测试供应商",
				},
				Consume: &models.ConsumeRecord{
					BatchNo:      "BATCH002",
					MaterialCode: "MAT002",
					PatientID:    "P002",
					DeptName:     "测试科室2",
					Quantity:     15,
					ConsumeTime:  consumeTime,
				},
				HasHRP:      true,
				HasConsume:  true,
				HasUDI:      false,
			},
		},
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedConsume: make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	gaps := d.DetectGaps(result)
	found := false
	for _, gap := range gaps {
		if gap.GapType == models.GapType_HRPAfterConsume {
			found = true
			if gap.Severity != 3 {
				t.Errorf("expected severity 3 for HRPAfterConsume, got %d", gap.Severity)
			}
		}
	}
	if !found {
		t.Error("expected to find GapType_HRPAfterConsume gap")
	}
}

func TestDetectGaps_ConsumeAfterUDI(t *testing.T) {
	d := NewDetector(7)

	udiTime := time.Now().Add(-24 * time.Hour)
	consumeTime := udiTime.Add(10 * 24 * time.Hour) // 消耗晚于UDI报到超过7天

	result := &AlignResult{
		Triples: []*models.AlignedTriple{
			{
				HRP:      nil,
				Consume: &models.ConsumeRecord{
					BatchNo:     "BATCH003",
					MaterialCode: "MAT003",
					Quantity:    5,
					ConsumeTime: consumeTime,
				},
				UDI: &models.UDIReportRecord{
					BatchNo:    "BATCH003",
					ReportTime: udiTime,
					Quantity:   5,
				},
				HasHRP:      false,
				HasConsume:  true,
				HasUDI:      true,
			},
		},
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedConsume: make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	gaps := d.DetectGaps(result)
	found := false
	for _, gap := range gaps {
		if gap.GapType == models.GapType_ConsumeAfterUDI {
			found = true
			if gap.Severity != 2 {
				t.Errorf("expected severity 2 for ConsumeAfterUDI, got %d", gap.Severity)
			}
		}
	}
	if !found {
		t.Error("expected to find GapType_ConsumeAfterUDI gap")
	}
}

func TestDetectGaps_HRPUDIMismatch(t *testing.T) {
	d := NewDetector(7)

	hrpTime := time.Now().Add(-48 * time.Hour)
	result := &AlignResult{
		Triples: []*models.AlignedTriple{
			{
				HRP: &models.HRPRecord{
					BatchNo:      "BATCH004",
					MaterialCode: "MAT004",
					MaterialName: "测试物资4",
					Quantity:     100,
					InTime:       hrpTime,
				},
				Consume: nil,
				UDI: &models.UDIReportRecord{
					BatchNo:    "BATCH004",
					ReportTime: hrpTime,
					Quantity:   60, // 差异40%，超过20%阈值
				},
				HasHRP:   true,
				HasConsume: false,
				HasUDI:   true,
			},
		},
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedConsume: make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	gaps := d.DetectGaps(result)
	found := false
	for _, gap := range gaps {
		if gap.GapType == models.GapType_HRPUDIMismatch {
			found = true
			if gap.Severity != 3 {
				t.Errorf("expected severity 3 for HRPUDIMismatch, got %d", gap.Severity)
			}
		}
	}
	if !found {
		t.Error("expected to find GapType_HRPUDIMismatch gap")
	}
}

func TestDetectGaps_HRPWithoutConsume(t *testing.T) {
	d := NewDetector(7)

	// 入库时间超过14天（2倍时间窗口）仍未消耗
	hrpTime := time.Now().Add(-20 * 24 * time.Hour)
	result := &AlignResult{
		Triples: []*models.AlignedTriple{
			{
				HRP: &models.HRPRecord{
					BatchNo:      "BATCH005",
					MaterialCode: "MAT005",
					MaterialName: "测试物资5",
					Quantity:     50,
					InTime:       hrpTime,
				},
				Consume: nil,
				UDI:     nil,
				HasHRP:   true,
				HasConsume: false,
				HasUDI:   false,
			},
		},
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedConsume: make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	gaps := d.DetectGaps(result)
	found := false
	for _, gap := range gaps {
		if gap.GapType == models.GapType_HRPWithoutConsume {
			found = true
			if gap.Severity != 2 {
				t.Errorf("expected severity 2 for HRPWithoutConsume, got %d", gap.Severity)
			}
		}
	}
	if !found {
		t.Error("expected to find GapType_HRPWithoutConsume gap")
	}
}

func TestDetectGaps_MultipleGapTypes(t *testing.T) {
	d := NewDetector(7)

	now := time.Now()
	result := &AlignResult{
		Triples: []*models.AlignedTriple{
			// 类型1: 有消耗无入库
			{
				HRP:        nil,
				Consume:    &models.ConsumeRecord{BatchNo: "B1", ConsumeTime: now.Add(-24 * time.Hour)},
				HasHRP:     false,
				HasConsume:  true,
			},
			// 类型2: 入库晚于消耗
			{
				HRP:        &models.HRPRecord{BatchNo: "B2", InTime: now},
				Consume:    &models.ConsumeRecord{BatchNo: "B2", ConsumeTime: now.Add(-48 * time.Hour)},
				HasHRP:     true,
				HasConsume:  true,
			},
		},
		UnmatchedConsume: []*models.ConsumeRecord{
			{BatchNo: "B3", ConsumeTime: now.Add(-72 * time.Hour)},
		},
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	gaps := d.DetectGaps(result)
	if len(gaps) < 2 {
		t.Errorf("expected at least 2 gaps, got %d", len(gaps))
	}
}

func TestGetStatistics(t *testing.T) {
	d := NewDetector(7)

	gaps := []*models.GapRecord{
		{GapType: models.GapType_ConsumeWithoutHRP},
		{GapType: models.GapType_ConsumeWithoutHRP},
		{GapType: models.GapType_HRPAfterConsume},
	}

	result := &AlignResult{
		TotalHRP:     10,
		TotalConsume: 20,
		TotalUDI:     15,
		MatchedCount: 5,
		UnmatchedHRP:    make([]*models.HRPRecord, 0),
		UnmatchedConsume: make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:    make([]*models.UDIReportRecord, 0),
	}

	stats := d.GetStatistics(gaps, result)

	if stats.TotalGaps != 3 {
		t.Errorf("expected TotalGaps=3, got %d", stats.TotalGaps)
	}
	if stats.ByType[models.GapType_ConsumeWithoutHRP] != 2 {
		t.Errorf("expected ByType[ConsumeWithoutHRP]=2, got %d", stats.ByType[models.GapType_ConsumeWithoutHRP])
	}
	if stats.TotalHRP != 10 {
		t.Errorf("expected TotalHRP=10, got %d", stats.TotalHRP)
	}
}

func TestGapTypeNames(t *testing.T) {
	names := models.GapTypeNames
	if names[models.GapType_ConsumeWithoutHRP] != "有消耗无入库报到" {
		t.Error("unexpected name for GapType_ConsumeWithoutHRP")
	}
	if names[models.GapType_HRPAfterConsume] != "入库晚于消耗" {
		t.Error("unexpected name for GapType_HRPAfterConsume")
	}
	if names[models.GapType_ConsumeAfterUDI] != "消耗晚于UDI报到" {
		t.Error("unexpected name for GapType_ConsumeAfterUDI")
	}
	if names[models.GapType_HRPUDIMismatch] != "入库与UDI数量不匹配" {
		t.Error("unexpected name for GapType_HRPUDIMismatch")
	}
	if names[models.GapType_HRPWithoutConsume] != "无消耗有入库" {
		t.Error("unexpected name for GapType_HRPWithoutConsume")
	}
}