package engine

import (
	"testing"
	"time"

	"udi-sonar-radar/internal/models"
)

func TestNewAligner(t *testing.T) {
	aligner := NewAligner(7)
	if aligner.TimeWindowDays != 7 {
		t.Errorf("期望 TimeWindowDays 为 7，实际为 %d", aligner.TimeWindowDays)
	}
	if aligner.timeWindow != 7*24*time.Hour {
		t.Errorf("期望 timeWindow 为 168小时，实际为 %v", aligner.timeWindow)
	}
}

func TestAlign_EmptyInput(t *testing.T) {
	aligner := NewAligner(7)
	result := aligner.Align(nil, nil, nil)

	if result.TotalHRP != 0 {
		t.Errorf("期望 TotalHRP 为 0，实际为 %d", result.TotalHRP)
	}
	if result.TotalConsume != 0 {
		t.Errorf("期望 TotalConsume 为 0，实际为 %d", result.TotalConsume)
	}
	if result.TotalUDI != 0 {
		t.Errorf("期望 TotalUDI 为 0，实际为 %d", result.TotalUDI)
	}
	if len(result.Triples) != 0 {
		t.Errorf("期望 Triples 为空，实际有 %d 条", len(result.Triples))
	}
}

func TestAlign_FullyMatched(t *testing.T) {
	aligner := NewAligner(7)
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.Local)

	hrpRecords := []*models.HRPRecord{
		{BatchNo: "B001", MaterialCode: "M001", InTime: baseTime},
	}
	consumeRecords := []*models.ConsumeRecord{
		{BatchNo: "B001", MaterialCode: "M001", ConsumeTime: baseTime.Add(1 * time.Hour)},
	}
	udiRecords := []*models.UDIReportRecord{
		{BatchNo: "B001", MaterialCode: "M001", ReportTime: baseTime.Add(30 * time.Minute)},
	}

	result := aligner.Align(hrpRecords, consumeRecords, udiRecords)

	if result.TotalHRP != 1 {
		t.Errorf("期望 TotalHRP 为 1，实际为 %d", result.TotalHRP)
	}
	if result.TotalConsume != 1 {
		t.Errorf("期望 TotalConsume 为 1，实际为 %d", result.TotalConsume)
	}
	if result.TotalUDI != 1 {
		t.Errorf("期望 TotalUDI 为 1，实际为 %d", result.TotalUDI)
	}
	if len(result.Triples) != 1 {
		t.Errorf("期望 Triples 为 1，实际为 %d", len(result.Triples))
	}
	if len(result.UnmatchedHRP) != 0 {
		t.Errorf("期望 UnmatchedHRP 为空，实际有 %d 条", len(result.UnmatchedHRP))
	}
	if len(result.UnmatchedConsume) != 0 {
		t.Errorf("期望 UnmatchedConsume 为空，实际有 %d 条", len(result.UnmatchedConsume))
	}
	if len(result.UnmatchedUDI) != 0 {
		t.Errorf("期望 UnmatchedUDI 为空，实际有 %d 条", len(result.UnmatchedUDI))
	}

	// 验证 triple 内容
	triple := result.Triples[0]
	if !triple.HasHRP || triple.HRP == nil {
		t.Error("期望 triple.HasHRP 为 true")
	}
	if !triple.HasConsume || triple.Consume == nil {
		t.Error("期望 triple.HasConsume 为 true")
	}
	if !triple.HasUDI || triple.UDI == nil {
		t.Error("期望 triple.HasUDI 为 true")
	}
}

func TestAlign_PartialMatch(t *testing.T) {
	aligner := NewAligner(7)
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.Local)

	hrpRecords := []*models.HRPRecord{
		{BatchNo: "B001", MaterialCode: "M001", InTime: baseTime},
	}
	consumeRecords := []*models.ConsumeRecord{
		// 无批次号，无法匹配
		{BatchNo: "", MaterialCode: "M001", ConsumeTime: baseTime.Add(1 * time.Hour)},
	}
	udiRecords := []*models.UDIReportRecord{
		{BatchNo: "B001", MaterialCode: "M001", ReportTime: baseTime.Add(30 * time.Minute)},
	}

	result := aligner.Align(hrpRecords, consumeRecords, udiRecords)

	if len(result.Triples) != 1 {
		t.Errorf("期望有 1 个 triple（UDI匹配），实际为 %d", len(result.Triples))
	}
	if len(result.UnmatchedConsume) != 1 {
		t.Errorf("期望 1 条未匹配消耗，实际为 %d", len(result.UnmatchedConsume))
	}
}

func TestAlign_TimeWindowBoundary(t *testing.T) {
	aligner := NewAligner(7) // 7天窗口
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.Local)

	testCases := []struct {
		name           string
		hrpTime        time.Time
		consumeTime    time.Time
		expectMatched  bool
	}{
		{
			name:          "正好在窗口边界（+7天）",
			hrpTime:       baseTime,
			consumeTime:   baseTime.Add(7 * 24 * time.Hour),
			expectMatched: true,
		},
		{
			name:          "超出窗口1天",
			hrpTime:       baseTime,
			consumeTime:   baseTime.Add(8 * 24 * time.Hour),
			expectMatched: false,
		},
		{
			name:          "在窗口内（3天）",
			hrpTime:       baseTime,
			consumeTime:   baseTime.Add(3 * 24 * time.Hour),
			expectMatched: true,
		},
		{
			name:          "早于入库时间但在窗口内（-3天）",
			hrpTime:       baseTime,
			consumeTime:   baseTime.Add(-3 * 24 * time.Hour),
			expectMatched: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			hrpRecords := []*models.HRPRecord{
				{BatchNo: "B001", MaterialCode: "M001", InTime: tc.hrpTime},
			}
			consumeRecords := []*models.ConsumeRecord{
				{BatchNo: "B001", MaterialCode: "M001", ConsumeTime: tc.consumeTime},
			}

			result := aligner.Align(hrpRecords, consumeRecords, nil)

			if tc.expectMatched {
				if len(result.Triples) != 1 {
					t.Errorf("期望匹配，实际 triples 数量为 %d", len(result.Triples))
				}
				if len(result.UnmatchedConsume) != 0 {
					t.Errorf("期望消耗已匹配，实际未匹配数量为 %d", len(result.UnmatchedConsume))
				}
			} else {
				if len(result.Triples) != 0 {
					t.Errorf("期望不匹配，实际 triples 数量为 %d", len(result.Triples))
				}
				if len(result.UnmatchedConsume) != 1 {
					t.Errorf("期望消耗未匹配，实际未匹配数量为 %d", len(result.UnmatchedConsume))
				}
			}
		})
	}
}

func TestAlign_MaterialCodeMismatch(t *testing.T) {
	aligner := NewAligner(7)
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.Local)

	hrpRecords := []*models.HRPRecord{
		{BatchNo: "B001", MaterialCode: "M001", InTime: baseTime},
	}
	consumeRecords := []*models.ConsumeRecord{
		// 同批次号但物资编码不同
		{BatchNo: "B001", MaterialCode: "M002", ConsumeTime: baseTime.Add(1 * time.Hour)},
	}

	result := aligner.Align(hrpRecords, consumeRecords, nil)

	// 物资编码不匹配，不应创建 triple
	if len(result.Triples) != 0 {
		t.Errorf("期望 0 个 triples（物资编码不匹配），实际为 %d", len(result.Triples))
	}
	if len(result.UnmatchedConsume) != 1 {
		t.Errorf("期望 1 条未匹配消耗，实际为 %d", len(result.UnmatchedConsume))
	}
}

func TestAlign_MultipleRecordsSameBatch(t *testing.T) {
	aligner := NewAligner(7)
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.Local)

	hrpRecords := []*models.HRPRecord{
		{BatchNo: "B001", MaterialCode: "M001", InTime: baseTime},
		{BatchNo: "B001", MaterialCode: "M001", InTime: baseTime.Add(2 * time.Hour)},
	}
	consumeRecords := []*models.ConsumeRecord{
		{BatchNo: "B001", MaterialCode: "M001", ConsumeTime: baseTime.Add(1 * time.Hour)},
		{BatchNo: "B001", MaterialCode: "M001", ConsumeTime: baseTime.Add(3 * time.Hour)},
	}

	result := aligner.Align(hrpRecords, consumeRecords, nil)

	// 应该创建 2 个 triples（每个 HRP 匹配一个 consume）
	if len(result.Triples) != 2 {
		t.Errorf("期望 2 个 triples，实际为 %d", len(result.Triples))
	}
}

func TestAlign_UDIMatching(t *testing.T) {
	aligner := NewAligner(7)
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.Local)

	// 只有 UDI 报到记录，没有 HRP 入库
	udiRecords := []*models.UDIReportRecord{
		{BatchNo: "B001", MaterialCode: "M001", ReportTime: baseTime},
	}

	result := aligner.Align(nil, nil, udiRecords)

	// 应该有空 triple（只有 UDI）
	if len(result.Triples) != 1 {
		t.Errorf("期望 1 个 triple（仅 UDI），实际为 %d", len(result.Triples))
	}
	if result.Triples[0].HasUDI != true {
		t.Error("期望 triple.HasUDI 为 true")
	}
	if result.Triples[0].HasHRP != false {
		t.Error("期望 triple.HasHRP 为 false")
	}
}

func TestAlign_BuildIndexes(t *testing.T) {
	aligner := NewAligner(7)

	hrpRecords := []*models.HRPRecord{
		{BatchNo: "B001", MaterialCode: "M001"},
		{BatchNo: "B002", MaterialCode: "M002"},
		{BatchNo: "", MaterialCode: "M003"}, // 空批次号
	}

	index := aligner.buildHRPIndex(hrpRecords)

	if len(index["B001"]) != 1 {
		t.Errorf("期望 B001 有 1 条，实际为 %d", len(index["B001"]))
	}
	if len(index["B002"]) != 1 {
		t.Errorf("期望 B002 有 1 条，实际为 %d", len(index["B002"]))
	}
	if len(index[""]) != 1 {
		t.Errorf("期望空批次号有 1 条，实际为 %d", len(index[""]))
	}
}

func TestAlign_MergeBatchKeys(t *testing.T) {
	aligner := NewAligner(7)

	hrp := map[string][]*models.HRPRecord{
		"B001": nil,
		"B003": nil,
	}
	consume := map[string][]*models.ConsumeRecord{
		"B001": nil,
		"B002": nil,
	}
	udi := map[string][]*models.UDIReportRecord{
		"B002": nil,
		"B003": nil,
	}

	batches := aligner.mergeBatchKeys(hrp, consume, udi)

	if len(batches) != 3 {
		t.Errorf("期望 3 个批次号，实际为 %d", len(batches))
	}

	// 验证排序
	expected := []string{"B001", "B002", "B003"}
	for i, exp := range expected {
		if batches[i] != exp {
			t.Errorf("期望批次号[%d]为 %s，实际为 %s", i, exp, batches[i])
		}
	}
}

func TestValidateAlignedTriple(t *testing.T) {
	aligner := NewAligner(7)
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.Local)

	testCases := []struct {
		name        string
		triple      *models.AlignedTriple
		expectError bool
	}{
		{
			name: "有效 triple",
			triple: &models.AlignedTriple{
				HRP:        &models.HRPRecord{BatchNo: "B001", InTime: baseTime},
				Consume:    &models.ConsumeRecord{ConsumeTime: baseTime.Add(1 * time.Hour)},
				HasHRP:     true,
				HasConsume: true,
			},
			expectError: false,
		},
		{
			name: "HasHRP 为 true 但 HRP 为 nil",
			triple: &models.AlignedTriple{
				HasHRP:     true,
				HasConsume: false,
			},
			expectError: true,
		},
		{
			name: "消耗时间早于入库时间超过窗口",
			triple: &models.AlignedTriple{
				HRP:        &models.HRPRecord{BatchNo: "B001", InTime: baseTime},
				Consume:    &models.ConsumeRecord{ConsumeTime: baseTime.Add(-8 * 24 * time.Hour)}, // 早于8天
				HasHRP:     true,
				HasConsume: true,
			},
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := aligner.ValidateAlignedTriple(tc.triple)
			if tc.expectError && err == nil {
				t.Error("期望有错误，实际为 nil")
			}
			if !tc.expectError && err != nil {
				t.Errorf("期望无错误，实际为 %v", err)
			}
		})
	}
}
