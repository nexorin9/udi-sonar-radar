package sampler

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

// SampleGenerator 生成示例数据
type SampleGenerator struct {
	OutputDir string
}

// NewSampleGenerator 创建采样器
func NewSampleGenerator(outputDir string) *SampleGenerator {
	return &SampleGenerator{OutputDir: outputDir}
}

// GenerateSampleData 生成示例数据到sample/目录
func (g *SampleGenerator) GenerateSampleData() error {
	sampleDir := g.OutputDir
	if sampleDir == "" {
		sampleDir = "sample"
	}

	// 确保sample目录存在
	if err := os.MkdirAll(sampleDir, 0755); err != nil {
		return fmt.Errorf("创建sample目录失败: %w", err)
	}

	// 生成HRP入库记录
	hrpContent := g.GenerateHRP()
	hrpPath := filepath.Join(sampleDir, "hrp_in.csv")
	if err := os.WriteFile(hrpPath, []byte(hrpContent), 0644); err != nil {
		return fmt.Errorf("写入HRP文件失败: %w", err)
	}
	fmt.Printf("  HRP入库记录: %s\n", hrpPath)

	// 生成三级库消耗记录
	consumeContent := g.GenerateConsume()
	consumePath := filepath.Join(sampleDir, "consume.csv")
	if err := os.WriteFile(consumePath, []byte(consumeContent), 0644); err != nil {
		return fmt.Errorf("写入消耗文件失败: %w", err)
	}
	fmt.Printf("  三级库消耗记录: %s\n", consumePath)

	// 生成UDI报到记录
	udiContent := g.GenerateUDI()
	udiPath := filepath.Join(sampleDir, "udi_report.csv")
	if err := os.WriteFile(udiPath, []byte(udiContent), 0644); err != nil {
		return fmt.Errorf("写入UDI文件失败: %w", err)
	}
	fmt.Printf("  UDI报到记录: %s\n", udiPath)

	return nil
}

// GenerateHRP 生成示例HRP数据
func (g *SampleGenerator) GenerateHRP() string {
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

// GenerateConsume 生成示例消耗数据
func (g *SampleGenerator) GenerateConsume() string {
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

// GenerateUDI 生成示例UDI数据
func (g *SampleGenerator) GenerateUDI() string {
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