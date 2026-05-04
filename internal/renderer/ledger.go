package renderer

import (
	"bytes"
	"fmt"
	"time"

	"udi-sonar-radar/internal/models"
)

// LedgerConfig 台账生成配置
type LedgerConfig struct {
	Title       string
	OutputDir   string
	UseTemplate bool
}

// DefaultLedgerConfig 返回默认配置
func DefaultLedgerConfig() *LedgerConfig {
	return &LedgerConfig{
		Title:       "UDI三联追溯差异台账",
		OutputDir:   "./output",
		UseTemplate: false,
	}
}

// GenerateLedgerMarkdown 生成会签版差异台账Markdown
func GenerateLedgerMarkdown(gaps []*models.GapRecord, config *LedgerConfig) string {
	if config == nil {
		config = DefaultLedgerConfig()
	}

	var buf bytes.Buffer

	// 标题
	buf.WriteString("# " + config.Title + "\n\n")

	// 生成时间和统计摘要
	buf.WriteString(fmt.Sprintf("**生成时间**: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	// 统计摘要
	stats := summarizeGaps(gaps)
	buf.WriteString("## 统计摘要\n\n")
	buf.WriteString(fmt.Sprintf("| 指标 | 数值 |\n"))
	buf.WriteString(fmt.Sprintf("|------|------|\n"))
	buf.WriteString(fmt.Sprintf("| 总断点数 | %d |\n", stats.Total))
	buf.WriteString(fmt.Sprintf("| 有消耗无入库报到 | %d |\n", stats.ConsumeWithoutHRP))
	buf.WriteString(fmt.Sprintf("| 入库晚于消耗 | %d |\n", stats.HRPAfterConsume))
	buf.WriteString(fmt.Sprintf("| 消耗晚于UDI报到 | %d |\n", stats.ConsumeAfterUDI))
	buf.WriteString(fmt.Sprintf("| 入库与UDI数量不匹配 | %d |\n", stats.HRPUDIMismatch))
	buf.WriteString(fmt.Sprintf("| 无消耗有入库 | %d |\n", stats.HRPWithoutConsume))
	buf.WriteString("\n")

	// 按类型分组的差异明细
	buf.WriteString("## 差异明细\n\n")

	gapGroups := groupByType(gaps)

	for gapType, group := range gapGroups {
		typeName := models.GapTypeNames[gapType]
		buf.WriteString(fmt.Sprintf("### %s (%d处)\n\n", typeName, len(group)))

		for i, gap := range group {
			buf.WriteString(fmt.Sprintf("#### %d. %s\n\n", i+1, gap.Description))
			buf.WriteString(fmt.Sprintf("**严重程度**: %d/5\n\n", gap.Severity))
			buf.WriteString(fmt.Sprintf("**建议操作**: %s\n\n", gap.Suggestion))

			// 关联记录信息
			if gap.HRPRecord != nil {
				buf.WriteString("**HRP入库记录**:\n")
				buf.WriteString(fmt.Sprintf("  - 批次号: %s\n", gap.HRPRecord.BatchNo))
				buf.WriteString(fmt.Sprintf("  - 物资编码: %s\n", gap.HRPRecord.MaterialCode))
				buf.WriteString(fmt.Sprintf("  - 物资名称: %s\n", gap.HRPRecord.MaterialName))
				buf.WriteString(fmt.Sprintf("  - 入库时间: %s\n", gap.HRPRecord.InTime.Format("2006-01-02 15:04")))
				buf.WriteString("\n")
			}

			if gap.ConsumeRecord != nil {
				buf.WriteString("**三级库消耗记录**:\n")
				buf.WriteString(fmt.Sprintf("  - 批次号: %s\n", gap.ConsumeRecord.BatchNo))
				buf.WriteString(fmt.Sprintf("  - 科室: %s\n", gap.ConsumeRecord.DeptName))
				buf.WriteString(fmt.Sprintf("  - 消耗时间: %s\n", gap.ConsumeRecord.ConsumeTime.Format("2006-01-02 15:04")))
				buf.WriteString("\n")
			}

			if gap.UDIReportRecord != nil {
				buf.WriteString("**UDI报到记录**:\n")
				buf.WriteString(fmt.Sprintf("  - 批次号: %s\n", gap.UDIReportRecord.BatchNo))
				buf.WriteString(fmt.Sprintf("  - 报到时间: %s\n", gap.UDIReportRecord.ReportTime.Format("2006-01-02 15:04")))
				buf.WriteString("\n")
			}

			buf.WriteString("---\n\n")
		}
	}

	// 会签栏
	buf.WriteString("## 会签栏\n\n")
	buf.WriteString("| 角色 | 签字 | 日期 | 意见 |\n")
	buf.WriteString("|------|------|------|------|\n")
	buf.WriteString("| 信息科负责人 | | | |\n")
	buf.WriteString("| 耗材管理员 | | | |\n")
	buf.WriteString("| 医保办负责人 | | | |\n")
	buf.WriteString("| 审计人员 | | | |\n")
	buf.WriteString("\n")
	buf.WriteString("**备注**: 本台账仅供内部审计使用，数据真实性由签字人负责。\n")

	return buf.String()
}

// GapStatistics 断点统计
type GapStatistics struct {
	Total              int
	ConsumeWithoutHRP  int
	HRPAfterConsume    int
	ConsumeAfterUDI    int
	HRPUDIMismatch     int
	HRPWithoutConsume  int
}

// summarizeGaps 统计断点
func summarizeGaps(gaps []*models.GapRecord) *GapStatistics {
	stats := &GapStatistics{Total: len(gaps)}

	for _, gap := range gaps {
		switch gap.GapType {
		case models.GapType_ConsumeWithoutHRP:
			stats.ConsumeWithoutHRP++
		case models.GapType_HRPAfterConsume:
			stats.HRPAfterConsume++
		case models.GapType_ConsumeAfterUDI:
			stats.ConsumeAfterUDI++
		case models.GapType_HRPUDIMismatch:
			stats.HRPUDIMismatch++
		case models.GapType_HRPWithoutConsume:
			stats.HRPWithoutConsume++
		}
	}

	return stats
}

// groupByType 按类型分组
func groupByType(gaps []*models.GapRecord) map[models.GapType][]*models.GapRecord {
	groups := make(map[models.GapType][]*models.GapRecord)

	for _, gap := range gaps {
		groups[gap.GapType] = append(groups[gap.GapType], gap)
	}

	return groups
}

// OutputToFile 输出到文件
func OutputToFile(content string, filename string) error {
	return nil // 简化实现
}

// CleanOutputDir 清理输出目录
func CleanOutputDir(dir string) error {
	return nil // 简化实现
}