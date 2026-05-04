package parser

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"udi-sonar-radar/internal/models"
)

// UDIColumnMap UDI CSV列名映射
type UDIColumnMap struct {
	DI           string
	PI           string
	BatchNo      string
	DeviceSerial string
	ReportTime   string
	Reporter     string
	ReportType   string
	MaterialCode string
	Quantity     string
}

// DefaultUDIColumnMap 默认列名映射（兼容主流UDI追溯平台格式）
var DefaultUDIColumnMap = UDIColumnMap{
	DI:           "DI",
	PI:           "PI",
	BatchNo:      "批次号",
	DeviceSerial: "设备序列号",
	ReportTime:   "报到时间",
	Reporter:     "报到人",
	ReportType:   "报到类型",
	MaterialCode: "物资编码",
	Quantity:     "报到数量",
}

// UDIParser UDI追溯平台报到记录解析器
type UDIParser struct {
	columnMap UDIColumnMap
}

// NewUDIParser 创建UDI解析器，使用默认列名映射
func NewUDIParser() *UDIParser {
	return &UDIParser{
		columnMap: DefaultUDIColumnMap,
	}
}

// NewUDIParserWithMap 创建UDI解析器，使用自定义列名映射
func NewUDIParserWithMap(columnMap UDIColumnMap) *UDIParser {
	return &UDIParser{
		columnMap: columnMap,
	}
}

// Parse 解析UDI CSV文件
func (p *UDIParser) Parse(filePath string) ([]*models.UDIReportRecord, error) {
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
	var udiRecords []*models.UDIReportRecord
	for i, record := range records[1:] {
		rowNum := i + 2 // 行号从2开始（1是表头）
		udiRecord, err := p.parseRow(record, colIndex, rowNum)
		if err != nil {
			return nil, err
		}
		if udiRecord != nil {
			udiRecords = append(udiRecords, udiRecord)
		}
	}

	return udiRecords, nil
}

// buildColumnIndex 从表头建立列名到索引的映射
func (p *UDIParser) buildColumnIndex(header []string) map[string]int {
	colIndex := make(map[string]int)
	for i, col := range header {
		col = strings.TrimSpace(col)
		colIndex[col] = i
	}
	return colIndex
}

// validateRequiredColumns 验证必需列是否存在
func (p *UDIParser) validateRequiredColumns(colIndex map[string]int) error {
	requiredColumns := []string{
		p.columnMap.BatchNo,
		p.columnMap.ReportTime,
	}

	for _, col := range requiredColumns {
		if _, ok := colIndex[col]; !ok {
			return fmt.Errorf("缺少必需列: %s", col)
		}
	}
	return nil
}

// parseRow 解析单行数据
func (p *UDIParser) parseRow(record []string, colIndex map[string]int, rowNum int) (*models.UDIReportRecord, error) {
	// 批次号（必需）
	batchNo := p.getField(record, colIndex, p.columnMap.BatchNo)
	if batchNo == "" {
		return nil, &ValidationError{Row: rowNum, Field: p.columnMap.BatchNo, Message: "批次号不能为空"}
	}

	// 报到时间（必需）
	reportTime, err := p.parseTime(record, colIndex, rowNum)
	if err != nil {
		return nil, err
	}

	// DI（可选）
	di := p.getField(record, colIndex, p.columnMap.DI)

	// PI（可选）
	pi := p.getField(record, colIndex, p.columnMap.PI)

	// 设备序列号（可选）
	deviceSerial := p.getField(record, colIndex, p.columnMap.DeviceSerial)

	// 报到人（可选）
	reporter := p.getField(record, colIndex, p.columnMap.Reporter)

	// 报到类型（可选）
	reportType := p.getField(record, colIndex, p.columnMap.ReportType)

	// 物资编码（可选）
	materialCode := p.getField(record, colIndex, p.columnMap.MaterialCode)

	// 报到数量（可选，默认为0）
	quantity, err := p.parseQuantity(record, colIndex, rowNum)
	if err != nil {
		return nil, err
	}

	return &models.UDIReportRecord{
		DI:           di,
		PI:           pi,
		BatchNo:      batchNo,
		DeviceSerial: deviceSerial,
		ReportTime:   reportTime,
		Reporter:     reporter,
		ReportType:   reportType,
		MaterialCode: materialCode,
		Quantity:     quantity,
	}, nil
}

// getField 安全获取字段值
func (p *UDIParser) getField(record []string, colIndex map[string]int, colName string) string {
	idx, ok := colIndex[colName]
	if !ok || idx >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[idx])
}

// parseQuantity 解析数量字段（可选字段，空值默认为0）
func (p *UDIParser) parseQuantity(record []string, colIndex map[string]int, rowNum int) (float64, error) {
	quantityStr := p.getField(record, colIndex, p.columnMap.Quantity)
	if quantityStr == "" {
		return 0, nil // 可选字段，空值默认为0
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
func (p *UDIParser) parseTime(record []string, colIndex map[string]int, rowNum int) (time.Time, error) {
	timeStr := p.getField(record, colIndex, p.columnMap.ReportTime)
	if timeStr == "" {
		return time.Time{}, &ValidationError{Row: rowNum, Field: p.columnMap.ReportTime, Message: "报到时间不能为空"}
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

	return time.Time{}, &ValidationError{Row: rowNum, Field: p.columnMap.ReportTime, Message: fmt.Sprintf("无法解析时间格式: %s", timeStr)}
}

// ParseFromString 从CSV字符串解析（便于测试）
func (p *UDIParser) ParseFromString(csvContent string) ([]*models.UDIReportRecord, error) {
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

	var udiRecords []*models.UDIReportRecord
	for i, record := range records[1:] {
		rowNum := i + 2
		udiRecord, err := p.parseRow(record, colIndex, rowNum)
		if err != nil {
			return nil, err
		}
		if udiRecord != nil {
			udiRecords = append(udiRecords, udiRecord)
		}
	}

	return udiRecords, nil
}
