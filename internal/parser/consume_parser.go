package parser

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"udi-sonar-radar/internal/models"
)

// ConsumeColumnMap 三级库消耗CSV列名映射
type ConsumeColumnMap struct {
	BatchNo      string
	MaterialCode string
	PatientID    string
	DeptCode     string
	DeptName     string
	Quantity     string
	ConsumeTime  string
	Operator     string
}

// DefaultConsumeColumnMap 默认列名映射（兼容主流三级库系统格式）
var DefaultConsumeColumnMap = ConsumeColumnMap{
	BatchNo:      "批次号",
	MaterialCode: "物资编码",
	PatientID:    "患者ID",
	DeptCode:     "科室编码",
	DeptName:     "科室名称",
	Quantity:     "消耗数量",
	ConsumeTime:  "消耗时间",
	Operator:     "操作人",
}

// ConsumeParser 三级库消耗记录解析器
type ConsumeParser struct {
	columnMap ConsumeColumnMap
}

// NewConsumeParser 创建消耗记录解析器，使用默认列名映射
func NewConsumeParser() *ConsumeParser {
	return &ConsumeParser{
		columnMap: DefaultConsumeColumnMap,
	}
}

// NewConsumeParserWithMap 创建消耗记录解析器，使用自定义列名映射
func NewConsumeParserWithMap(columnMap ConsumeColumnMap) *ConsumeParser {
	return &ConsumeParser{
		columnMap: columnMap,
	}
}

// Parse 解析三级库消耗CSV文件
func (p *ConsumeParser) Parse(filePath string) ([]*models.ConsumeRecord, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("读取CSV失败: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV文件为空或只有表头")
	}

	header := records[0]
	colIndex := p.buildColumnIndex(header)

	if err := p.validateRequiredColumns(colIndex); err != nil {
		return nil, err
	}

	var consumeRecords []*models.ConsumeRecord
	for i, record := range records[1:] {
		rowNum := i + 2
		consumeRecord, err := p.parseRow(record, colIndex, rowNum)
		if err != nil {
			return nil, err
		}
		if consumeRecord != nil {
			consumeRecords = append(consumeRecords, consumeRecord)
		}
	}

	return consumeRecords, nil
}

// buildColumnIndex 从表头建立列名到索引的映射
func (p *ConsumeParser) buildColumnIndex(header []string) map[string]int {
	colIndex := make(map[string]int)
	for i, col := range header {
		col = strings.TrimSpace(col)
		colIndex[col] = i
	}
	return colIndex
}

// validateRequiredColumns 验证必需列是否存在
func (p *ConsumeParser) validateRequiredColumns(colIndex map[string]int) error {
	requiredColumns := []string{
		p.columnMap.BatchNo,
		p.columnMap.MaterialCode,
		p.columnMap.ConsumeTime,
	}

	for _, col := range requiredColumns {
		if _, ok := colIndex[col]; !ok {
			return fmt.Errorf("缺少必需列: %s", col)
		}
	}
	return nil
}

// parseRow 解析单行数据
func (p *ConsumeParser) parseRow(record []string, colIndex map[string]int, rowNum int) (*models.ConsumeRecord, error) {
	// 批次号（必需）
	batchNo := p.getField(record, colIndex, p.columnMap.BatchNo)
	if batchNo == "" {
		return nil, &ValidationError{Row: rowNum, Field: p.columnMap.BatchNo, Message: "批次号不能为空"}
	}

	// 物资编码（必需）
	materialCode := p.getField(record, colIndex, p.columnMap.MaterialCode)
	if materialCode == "" {
		return nil, &ValidationError{Row: rowNum, Field: p.columnMap.MaterialCode, Message: "物资编码不能为空"}
	}

	// 患者ID（可选）
	patientID := p.getField(record, colIndex, p.columnMap.PatientID)

	// 科室编码（可选）
	deptCode := p.getField(record, colIndex, p.columnMap.DeptCode)

	// 科室名称（可选）
	deptName := p.getField(record, colIndex, p.columnMap.DeptName)

	// 消耗数量（必需，有默认值0）
	quantity, err := p.parseQuantity(record, colIndex, rowNum)
	if err != nil {
		return nil, err
	}

	// 消耗时间（必需）
	consumeTime, err := p.parseTime(record, colIndex, rowNum)
	if err != nil {
		return nil, err
	}

	// 操作人（可选）
	operator := p.getField(record, colIndex, p.columnMap.Operator)

	return &models.ConsumeRecord{
		BatchNo:      batchNo,
		MaterialCode: materialCode,
		PatientID:    patientID,
		DeptCode:     deptCode,
		DeptName:     deptName,
		Quantity:     quantity,
		ConsumeTime:  consumeTime,
		Operator:     operator,
	}, nil
}

// getField 安全获取字段值
func (p *ConsumeParser) getField(record []string, colIndex map[string]int, colName string) string {
	idx, ok := colIndex[colName]
	if !ok || idx >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[idx])
}

// parseQuantity 解析数量字段
func (p *ConsumeParser) parseQuantity(record []string, colIndex map[string]int, rowNum int) (float64, error) {
	quantityStr := p.getField(record, colIndex, p.columnMap.Quantity)
	if quantityStr == "" {
		// 消耗数量默认为0（表示未记录具体数量）
		return 0, nil
	}

	quantity, err := strconv.ParseFloat(quantityStr, 64)
	if err != nil {
		return 0, &ValidationError{Row: rowNum, Field: p.columnMap.Quantity, Message: fmt.Sprintf("无法解析数量: %s", quantityStr)}
	}

	if quantity < 0 {
		return 0, &ValidationError{Row: rowNum, Field: p.columnMap.Quantity, Message: fmt.Sprintf("数量不能为负数: %s", quantityStr)}
	}

	return quantity, nil
}

// parseTime 解析时间字段，支持多种格式
func (p *ConsumeParser) parseTime(record []string, colIndex map[string]int, rowNum int) (time.Time, error) {
	timeStr := p.getField(record, colIndex, p.columnMap.ConsumeTime)
	if timeStr == "" {
		return time.Time{}, &ValidationError{Row: rowNum, Field: p.columnMap.ConsumeTime, Message: "消耗时间不能为空"}
	}

	timeFormats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
		"2006/01/02 15:04:05",
		"2006/01/02 15:04",
		"2006-01-02",
		"2006/01/02",
		"2006.01.02 15:04:05",
		"2006.01.02 15:04",
		"2006.01.02",
	}

	for _, format := range timeFormats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, &ValidationError{Row: rowNum, Field: p.columnMap.ConsumeTime, Message: fmt.Sprintf("无法解析时间格式: %s", timeStr)}
}

// ParseFromString 从CSV字符串解析（便于测试）
func (p *ConsumeParser) ParseFromString(csvContent string) ([]*models.ConsumeRecord, error) {
	reader := csv.NewReader(strings.NewReader(csvContent))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("读取CSV失败: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV内容为空或只有表头")
	}

	header := records[0]
	colIndex := p.buildColumnIndex(header)

	if err := p.validateRequiredColumns(colIndex); err != nil {
		return nil, err
	}

	var consumeRecords []*models.ConsumeRecord
	for i, record := range records[1:] {
		rowNum := i + 2
		consumeRecord, err := p.parseRow(record, colIndex, rowNum)
		if err != nil {
			return nil, err
		}
		if consumeRecord != nil {
			consumeRecords = append(consumeRecords, consumeRecord)
		}
	}

	return consumeRecords, nil
}

// IsMissingFieldError 判断错误是否为缺失字段错误
func (p *ConsumeParser) IsMissingFieldError(err error) bool {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		return validationErr.Message == "批次号不能为空" ||
			validationErr.Message == "物资编码不能为空" ||
			validationErr.Message == "消耗时间不能为空"
	}
	return false
}