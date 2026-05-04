package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// ColumnMap 列名映射配置
type ColumnMap struct {
	BatchNo      string `yaml:"batch_no"`      // 批次号
	MaterialCode string `yaml:"material_code"` // 物资编码
	MaterialName string `yaml:"material_name"` // 物资名称
	Quantity     string `yaml:"quantity"`      // 数量
	InTime       string `yaml:"in_time"`      // 入库时间
	Supplier     string `yaml:"supplier"`     // 供应商
	Spec         string `yaml:"spec"`         // 规格型号
	Unit         string `yaml:"unit"`         // 单位
	PatientID    string `yaml:"patient_id"`  // 患者ID
	DeptCode     string `yaml:"dept_code"`    // 科室编码
	DeptName     string `yaml:"dept_name"`    // 科室名称
	ConsumeTime  string `yaml:"consume_time"` // 消耗时间
	Operator     string `yaml:"operator"`     // 操作人
	DI           string `yaml:"di"`          // DI
	PI           string `yaml:"pi"`          // PI
	DeviceSerial string `yaml:"device_serial"` // 设备序列号
	ReportTime   string `yaml:"report_time"`  // 报到时间
	Reporter     string `yaml:"reporter"`     // 报到人
	ReportType   string `yaml:"report_type"`  // 报到类型
}

// Config 配置结构
type Config struct {
	TimeWindowDays   int                    `yaml:"time_window_days"`   // 时间窗口容差天数
	OutputFormat     string                 `yaml:"output_format"`      // 输出格式：ascii/markdown/both
	OutputDir        string                 `yaml:"output_dir"`        // 台账输出目录
	HRPColumnMap     ColumnMap              `yaml:"hrp_columns"`        // HRP列名映射
	ConsumeColumnMap ColumnMap             `yaml:"consume_columns"`   // 消耗列名映射
	UDIColumnMap     ColumnMap              `yaml:"udi_columns"`       // UDI列名映射
	DateFormats      []string               `yaml:"date_formats"`     // 支持的日期格式列表
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		TimeWindowDays: 7,
		OutputFormat:   "both",
		OutputDir:      "./output/",
		HRPColumnMap: ColumnMap{
			BatchNo:      "批次号",
			MaterialCode: "物资编码",
			MaterialName: "物资名称",
			Quantity:     "数量",
			InTime:       "入库时间",
			Supplier:     "供应商",
			Spec:         "规格型号",
			Unit:         "单位",
		},
		ConsumeColumnMap: ColumnMap{
			BatchNo:      "批次号",
			MaterialCode: "物资编码",
			PatientID:    "患者ID",
			DeptCode:     "科室编码",
			DeptName:     "科室名称",
			Quantity:     "数量",
			ConsumeTime:  "消耗时间",
			Operator:     "操作人",
		},
		UDIColumnMap: ColumnMap{
			DI:           "DI",
			PI:           "PI",
			BatchNo:      "批次号",
			DeviceSerial: "设备序列号",
			ReportTime:   "报到时间",
			Reporter:     "报到人",
			ReportType:   "报到类型",
			MaterialCode: "物资编码",
			Quantity:     "数量",
		},
		DateFormats: []string{
			"2006-01-02 15:04:05",
			"2006-01-02",
			"2006/01/02 15:04:05",
			"2006/01/02",
			"2006-01-02T15:04:05Z",
			"2006年01月02日 15:04:05",
			"2006年01月02日",
		},
	}
}

// LoadConfig 从文件加载配置（支持JSON和YAML格式）
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	cfg := DefaultConfig()

	// 尝试JSON格式
	if err := json.Unmarshal(data, cfg); err == nil {
		return cfg, nil
	}

	// 尝试YAML格式 (如果文件以.yaml或.yml结尾)
	if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml") {
		// 简单的YAML解析（避免外部依赖）
		// 这里只做基本解析，实际项目中可以使用 yaml.v3
		return nil, fmt.Errorf("YAML格式需要yaml.v3库支持，请使用JSON格式配置文件")
	}

	return nil, fmt.Errorf("配置文件格式不支持，仅支持JSON格式")
}

// ParseDateFormats 将配置的日期格式列表转换为time.Parse格式
func (c *Config) ParseDateFormats() []string {
	if len(c.DateFormats) == 0 {
		return DefaultConfig().DateFormats
	}
	return c.DateFormats
}

// TimeWindow 返回时间窗口配置
func (c *Config) TimeWindow() time.Duration {
	return time.Duration(c.TimeWindowDays) * 24 * time.Hour
}

// Validate 验证配置有效性
func (c *Config) Validate() error {
	if c.TimeWindowDays < 0 {
		return fmt.Errorf("时间窗口天数不能为负数")
	}
	if c.OutputFormat != "ascii" && c.OutputFormat != "markdown" && c.OutputFormat != "both" {
		return fmt.Errorf("输出格式必须是 ascii/markdown/both 之一，当前值: %s", c.OutputFormat)
	}
	if c.OutputDir == "" {
		c.OutputDir = "./output/"
	}
	return nil
}
