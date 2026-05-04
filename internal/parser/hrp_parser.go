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

// HRPColumnMap HRP CSV列名映射
type HRPColumnMap struct {
	BatchNo      string
	MaterialCode string
	MaterialName string
	Quantity     string
	InTime       string
	Supplier     string
	Spec         string
	Unit         string
}

// DefaultHRPColumnMap 默认列名映射（兼容主流HIS/HRP系统格式）
var DefaultHRPColumnMap = HRPColumnMap{
	BatchNo:      "批次号",
	MaterialCode: "物资编码",
	MaterialName: "物资名称",
	Quantity:     "入库数量",
	InTime:       "入库时间",
	Supplier:     "供应商",
	Spec:         "规格型号",
	Unit:         "单位",
}

// HRPParser HRP入库记录解析器
type HRPParser struct {
	columnMap HRPColumnMap
}

// NewHRPParser 创建HRP解析器，使用默认列名映射
func NewHRPParser() *HRPParser {
	return &HRPParser{
		columnMap: DefaultHRPColumnMap,
	}
}

// NewHRPParserWithMap 创建HRP解析器，使用自定义列名映射
func NewHRPParserWithMap(columnMap HRPColumnMap) *HRPParser {
	return &HRPParser{
		columnMap: columnMap,
	}
}

// ParseError 解析错误类型
type ParseError struct {
	Row     int
	Field   string
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("第%d行字段[%s]解析错误: %s", e.Row, e.Field, e.Message)
}

// ValidationError 校验错误类型
type ValidationError struct {
	Row     int
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("第%d行字段[%s]校验失败: %s", e.Row, e.Field, e.Message)
}

// Parse 解析HRP CSV文件
func (p *HRPParser) Parse(filePath string) ([]*models.HRPRecord, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1 // 允许不固定列数

	// 读取所有记录
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("读取CSV失败: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV文件为空或只有表头")
	}

	// 解析表头，建立列索引映射
	header := records[0]
	colIndex := p.buildColumnIndex(header)

	// 验证必需列是否存在
	if err := p.validateRequiredColumns(colIndex); err != nil {
		return nil, err
	}

	// 解析数据行
	var hrpRecords []*models.HRPRecord
	for i, record := range records[1:] {
		rowNum := i + 2 // 行号从2开始（1是表头）
		hrpRecord, err := p.parseRow(record, colIndex, rowNum)
		if err != nil {
			// 收集错误而非立即返回，以便报告具体错误
			return nil, err
		}
		if hrpRecord != nil {
			hrpRecords = append(hrpRecords, hrpRecord)
		}
	}

	return hrpRecords, nil
}

// buildColumnIndex 从表头建立列名到索引的映射
func (p *HRPParser) buildColumnIndex(header []string) map[string]int {
	colIndex := make(map[string]int)
	for i, col := range header {
		col = strings.TrimSpace(col)
		colIndex[col] = i
	}
	return colIndex
}

// validateRequiredColumns 验证必需列是否存在
func (p *HRPParser) validateRequiredColumns(colIndex map[string]int) error {
	requiredColumns := []string{
		p.columnMap.BatchNo,
		p.columnMap.MaterialCode,
		p.columnMap.Quantity,
		p.columnMap.InTime,
	}

	for _, col := range requiredColumns {
		if _, ok := colIndex[col]; !ok {
			return fmt.Errorf("缺少必需列: %s", col)
		}
	}
	return nil
}

// parseRow 解析单行数据
func (p *HRPParser) parseRow(record []string, colIndex map[string]int, rowNum int) (*models.HRPRecord, error) {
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

	// 物资名称（可选，默认为空）
	materialName := p.getField(record, colIndex, p.columnMap.MaterialName)

	// 入库数量（必需）
	quantity, err := p.parseQuantity(record, colIndex, rowNum)
	if err != nil {
		return nil, err
	}

	// 入库时间（必需）
	inTime, err := p.parseTime(record, colIndex, rowNum)
	if err != nil {
		return nil, err
	}

	// 供应商（可选）
	supplier := p.getField(record, colIndex, p.columnMap.Supplier)

	// 规格型号（可选）
	spec := p.getField(record, colIndex, p.columnMap.Spec)

	// 单位（可选）
	unit := p.getField(record, colIndex, p.columnMap.Unit)

	return &models.HRPRecord{
		BatchNo:      batchNo,
		MaterialCode: materialCode,
		MaterialName: materialName,
		Quantity:     quantity,
		InTime:       inTime,
		Supplier:     supplier,
		Spec:         spec,
		Unit:         unit,
	}, nil
}

// getField 安全获取字段值
func (p *HRPParser) getField(record []string, colIndex map[string]int, colName string) string {
	idx, ok := colIndex[colName]
	if !ok || idx >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[idx])
}

// parseQuantity 解析数量字段
func (p *HRPParser) parseQuantity(record []string, colIndex map[string]int, rowNum int) (float64, error) {
	quantityStr := p.getField(record, colIndex, p.columnMap.Quantity)
	if quantityStr == "" {
		return 0, &ValidationError{Row: rowNum, Field: p.columnMap.Quantity, Message: "入库数量不能为空"}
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
func (p *HRPParser) parseTime(record []string, colIndex map[string]int, rowNum int) (time.Time, error) {
	timeStr := p.getField(record, colIndex, p.columnMap.InTime)
	if timeStr == "" {
		return time.Time{}, &ValidationError{Row: rowNum, Field: p.columnMap.InTime, Message: "入库时间不能为空"}
	}

	// 支持的时间格式列表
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

	return time.Time{}, &ValidationError{Row: rowNum, Field: p.columnMap.InTime, Message: fmt.Sprintf("无法解析时间格式: %s", timeStr)}
}

// ParseFromString 从CSV字符串解析（便于测试）
func (p *HRPParser) ParseFromString(csvContent string) ([]*models.HRPRecord, error) {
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

	var hrpRecords []*models.HRPRecord
	for i, record := range records[1:] {
		rowNum := i + 2
		hrpRecord, err := p.parseRow(record, colIndex, rowNum)
		if err != nil {
			return nil, err
		}
		if hrpRecord != nil {
			hrpRecords = append(hrpRecords, hrpRecord)
		}
	}

	return hrpRecords, nil
}

// IsMissingFieldError 判断错误是否为缺失字段错误
func IsMissingFieldError(err error) bool {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		return validationErr.Message == "批次号不能为空" ||
			validationErr.Message == "物资编码不能为空" ||
			validationErr.Message == "入库数量不能为空" ||
			validationErr.Message == "入库时间不能为空"
	}
	return false
}