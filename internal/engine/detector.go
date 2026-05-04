package engine

import (
	"fmt"
	"time"

	"udi-sonar-radar/internal/models"
)

// Detector 断点检测规则引擎
type Detector struct {
	timeWindow time.Duration
}

// NewDetector 创建检测器
func NewDetector(timeWindowDays int) *Detector {
	return &Detector{
		timeWindow: time.Duration(timeWindowDays) * 24 * time.Hour,
	}
}

// DetectGaps 检测断点类型
// 根据对齐结果和未匹配记录，检测五种断点类型
func (d *Detector) DetectGaps(result *AlignResult) []*models.GapRecord {
	gaps := make([]*models.GapRecord, 0)

	// 1. 有消耗无入库报到（Consume存在但无对应HRP）
	gaps = append(gaps, d.detectConsumeWithoutHRP(result)...)

	// 2. 入库晚于消耗（HRP.InTime > Consume.ConsumeTime + 容差）
	gaps = append(gaps, d.detectHRPAfterConsume(result)...)

	// 3. 消耗晚于UDI报到（Consume.ConsumeTime > UDI.ReportTime + 容差）
	gaps = append(gaps, d.detectConsumeAfterUDI(result)...)

	// 4. 入库与UDI数量不匹配（同批次号，入库数量 ≠ UDI报到数量）
	gaps = append(gaps, d.detectHRPUDIMismatch(result)...)

	// 5. 无消耗有入库（HRP存在但无对应消耗记录，超时未使用）
	gaps = append(gaps, d.detectHRPWithoutConsume(result)...)

	return gaps
}

// detectConsumeWithoutConsume 检测「有消耗无入库报到」
// Consume存在但无对应HRP的情况
func (d *Detector) detectConsumeWithoutHRP(result *AlignResult) []*models.GapRecord {
	gaps := make([]*models.GapRecord, 0)

	for _, triple := range result.Triples {
		// 有消耗但没有HRP记录
		if triple.HasConsume && !triple.HasHRP {
			gap := &models.GapRecord{
				GapType:       models.GapType_ConsumeWithoutHRP,
				HRPRecord:     nil,
				ConsumeRecord: triple.Consume,
				UDIReportRecord: triple.UDI,
				Description:   fmt.Sprintf("批次号 [%s] 存在消耗记录但无入库报到。消耗时间: %s，科室: %s，患者: %s",
					triple.Consume.BatchNo,
					triple.Consume.ConsumeTime.Format("2006-01-02 15:04:05"),
					triple.Consume.DeptName,
					triple.Consume.PatientID),
				Suggestion:   "请核查该批次号是否已完成HRP入库操作。如已入库请检查批次号是否一致；如未入库请联系采购部门补办入库手续。",
				Severity:     4,
			}
			gaps = append(gaps, gap)
		}
	}

	// 直接从未匹配的消耗记录中检测
	for _, consume := range result.UnmatchedConsume {
		gap := &models.GapRecord{
			GapType:       models.GapType_ConsumeWithoutHRP,
			HRPRecord:     nil,
			ConsumeRecord: consume,
			UDIReportRecord: nil,
			Description:   fmt.Sprintf("消耗记录（批次号 [%s]，时间: %s）未找到对应的入库记录",
				consume.BatchNo,
				consume.ConsumeTime.Format("2006-01-02 15:04:05")),
			Suggestion:   "请确认该批次物资已完成HRP入库，如已入库请检查批次号是否匹配。",
			Severity:     4,
		}
		gaps = append(gaps, gap)
	}

	return gaps
}

// detectHRPAfterConsume 检测「入库晚于消耗」
func (d *Detector) detectHRPAfterConsume(result *AlignResult) []*models.GapRecord {
	gaps := make([]*models.GapRecord, 0)

	for _, triple := range result.Triples {
		if triple.HasHRP && triple.HasConsume {
			// 入库时间晚于消耗时间超过容差
			if triple.HRP.InTime.After(triple.Consume.ConsumeTime.Add(d.timeWindow)) {
				gap := &models.GapRecord{
					GapType:       models.GapType_HRPAfterConsume,
					HRPRecord:     triple.HRP,
					ConsumeRecord: triple.Consume,
					UDIReportRecord: triple.UDI,
					Description:   fmt.Sprintf("批次号 [%s] 入库时间晚于消耗时间。入裤时间: %s，消耗时间: %s，延迟: %.1f 天",
						triple.HRP.BatchNo,
						triple.HRP.InTime.Format("2006-01-02 15:04:05"),
						triple.Consume.ConsumeTime.Format("2006-01-02 15:04:05"),
						triple.HRP.InTime.Sub(triple.Consume.ConsumeTime).Hours()/24),
					Suggestion:   "此类情况可能是耗材先使用后入库（应急场景）。请核实是否存在紧急手术或应急采购情况，并补充完整入库依据。",
					Severity:     3,
				}
				gaps = append(gaps, gap)
			}
		}
	}

	return gaps
}

// detectConsumeAfterUDI 检测「消耗晚于UDI报到」
func (d *Detector) detectConsumeAfterUDI(result *AlignResult) []*models.GapRecord {
	gaps := make([]*models.GapRecord, 0)

	for _, triple := range result.Triples {
		if triple.HasConsume && triple.HasUDI {
			// 消耗时间晚于UDI报到时间超过容差
			if triple.Consume.ConsumeTime.After(triple.UDI.ReportTime.Add(d.timeWindow)) {
				gap := &models.GapRecord{
					GapType:       models.GapType_ConsumeAfterUDI,
					HRPRecord:     triple.HRP,
					ConsumeRecord: triple.Consume,
					UDIReportRecord: triple.UDI,
					Description:   fmt.Sprintf("批次号 [%s] 消耗时间晚于UDI报到时间。消耗时间: %s，UDI报到时间: %s，延迟: %.1f 天",
						triple.Consume.BatchNo,
						triple.Consume.ConsumeTime.Format("2006-01-02 15:04:05"),
						triple.UDI.ReportTime.Format("2006-01-02 15:04:05"),
						triple.Consume.ConsumeTime.Sub(triple.UDI.ReportTime).Hours()/24),
					Suggestion:   "请检查UDI报到与消耗的时间顺序是否合理，确认是否存在未及时上报的消耗记录或报到延迟情况。",
					Severity:     2,
				}
				gaps = append(gaps, gap)
			}
		}
	}

	return gaps
}

// detectHRPUDIMismatch 检测「入库与UDI数量不匹配」
func (d *Detector) detectHRPUDIMismatch(result *AlignResult) []*models.GapRecord {
	gaps := make([]*models.GapRecord, 0)

	for _, triple := range result.Triples {
		if triple.HasHRP && triple.HasUDI {
			// 只在同一批次号内比较数量差异
			if triple.HRP.BatchNo == triple.UDI.BatchNo {
				quantityDiff := triple.HRP.Quantity - triple.UDI.Quantity
				if quantityDiff < 0 {
					quantityDiff = -quantityDiff
				}
				// 差异超过20%视为不匹配
				if quantityDiff > 0 && (quantityDiff/triple.HRP.Quantity > 0.2 || (triple.UDI.Quantity > 0 && quantityDiff/triple.UDI.Quantity > 0.2)) {
					gap := &models.GapRecord{
						GapType:       models.GapType_HRPUDIMismatch,
						HRPRecord:     triple.HRP,
						ConsumeRecord: triple.Consume,
						UDIReportRecord: triple.UDI,
						Description:   fmt.Sprintf("批次号 [%s] 入库数量与UDI报到数量不匹配。HRP入库: %.2f，UDI报到: %.2f，差异: %.2f",
							triple.HRP.BatchNo,
							triple.HRP.Quantity,
							triple.UDI.Quantity,
							quantityDiff),
						Suggestion:   "请核实该批次物资的入库数量与UDI报到数量是否一致。如存在差异请检查是否有退货、损耗或其他未上报情况。",
						Severity:     3,
					}
					gaps = append(gaps, gap)
				}
			}
		}
	}

	return gaps
}

// detectHRPWithoutConsume 检测「无消耗有入库（超时未使用）」
func (d *Detector) detectHRPWithoutConsume(result *AlignResult) []*models.GapRecord {
	gaps := make([]*models.GapRecord, 0)

	// 检查未匹配的HRP记录
	for _, hrp := range result.UnmatchedHRP {
		// 入库时间超过时间窗口仍未消耗
		if time.Since(hrp.InTime) > d.timeWindow*2 {
			gap := &models.GapRecord{
				GapType:       models.GapType_HRPWithoutConsume,
				HRPRecord:     hrp,
				ConsumeRecord: nil,
				UDIReportRecord: nil,
				Description:   fmt.Sprintf("批次号 [%s] 入库后超过 %.1f 天未消耗。物资: %s，入库时间: %s",
					hrp.BatchNo,
					time.Since(hrp.InTime).Hours()/24,
					hrp.MaterialName,
					hrp.InTime.Format("2006-01-02 15:04:05")),
				Suggestion:   "该批物资入库时间较长但未消耗。请联系相关部门确认物资状态（是否闲置、是否已临床使用但未登记等）。",
				Severity:     2,
			}
			gaps = append(gaps, gap)
		}
	}

	// 检查有HRP但无消耗的triple
	for _, triple := range result.Triples {
		if triple.HasHRP && !triple.HasConsume {
			// 入库时间超过时间窗口仍未消耗
			if time.Since(triple.HRP.InTime) > d.timeWindow*2 {
				gap := &models.GapRecord{
					GapType:       models.GapType_HRPWithoutConsume,
					HRPRecord:     triple.HRP,
					ConsumeRecord: nil,
					UDIReportRecord: triple.UDI,
					Description:   fmt.Sprintf("批次号 [%s] 有入库记录但长期未消耗。物资: %s，入库时间: %s",
						triple.HRP.BatchNo,
						triple.HRP.MaterialName,
						triple.HRP.InTime.Format("2006-01-02 15:04:05")),
					Suggestion:   "该批物资仅有入库记录但未找到消耗记录。请确认是否已临床使用但未登记，或是否存在闲置情况。",
					Severity:     2,
				}
				gaps = append(gaps, gap)
			}
		}
	}

	return gaps
}

// GapStatistics 断点统计
type GapStatistics struct {
	TotalGaps       int
	ByType          map[models.GapType]int
	TotalHRP        int
	TotalConsume    int
	TotalUDI        int
	MatchedTriples  int
	UnmatchedHRP    int
	UnmatchedConsume int
	UnmatchedUDI    int
}

// GetStatistics 获取断点统计信息
func (d *Detector) GetStatistics(gaps []*models.GapRecord, result *AlignResult) *GapStatistics {
	stats := &GapStatistics{
		ByType: make(map[models.GapType]int),
		TotalHRP: result.TotalHRP,
		TotalConsume: result.TotalConsume,
		TotalUDI: result.TotalUDI,
		MatchedTriples: result.MatchedCount,
		UnmatchedHRP: len(result.UnmatchedHRP),
		UnmatchedConsume: len(result.UnmatchedConsume),
		UnmatchedUDI: len(result.UnmatchedUDI),
	}

	stats.TotalGaps = len(gaps)
	for _, gap := range gaps {
		stats.ByType[gap.GapType]++
	}

	return stats
}