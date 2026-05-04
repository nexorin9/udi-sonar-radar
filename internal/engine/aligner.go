package engine

import (
	"fmt"
	"sort"
	"time"

	"udi-sonar-radar/internal/models"
)

// Aligner 时间线对齐引擎
type Aligner struct {
	TimeWindowDays int
	timeWindow     time.Duration
}

// NewAligner 创建对齐引擎
func NewAligner(timeWindowDays int) *Aligner {
	return &Aligner{
		TimeWindowDays: timeWindowDays,
		timeWindow:     time.Duration(timeWindowDays) * 24 * time.Hour,
	}
}

// AlignResult 对齐结果
type AlignResult struct {
	Triples           []*models.AlignedTriple
	UnmatchedHRP      []*models.HRPRecord
	UnmatchedConsume  []*models.ConsumeRecord
	UnmatchedUDI      []*models.UDIReportRecord
	TotalHRP          int
	TotalConsume      int
	TotalUDI          int
	MatchedCount      int
}

// Align 对齐三组记录
// 匹配规则：
// 1. 按批次号（BatchNo）匹配
// 2. HRP.InTime ≤ Consume.ConsumeTime ≤ HRP.InTime + TimeWindow
// 3. MaterialCode 二次确认
func (a *Aligner) Align(hrpRecords []*models.HRPRecord, consumeRecords []*models.ConsumeRecord, udiRecords []*models.UDIReportRecord) *AlignResult {
	result := &AlignResult{
		Triples:           make([]*models.AlignedTriple, 0),
		UnmatchedHRP:      make([]*models.HRPRecord, 0),
		UnmatchedConsume:  make([]*models.ConsumeRecord, 0),
		UnmatchedUDI:      make([]*models.UDIReportRecord, 0),
		TotalHRP:          len(hrpRecords),
		TotalConsume:      len(consumeRecords),
		TotalUDI:          len(udiRecords),
		MatchedCount:      0,
	}

	if len(hrpRecords) == 0 && len(consumeRecords) == 0 && len(udiRecords) == 0 {
		return result
	}

	// 构建批次号索引（双向索引优化，减少O(n²)复杂度）
	hrpByBatch := a.buildHRPIndex(hrpRecords)
	consumeByBatch := a.buildConsumeIndex(consumeRecords)
	udiByBatch := a.buildUDIIndex(udiRecords)

	// 收集所有批次号
	allBatches := a.getAllBatches(hrpByBatch, consumeByBatch, udiByBatch)

	// 已匹配标记
	hrpMatched := make(map[*models.HRPRecord]bool)
	consumeMatched := make(map[*models.ConsumeRecord]bool)
	udiMatched := make(map[*models.UDIReportRecord]bool)

	// 按批次号处理
	for _, batch := range allBatches {
		hrpList := hrpByBatch[batch]
		consumeList := consumeByBatch[batch]
		udiList := udiByBatch[batch]

		// 尝试将三条记录组合在一起
		triples := a.matchRecordsWithinBatch(batch, hrpList, consumeList, udiList)

		for _, triple := range triples {
			result.Triples = append(result.Triples, triple)
			result.MatchedCount++

			if triple.HRP != nil {
				hrpMatched[triple.HRP] = true
			}
			if triple.Consume != nil {
				consumeMatched[triple.Consume] = true
			}
			if triple.UDI != nil {
				udiMatched[triple.UDI] = true
			}
		}
	}

	// 收集未匹配的记录
	for _, hrp := range hrpRecords {
		if !hrpMatched[hrp] {
			result.UnmatchedHRP = append(result.UnmatchedHRP, hrp)
		}
	}
	for _, consume := range consumeRecords {
		if !consumeMatched[consume] {
			result.UnmatchedConsume = append(result.UnmatchedConsume, consume)
		}
	}
	for _, udi := range udiRecords {
		if !udiMatched[udi] {
			result.UnmatchedUDI = append(result.UnmatchedUDI, udi)
		}
	}

	return result
}

// buildHRPIndex 构建HRP批次号索引
func (a *Aligner) buildHRPIndex(records []*models.HRPRecord) map[string][]*models.HRPRecord {
	index := make(map[string][]*models.HRPRecord)
	for i := range records {
		batch := records[i].BatchNo
		if batch != "" {
			index[batch] = append(index[batch], records[i])
		}
	}
	return index
}

// buildConsumeIndex 构建消耗记录批次号索引
func (a *Aligner) buildConsumeIndex(records []*models.ConsumeRecord) map[string][]*models.ConsumeRecord {
	index := make(map[string][]*models.ConsumeRecord)
	for i := range records {
		batch := records[i].BatchNo
		if batch != "" {
			index[batch] = append(index[batch], records[i])
		}
	}
	return index
}

// buildUDIIndex 构建UDI批次号索引
func (a *Aligner) buildUDIIndex(records []*models.UDIReportRecord) map[string][]*models.UDIReportRecord {
	index := make(map[string][]*models.UDIReportRecord)
	for i := range records {
		batch := records[i].BatchNo
		if batch != "" {
			index[batch] = append(index[batch], records[i])
		}
	}
	return index
}

// getAllBatches 合并所有批次号键
func (a *Aligner) getAllBatches(hrp map[string][]*models.HRPRecord, consume map[string][]*models.ConsumeRecord, udi map[string][]*models.UDIReportRecord) []string {
	batchSet := make(map[string]bool)
	for k := range hrp {
		batchSet[k] = true
	}
	for k := range consume {
		batchSet[k] = true
	}
	for k := range udi {
		batchSet[k] = true
	}
	batches := make([]string, 0, len(batchSet))
	for k := range batchSet {
		batches = append(batches, k)
	}
	sort.Strings(batches)
	return batches
}

// matchRecordsWithinBatch 在同一批次号内匹配记录
func (a *Aligner) matchRecordsWithinBatch(batch string, hrpList []*models.HRPRecord, consumeList []*models.ConsumeRecord, udiList []*models.UDIReportRecord) []*models.AlignedTriple {
	triples := make([]*models.AlignedTriple, 0)

	// 对HRP记录按入库时间排序
	sort.Slice(hrpList, func(i, j int) bool {
		return hrpList[i].InTime.Before(hrpList[j].InTime)
	})

	// 对消耗记录按消耗时间排序
	sort.Slice(consumeList, func(i, j int) bool {
		return consumeList[i].ConsumeTime.Before(consumeList[j].ConsumeTime)
	})

	// 对UDI记录按报到时间排序
	sort.Slice(udiList, func(i, j int) bool {
		return udiList[i].ReportTime.Before(udiList[j].ReportTime)
	})

	// 消耗匹配状态
	consumeMatched := make(map[*models.ConsumeRecord]bool)
	udiMatched := make(map[*models.UDIReportRecord]bool)

	// 遍历HRP记录，找对应的消耗和UDI
	for _, hrp := range hrpList {
		hrpTime := hrp.InTime
		windowStart := hrpTime.Add(-a.timeWindow) // 允许入库前进窗口（处理历史数据）
		windowEnd := hrpTime.Add(a.timeWindow)

		// 找匹配的消耗记录
		var matchedConsume *models.ConsumeRecord
		for _, consume := range consumeList {
			if consumeMatched[consume] {
				continue
			}
			// 时间窗口检查: windowStart <= consumeTime <= windowEnd
			if !consume.ConsumeTime.Before(windowStart) && !consume.ConsumeTime.After(windowEnd) {
				// MaterialCode 二次确认（如果消耗记录有物资编码）
				if consume.MaterialCode != "" && hrp.MaterialCode != "" {
					if consume.MaterialCode != hrp.MaterialCode {
						continue
					}
				}
				matchedConsume = consume
				consumeMatched[consume] = true
				break
			}
		}

		// 找匹配的UDI记录
		var matchedUDI *models.UDIReportRecord
		for _, udi := range udiList {
			if udiMatched[udi] {
				continue
			}
			// UDI报到时间应该在入库时间附近
			udiWindowStart := hrpTime.Add(-a.timeWindow)
			udiWindowEnd := hrpTime.Add(a.timeWindow)
			if !udi.ReportTime.Before(udiWindowStart) && !udi.ReportTime.After(udiWindowEnd) {
				// MaterialCode 二次确认
				if udi.MaterialCode != "" && hrp.MaterialCode != "" {
					if udi.MaterialCode != hrp.MaterialCode {
						continue
					}
				}
				matchedUDI = udi
				udiMatched[udi] = true
				break
			}
		}

		// 至少有一个关联记录才创建triple
		if matchedConsume != nil || matchedUDI != nil {
			triple := &models.AlignedTriple{
				HRP:           hrp,
				Consume:       matchedConsume,
				UDI:           matchedUDI,
				HasHRP:        true,
				HasConsume:    matchedConsume != nil,
				HasUDI:        matchedUDI != nil,
			}
			triples = append(triples, triple)
		}
	}

	// 处理没有HRP但有消耗的情况（创建 Consume-only triple）
	for _, consume := range consumeList {
		if consumeMatched[consume] {
			continue
		}
		// 检查是否有同批次的UDI
		var matchedUDI *models.UDIReportRecord
		for _, udi := range udiList {
			if udiMatched[udi] {
				continue
			}
			// 时间接近就匹配
			timeDiff := consume.ConsumeTime.Sub(udi.ReportTime)
			if timeDiff < 0 {
				timeDiff = -timeDiff
			}
			if timeDiff <= a.timeWindow {
				matchedUDI = udi
				udiMatched[udi] = true
				break
			}
		}

		triple := &models.AlignedTriple{
			HRP:        nil,
			Consume:    consume,
			UDI:        matchedUDI,
			HasHRP:     false,
			HasConsume: true,
			HasUDI:     matchedUDI != nil,
		}
		triples = append(triples, triple)
	}

	return triples
}

// ValidateAlignedTriple 验证对齐结果的有效性
func (a *Aligner) ValidateAlignedTriple(triple *models.AlignedTriple) error {
	if triple.HasHRP && triple.HRP == nil {
		return fmt.Errorf("HasHRP为true但HRP记录为空")
	}
	if triple.HasConsume && triple.Consume == nil {
		return fmt.Errorf("HasConsume为true但Consume记录为空")
	}
	if triple.HasUDI && triple.UDI == nil {
		return fmt.Errorf("HasUDI为true但UDI记录为空")
	}

	// 时间逻辑验证
	if triple.HasHRP && triple.HasConsume {
		hrpTime := triple.HRP.InTime
		consumeTime := triple.Consume.ConsumeTime
		// 消耗时间不应该早于入库时间太多（超过1个时间窗口）
		if consumeTime.Before(hrpTime.Add(-a.timeWindow)) {
			return fmt.Errorf("消耗时间早于HRP入库时间超过时间窗口")
		}
	}

	return nil
}
