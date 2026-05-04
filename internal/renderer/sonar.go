package renderer

import (
	"bytes"
	"fmt"
	"math"

	"udi-sonar-radar/internal/models"
)

// RadarChart 声纳雷达图
type RadarChart struct {
	CenterX int
	CenterY int
	Radius  int
	Rings   int
}

// NewRadarChart 创建雷达图
func NewRadarChart(centerX, centerY, radius, rings int) *RadarChart {
	return &RadarChart{
		CenterX: centerX,
		CenterY: centerY,
		Radius:  radius,
		Rings:   rings,
	}
}

// Point 代表雷达图上的一个点
type Point struct {
	X int
	Y int
}

// DrawRadarBase 绘制雷达图底座（同心圆+十字轴）
func (r *RadarChart) DrawRadarBase() string {
	var buf bytes.Buffer

	// 使用固定尺寸的画布
	const width = 80
	const height = 25

	// 创建2D网格
	grid := make([][]string, height)
	for i := range grid {
		grid[i] = make([]string, width)
		for j := range grid[i] {
			grid[i][j] = " "
		}
	}

	// 同心圆参数
	centerX := width / 2
	centerY := height / 2
	radius := 10
	ringStep := radius / r.Rings

	// 绘制同心圆
	for ring := 1; ring <= r.Rings; ring++ {
		rr := ringStep * ring
		for angle := 0; angle < 360; angle += 3 {
			rad := float64(angle) * math.Pi / 180
			x := centerX + int(float64(rr)*math.Sin(rad))
			y := centerY - int(float64(rr)*math.Cos(rad))
			if x >= 0 && x < width && y >= 0 && y < height {
				if ring == r.Rings {
					grid[y][x] = "+"
				} else {
					grid[y][x] = "."
				}
			}
		}
	}

	// 绘制十字轴
	// 垂直轴
	for y := 0; y < height; y++ {
		grid[y][centerX] = "|"
	}
	// 左斜线
	for i := 0; i <= radius; i++ {
		x := centerX - i
		y := centerY - i
		if y >= 0 && y < height && x >= 0 && x < width {
			grid[y][x] = "\\"
		}
	}
	// 右斜线
	for i := 0; i <= radius; i++ {
		x := centerX + i
		y := centerY - i
		if y >= 0 && y < height && x >= 0 && x < width {
			grid[y][x] = "/"
		}
	}

	// 轴端点标记
	if centerY-radius >= 0 && centerY-radius < height {
		grid[centerY-radius][centerX] = "▲"
	}
	if centerY+radius/2 < height && centerX-radius >= 0 {
		grid[centerY+radius/2][centerX-radius] = "◄"
	}
	if centerY+radius/2 < height && centerX+radius < width {
		grid[centerY+radius/2][centerX+radius] = "►"
	}

	// 生成字符串
	for _, row := range grid {
		for _, ch := range row {
			buf.WriteString(ch)
		}
		buf.WriteString("\n")
	}

	return buf.String()
}

// DrawBlindSpot 绘制盲区（断点）
func (r *RadarChart) DrawBlindSpot(gaps []*models.GapRecord) string {
	var buf bytes.Buffer

	// 扇区角度定义
	// 上方: HRP入库
	// 左下方: 消耗
	// 右下方: UDI

	sectorGaps := make(map[string][]*models.GapRecord)
	for _, gap := range gaps {
		sector := r.getGapSector(gap)
		sectorGaps[sector] = append(sectorGaps[sector], gap)
	}

	buf.WriteString("\n")
	buf.WriteString("═══════════════════════════════════════════\n")
	buf.WriteString("              声纳雷达图 - 覆盖盲区\n")
	buf.WriteString("═══════════════════════════════════════════\n\n")

	buf.WriteString("                    [HRP]\n")
	buf.WriteString("                      ▲\n")
	buf.WriteString("                    ╱  ╲\n")
	buf.WriteString("                  ╱  ▓▓  ╲\n")
	buf.WriteString("      [UDI]◄   ─────────   ►[消耗]\n")
	buf.WriteString("\n")

	// 显示各轴盲区统计
	buf.WriteString("─── 各轴覆盖盲区统计 ───\n\n")

	if len(sectorGaps["hrp"]) > 0 {
		buf.WriteString("【HRP入库轴】发现以下断点:\n")
		for _, gap := range sectorGaps["hrp"] {
			buf.WriteString(fmt.Sprintf("  ⚠ %s\n", models.GapTypeNames[gap.GapType]))
		}
		buf.WriteString("\n")
	} else {
		buf.WriteString("【HRP入库轴】覆盖正常 ✓\n\n")
	}

	if len(sectorGaps["consume"]) > 0 {
		buf.WriteString("【三级库消耗轴】发现以下断点:\n")
		for _, gap := range sectorGaps["consume"] {
			buf.WriteString(fmt.Sprintf("  ⚠ %s\n", models.GapTypeNames[gap.GapType]))
		}
		buf.WriteString("\n")
	} else {
		buf.WriteString("【三级库消耗轴】覆盖正常 ✓\n\n")
	}

	if len(sectorGaps["udi"]) > 0 {
		buf.WriteString("【UDI报到轴】发现以下断点:\n")
		for _, gap := range sectorGaps["udi"] {
			buf.WriteString(fmt.Sprintf("  ⚠ %s\n", models.GapTypeNames[gap.GapType]))
		}
		buf.WriteString("\n")
	} else {
		buf.WriteString("【UDI报到轴】覆盖正常 ✓\n\n")
	}

	// 严重程度指示
	buf.WriteString("─── 严重程度 ───\n")
	severityCount := map[int]int{}
	for _, gap := range gaps {
		severityCount[gap.Severity]++
	}
	for sev := 5; sev >= 1; sev-- {
		if count := severityCount[sev]; count > 0 {
			bar := ""
			for i := 0; i < count; i++ {
				bar += "█"
			}
			buf.WriteString(fmt.Sprintf("  严重度%d: %s (%d处)\n", sev, bar, count))
		}
	}

	return buf.String()
}

// getGapSector 确定断点属于哪个扇区
func (r *RadarChart) getGapSector(gap *models.GapRecord) string {
	switch gap.GapType {
	case models.GapType_HRPAfterConsume, models.GapType_HRPWithoutConsume:
		return "hrp"
	case models.GapType_ConsumeWithoutHRP, models.GapType_ConsumeAfterUDI:
		return "consume"
	case models.GapType_HRPUDIMismatch:
		return "udi"
	}
	return "unknown"
}

// Render 输出完整雷达图
func (r *RadarChart) Render(gaps []*models.GapRecord) string {
	var buf bytes.Buffer
	buf.WriteString("\n")
	buf.WriteString("╔══════════════════════════════════════════╗\n")
	buf.WriteString("║        UDI 追溯声纳雷达图               ║\n")
	buf.WriteString("╚══════════════════════════════════════════╝\n\n")

	buf.WriteString(r.DrawRadarBase())
	buf.WriteString(r.DrawBlindSpot(gaps))

	buf.WriteString("\n轴间空白区越大 = 盲区越大 = 断点越严重\n")
	buf.WriteString("Legend: ▲=HRP入库 ◄=UDI报到 ►=三级库消耗\n")

	return buf.String()
}