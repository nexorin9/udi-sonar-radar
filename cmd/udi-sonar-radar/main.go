package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"udi-sonar-radar/internal/config"
	"udi-sonar-radar/internal/engine"
	"udi-sonar-radar/internal/models"
	"udi-sonar-radar/internal/parser"
	"udi-sonar-radar/internal/renderer"
)

// Version 版本号
const Version = "1.0.0"

func main() {
	// 记录构建输出
	var buildLog bytes.Buffer
	buildLog.WriteString(fmt.Sprintf("UDI-Sonar-Radar 构建日志\n"))
	buildLog.WriteString(fmt.Sprintf("构建时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "analyze":
		buildLog.WriteString("执行 analyze 子命令\n")
		if err := runAnalyze(os.Args[2:], &buildLog); err != nil {
			buildLog.WriteString(fmt.Sprintf("错误: %v\n", err))
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			writeBuildLog(&buildLog)
			os.Exit(1)
		}
		writeBuildLog(&buildLog)
	case "sample":
		buildLog.WriteString("执行 sample 子命令\n")
		if err := runSample(&buildLog); err != nil {
			buildLog.WriteString(fmt.Sprintf("错误: %v\n", err))
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			writeBuildLog(&buildLog)
			os.Exit(1)
		}
		writeBuildLog(&buildLog)
	case "version":
		fmt.Printf("UDI-Sonar-Radar v%s\n", Version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "未知子命令: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

// analyzeFlags analyze子命令参数
type analyzeFlags struct {
	hrpPath     string
	consumePath string
	udiPath     string
	configPath  string
	outputDir   string
	format      string
}

func runAnalyze(args []string, buildLog *bytes.Buffer) error {
	// 解析参数
	af := &analyzeFlags{
		outputDir: "./output",
		format:    "both",
	}

	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.StringVar(&af.hrpPath, "hrp", "", "HRP入库记录CSV文件路径")
	fs.StringVar(&af.consumePath, "consume", "", "三级库消耗记录CSV文件路径")
	fs.StringVar(&af.udiPath, "udi", "", "UDI报到记录CSV文件路径")
	fs.StringVar(&af.configPath, "config", "config.yaml", "配置文件路径")
	fs.StringVar(&af.outputDir, "output-dir", "./output", "输出目录")
	fs.StringVar(&af.format, "format", "both", "输出格式: ascii/markdown/both")

	// 解析错误处理
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			printAnalyzeUsage()
			return nil
		}
		return fmt.Errorf("参数解析错误: %w", err)
	}

	// 验证必需参数
	if af.hrpPath == "" || af.consumePath == "" || af.udiPath == "" {
		return fmt.Errorf("缺少必需参数: --hrp, --consume, --udi 三个参数都必须指定")
	}

	// 检查文件是否存在
	buildLog.WriteString(fmt.Sprintf("检查输入文件...\n"))
	for name, path := range map[string]string{"HRP": af.hrpPath, "消耗": af.consumePath, "UDI": af.udiPath} {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("文件不存在 [%s]: %s", name, path)
		}
		buildLog.WriteString(fmt.Sprintf("  [%s] %s - 存在\n", name, path))
	}

	// 加载配置
	buildLog.WriteString(fmt.Sprintf("正在加载配置...\n"))
	cfg, err := config.LoadConfig(af.configPath)
	if err != nil {
		// 如果配置文件不存在，使用默认配置
		buildLog.WriteString(fmt.Sprintf("  配置文件不存在，使用默认配置: %v\n", err))
		cfg = config.DefaultConfig()
	}
	cfg.OutputDir = af.outputDir
	cfg.OutputFormat = af.format
	buildLog.WriteString(fmt.Sprintf("  时间窗口: %d 天\n", cfg.TimeWindowDays))
	buildLog.WriteString(fmt.Sprintf("  输出格式: %s\n", cfg.OutputFormat))
	buildLog.WriteString(fmt.Sprintf("  输出目录: %s\n", cfg.OutputDir))

	// 解析CSV文件
	buildLog.WriteString(fmt.Sprintf("\n正在解析CSV文件...\n"))

	// 解析HRP
	buildLog.WriteString(fmt.Sprintf("  正在解析HRP入库记录...\n"))
	hrpParser := parser.NewHRPParser()
	hrpRecords, err := hrpParser.Parse(af.hrpPath)
	if err != nil {
		return fmt.Errorf("解析HRP文件失败: %w", err)
	}
	buildLog.WriteString(fmt.Sprintf("  HRP入库记录: %d 条\n", len(hrpRecords)))

	// 解析消耗
	buildLog.WriteString(fmt.Sprintf("  正在解析三级库消耗记录...\n"))
	consumeParser := parser.NewConsumeParser()
	consumeRecords, err := consumeParser.Parse(af.consumePath)
	if err != nil {
		return fmt.Errorf("解析消耗文件失败: %w", err)
	}
	buildLog.WriteString(fmt.Sprintf("  三级库消耗记录: %d 条\n", len(consumeRecords)))

	// 解析UDI
	buildLog.WriteString(fmt.Sprintf("  正在解析UDI报到记录...\n"))
	udiParser := parser.NewUDIParser()
	udiRecords, err := udiParser.Parse(af.udiPath)
	if err != nil {
		return fmt.Errorf("解析UDI文件失败: %w", err)
	}
	buildLog.WriteString(fmt.Sprintf("  UDI报到记录: %d 条\n", len(udiRecords)))

	// 时间线对齐
	buildLog.WriteString(fmt.Sprintf("\n正在进行时间线对齐...\n"))
	aligner := engine.NewAligner(cfg.TimeWindowDays)
	alignResult := aligner.Align(hrpRecords, consumeRecords, udiRecords)
	buildLog.WriteString(fmt.Sprintf("  匹配的三联记录: %d\n", alignResult.MatchedCount))
	buildLog.WriteString(fmt.Sprintf("  未匹配HRP: %d\n", len(alignResult.UnmatchedHRP)))
	buildLog.WriteString(fmt.Sprintf("  未匹配消耗: %d\n", len(alignResult.UnmatchedConsume)))
	buildLog.WriteString(fmt.Sprintf("  未匹配UDI: %d\n", len(alignResult.UnmatchedUDI)))

	// 断点检测
	buildLog.WriteString(fmt.Sprintf("\n正在进行断点检测...\n"))
	detector := engine.NewDetector(cfg.TimeWindowDays)
	gaps := detector.DetectGaps(alignResult)
	stats := detector.GetStatistics(gaps, alignResult)
	buildLog.WriteString(fmt.Sprintf("  检测到断点总数: %d\n", stats.TotalGaps))
	for gapType, count := range stats.ByType {
		typeName := models.GapTypeNames[gapType]
		buildLog.WriteString(fmt.Sprintf("    - %s: %d\n", typeName, count))
	}

	// 输出结果
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("UDI 追溯声纳雷达图 - 分析结果")
	fmt.Println(strings.Repeat("=", 60))

	// 输出统计摘要
	fmt.Printf("\n【统计摘要】\n")
	fmt.Printf("  总断点数: %d\n", stats.TotalGaps)
	fmt.Printf("  有消耗无入库报到: %d\n", stats.ByType[models.GapType_ConsumeWithoutHRP])
	fmt.Printf("  入库晚于消耗: %d\n", stats.ByType[models.GapType_HRPAfterConsume])
	fmt.Printf("  消耗晚于UDI报到: %d\n", stats.ByType[models.GapType_ConsumeAfterUDI])
	fmt.Printf("  入库与UDI数量不匹配: %d\n", stats.ByType[models.GapType_HRPUDIMismatch])
	fmt.Printf("  无消耗有入库: %d\n", stats.ByType[models.GapType_HRPWithoutConsume])

	// 输出声纳雷达图
	if af.format == "ascii" || af.format == "both" {
		fmt.Printf("\n")
		radarChart := renderer.NewRadarChart(40, 15, 12, 4)
		fmt.Print(radarChart.Render(gaps))
	}

	// 输出Markdown台账
	if af.format == "markdown" || af.format == "both" {
		ledgerConfig := renderer.DefaultLedgerConfig()
		ledgerConfig.OutputDir = af.outputDir
		ledgerContent := renderer.GenerateLedgerMarkdown(gaps, ledgerConfig)

		// 确保输出目录存在
		if err := os.MkdirAll(af.outputDir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败: %w", err)
		}

		outputPath := filepath.Join(af.outputDir, "udi_gap_ledger.md")
		if err := os.WriteFile(outputPath, []byte(ledgerContent), 0644); err != nil {
			return fmt.Errorf("写入台账文件失败: %w", err)
		}
		fmt.Printf("\n【台账已生成】%s\n", outputPath)
	}

	fmt.Println(strings.Repeat("=", 60))

	return nil
}

// runSample 生成示例数据
func runSample(buildLog *bytes.Buffer) error {
	fmt.Println("正在生成示例数据...")

	// 确保sample目录存在
	sampleDir := "sample"
	if err := os.MkdirAll(sampleDir, 0755); err != nil {
		return fmt.Errorf("创建sample目录失败: %w", err)
	}

	// 生成HRP入库记录
	buildLog.WriteString("生成HRP入库记录...\n")
	hrpContent := generateSampleHRP()
	hrpPath := filepath.Join(sampleDir, "hrp_in.csv")
	if err := os.WriteFile(hrpPath, []byte(hrpContent), 0644); err != nil {
		return fmt.Errorf("写入HRP文件失败: %w", err)
	}
	fmt.Printf("  HRP入库记录: %s\n", hrpPath)

	// 生成三级库消耗记录
	buildLog.WriteString("生成三级库消耗记录...\n")
	consumeContent := generateSampleConsume()
	consumePath := filepath.Join(sampleDir, "consume.csv")
	if err := os.WriteFile(consumePath, []byte(consumeContent), 0644); err != nil {
		return fmt.Errorf("写入消耗文件失败: %w", err)
	}
	fmt.Printf("  三级库消耗记录: %s\n", consumePath)

	// 生成UDI报到记录
	buildLog.WriteString("生成UDI报到记录...\n")
	udiContent := generateSampleUDI()
	udiPath := filepath.Join(sampleDir, "udi_report.csv")
	if err := os.WriteFile(udiPath, []byte(udiContent), 0644); err != nil {
		return fmt.Errorf("写入UDI文件失败: %w", err)
	}
	fmt.Printf("  UDI报到记录: %s\n", udiPath)

	fmt.Println("\n示例数据生成完成！")
	fmt.Println("运行以下命令进行分析：")
	fmt.Printf("  go run . analyze --hrp %s --consume %s --udi %s\n", hrpPath, consumePath, udiPath)

	return nil
}

// generateSampleHRP 生成示例HRP数据
func generateSampleHRP() string {
	var buf bytes.Buffer
	buf.WriteString("批次号,物资编码,物资名称,入库数量,入库时间,供应商,规格型号,单位\n")
	buf.WriteString("BATCH001,MC001,心脏支架,100,2024-01-15 09:00:00,北京医疗器械公司,规格A,个\n")
	buf.WriteString("BATCH002,MC002,一次性注射器,500,2024-01-16 10:30:00,上海医疗科技,规格B,支\n")
	buf.WriteString("BATCH003,MC003,医用纱布,200,2024-01-17 14:00:00,广州医疗用品,规格C,包\n")
	buf.WriteString("BATCH004,MC004,留置针,150,2024-01-18 08:45:00,深圳医疗器材,规格D,根\n")
	buf.WriteString("BATCH005,MC005,输液器,300,2024-01-19 11:20:00,杭州医疗设备,规格E,套\n")
	buf.WriteString("BATCH006,MC006,导尿管,80,2024-01-20 09:30:00,南京医疗用品,规格F,根\n")
	buf.WriteString("BATCH007,MC007,吻合器,50,2024-01-21 15:00:00,天津医疗器械,规格G,把\n")
	buf.WriteString("BATCH008,MC008,止血钳,120,2024-01-22 10:00:00,武汉医疗科技,规格H,把\n")
	buf.WriteString("BATCH009,MC009,手术缝线,200,2024-01-23 08:30:00,西安医疗器材,规格I,根\n")
	buf.WriteString("BATCH010,MC010,麻醉面罩,60,2024-01-24 14:30:00,成都医疗用品,规格J,个\n")
	// 异常数据：入库晚于消耗
	buf.WriteString("BATCH011,MC011,监护仪探头,30,2024-01-26 10:00:00,北京医疗器械公司,规格K,个\n")
	// 长期未消耗
	buf.WriteString("BATCH012,MC012,旧型号义肢,10,2023-06-01 09:00:00,上海医疗科技,规格L,个\n")
	// 数量不匹配
	buf.WriteString("BATCH013,MC013,骨科钢板,25,2024-01-25 11:00:00,广州医疗用品,规格M,块\n")
	return buf.String()
}

// generateSampleConsume 生成示例消耗数据
func generateSampleConsume() string {
	var buf bytes.Buffer
	buf.WriteString("批次号,物资编码,患者ID,科室编码,科室名称,消耗数量,消耗时间,操作人\n")
	// 正常消耗
	buf.WriteString("BATCH001,MC001,P001,DEPT01,心内科,10,2024-01-16 10:00:00,张三\n")
	buf.WriteString("BATCH002,MC002,P002,DEPT02,骨科,50,2024-01-17 09:30:00,李四\n")
	buf.WriteString("BATCH003,MC003,P003,DEPT03,普外科,30,2024-01-18 14:00:00,王五\n")
	// 异常：入库晚于消耗
	buf.WriteString("BATCH011,MC011,P011,DEPT01,心内科,5,2024-01-25 16:00:00,赵六\n")
	// 异常：消耗晚于UDI报到
	buf.WriteString("BATCH004,MC004,P004,DEPT04,泌尿科,20,2024-01-28 11:00:00,钱七\n")
	buf.WriteString("BATCH005,MC005,P005,DEPT05,神经科,40,2024-01-20 15:30:00,孙八\n")
	// 无HRP记录
	buf.WriteString("BATCH101,MC001,P006,DEPT01,心内科,8,2024-01-19 10:00:00,周九\n")
	buf.WriteString("BATCH102,MC002,P007,DEPT02,骨科,25,2024-01-20 11:00:00,郑十\n")
	// 正常消耗
	buf.WriteString("BATCH006,MC006,P008,DEPT06,胸外科,15,2024-01-21 09:00:00,吴一\n")
	buf.WriteString("BATCH007,MC007,P009,DEPT07,泌尿科,8,2024-01-22 14:30:00,陈二\n")
	buf.WriteString("BATCH008,MC008,P010,DEPT08,普外科,20,2024-01-23 10:00:00,刘三\n")
	buf.WriteString("BATCH009,MC009,P011,DEPT09,骨科,35,2024-01-24 15:00:00,杨四\n")
	buf.WriteString("BATCH010,MC010,P012,DEPT10,心内科,12,2024-01-25 09:30:00,黄五\n")
	// 异常：UDI晚于消耗
	buf.WriteString("BATCH005,MC005,P013,DEPT05,神经科,20,2024-01-19 08:00:00,林六\n")
	return buf.String()
}

// generateSampleUDI 生成示例UDI数据
func generateSampleUDI() string {
	var buf bytes.Buffer
	buf.WriteString("DI,PI,批次号,设备序列号,报到时间,报到人,报到类型,物资编码,报到数量\n")
	// 正常报到
	buf.WriteString("DI001,PI001,BATCH001,DEV001,2024-01-15 10:00:00,UDI管理员A,入库,MC001,100\n")
	buf.WriteString("DI002,PI002,BATCH002,DEV002,2024-01-16 11:00:00,UDI管理员B,入库,MC002,500\n")
	buf.WriteString("DI003,PI003,BATCH003,DEV003,2024-01-17 15:00:00,UDI管理员A,入库,MC003,200\n")
	// 异常：数量不匹配
	buf.WriteString("DI013,PI013,BATCH013,DEV013,2024-01-25 12:00:00,UDI管理员C,入库,MC013,30\n")
	// 异常：UDI报到晚于消耗
	buf.WriteString("DI004,PI004,BATCH004,DEV004,2024-01-29 09:00:00,UDI管理员B,入库,MC004,150\n")
	// 正常报到
	buf.WriteString("DI005,PI005,BATCH005,DEV005,2024-01-19 12:00:00,UDI管理员A,入库,MC005,300\n")
	buf.WriteString("DI006,PI006,BATCH006,DEV006,2024-01-20 10:00:00,UDI管理员C,入库,MC006,80\n")
	buf.WriteString("DI007,PI007,BATCH007,DEV007,2024-01-21 16:00:00,UDI管理员B,入库,MC007,50\n")
	buf.WriteString("DI008,PI008,BATCH008,DEV008,2024-01-22 11:00:00,UDI管理员A,入库,MC008,120\n")
	buf.WriteString("DI009,PI009,BATCH009,DEV009,2024-01-23 09:00:00,UDI管理员C,入库,MC009,200\n")
	buf.WriteString("DI010,PI010,BATCH010,DEV010,2024-01-24 15:00:00,UDI管理员B,入库,MC010,60\n")
	// 无消耗记录
	buf.WriteString("DI011,PI011,BATCH011,DEV011,2024-01-26 11:00:00,UDI管理员A,入库,MC011,30\n")
	// 长期未消耗
	buf.WriteString("DI012,PI012,BATCH012,DEV012,2023-06-02 10:00:00,UDI管理员C,入库,MC012,10\n")
	// 异常：有消耗无UDI报到
	buf.WriteString("DI014,PI014,BATCH102,DEV014,2024-01-20 12:00:00,UDI管理员B,入库,MC002,250\n")
	return buf.String()
}

func printUsage() {
	fmt.Println("UDI-Sonar-Radar - UDI三联追溯差异分析工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  udi-sonar-radar <子命令> [参数]")
	fmt.Println()
	fmt.Println("子命令:")
	fmt.Println("  analyze   分析HRP、三级库消耗和UDI报到数据")
	fmt.Println("  sample    生成示例数据")
	fmt.Println("  version   显示版本信息")
	fmt.Println("  help      显示帮助信息")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  udi-sonar-radar sample")
	fmt.Println("  udi-sonar-radar analyze --hrp hrp.csv --consume consume.csv --udi udi.csv")
	fmt.Println()
}

func printAnalyzeUsage() {
	fmt.Println("analyze子命令用法:")
	fmt.Println("  udi-sonar-radar analyze [参数]")
	fmt.Println()
	fmt.Println("参数:")
	fmt.Println("  --hrp string     HRP入库记录CSV文件路径 (必需)")
	fmt.Println("  --consume string  三级库消耗记录CSV文件路径 (必需)")
	fmt.Println("  --udi string     UDI报到记录CSV文件路径 (必需)")
	fmt.Println("  --config string   配置文件路径 (默认: config.yaml)")
	fmt.Println("  --output-dir      输出目录 (默认: ./output)")
	fmt.Println("  --format string   输出格式: ascii/markdown/both (默认: both)")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  udi-sonar-radar analyze --hrp hrp.csv --consume consume.csv --udi udi.csv")
}

// writeBuildLog 写入构建日志
func writeBuildLog(log *bytes.Buffer) {
	logPath := "build.log"
	if err := os.WriteFile(logPath, []byte(log.String()), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "警告: 无法写入构建日志: %v\n", err)
	}
}