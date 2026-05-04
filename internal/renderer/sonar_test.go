package renderer

import (
	"bytes"
	"strings"
	"testing"

	"udi-sonar-radar/internal/models"
)

func TestNewRadarChart(t *testing.T) {
	chart := NewRadarChart(30, 15, 12, 4)
	if chart.CenterX != 30 || chart.CenterY != 15 || chart.Radius != 12 || chart.Rings != 4 {
		t.Error("NewRadarChart values mismatch")
	}
}

func TestRadarChart_getAxisPoints(t *testing.T) {
	chart := NewRadarChart(30, 15, 12, 4)
	top, left, right := chart.getAxisPoints()

	// 验证三个轴端点存在
	if top.X == 0 && top.Y == 0 {
		t.Error("top point not set")
	}
	if left.X == 0 && left.Y == 0 {
		t.Error("left point not set")
	}
	if right.X == 0 && right.Y == 0 {
		t.Error("right point not set")
	}
}

func TestRadarChart_ringRadius(t *testing.T) {
	chart := NewRadarChart(30, 15, 12, 4)

	tests := []struct {
		ring   int
		expect int
	}{
		{1, 3},
		{2, 6},
		{3, 9},
		{4, 12},
	}

	for _, tt := range tests {
		got := chart.ringRadius(tt.ring)
		if got != tt.expect {
			t.Errorf("ringRadius(%d) = %d, want %d", tt.ring, got, tt.expect)
		}
	}
}

func TestRadarChart_DrawRadarBase(t *testing.T) {
	chart := NewRadarChart(30, 15, 12, 4)
	result := chart.DrawRadarBase()

	if result == "" {
		t.Error("DrawRadarBase returned empty string")
	}

	// 验证包含关键字符
	if !strings.Contains(result, "▲") {
		t.Error("DrawRadarBase missing top axis marker")
	}
	if !strings.Contains(result, "◄") {
		t.Error("DrawRadarBase missing left axis marker")
	}
	if !strings.Contains(result, "►") {
		t.Error("DrawRadarBase missing right axis marker")
	}
}

func TestRadarChart_getGapSector(t *testing.T) {
	chart := NewRadarChart(30, 15, 12, 4)

	tests := []struct {
		gapType models.GapType
		expect  string
	}{
		{models.GapType_HRPAfterConsume, "hrp"},
		{models.GapType_HRPWithoutConsume, "hrp"},
		{models.GapType_ConsumeWithoutHRP, "consume"},
		{models.GapType_ConsumeAfterUDI, "consume"},
		{models.GapType_HRPUDIMismatch, "udi"},
	}

	for _, tt := range tests {
		gap := &models.GapRecord{GapType: tt.gapType}
		got := chart.getGapSector(gap)
		if got != tt.expect {
			t.Errorf("getGapSector(%v) = %s, want %s", tt.gapType, got, tt.expect)
		}
	}
}

func TestRadarChart_DrawBlindSpot(t *testing.T) {
	chart := NewRadarChart(30, 15, 12, 4)

	// 测试空断点列表
	gaps := []*models.GapRecord{}
	result := chart.DrawBlindSpot(gaps)
	if result == "" {
		t.Error("DrawBlindSpot returned empty for no gaps")
	}

	// 验证包含正常覆盖提示
	if !strings.Contains(result, "覆盖正常") {
		t.Error("DrawBlindSpot missing normal coverage indication")
	}

	// 测试有断点的情况
	gaps = []*models.GapRecord{
		{GapType: models.GapType_ConsumeWithoutHRP, Severity: 3},
		{GapType: models.GapType_HRPAfterConsume, Severity: 5},
	}
	result = chart.DrawBlindSpot(gaps)
	if !strings.Contains(result, "⚠") {
		t.Error("DrawBlindSpot missing warning markers for gaps")
	}
}

func TestRadarChart_Render(t *testing.T) {
	chart := NewRadarChart(30, 15, 12, 4)

	// 测试无断点渲染
	gaps := []*models.GapRecord{}
	result := chart.Render(gaps)

	if result == "" {
		t.Error("Render returned empty string")
	}

	if !strings.Contains(result, "UDI 追溯声纳雷达图") {
		t.Error("Render missing title")
	}

	// 验证输出可写入bytes.Buffer（无损）
	buf := bytes.NewBufferString(result)
	if buf.Len() == 0 {
		t.Error("Render output to bytes.Buffer failed")
	}
}

func TestSinAndCos(t *testing.T) {
	// 测试sin(0) ≈ 0
	if abs(sin(0)) > 0.001 {
		t.Error("sin(0) should be ~0")
	}

	// 测试sin(π/2) ≈ 1
	if abs(sin(3.14159/2) - 1) > 0.01 {
		t.Error("sin(π/2) should be ~1")
	}

	// 测试cos(0) ≈ 1
	if abs(cos(0) - 1) > 0.01 {
		t.Error("cos(0) should be ~1")
	}

	// 测试cos(π) ≈ -1
	if abs(cos(3.14159) + 1) > 0.01 {
		t.Error("cos(π) should be ~-1")
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}