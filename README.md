# UDI-Sonar-Radar - 耗材三联追溯声纳雷达

HRP入库记录、三级库消耗记录、UDI追溯平台报到记录三者从未被连用分析。用声纳/雷达图UI展示耗材数据覆盖盲区，自动标出「有消耗无入库报到」「入库晚于消耗」等断点，生成可导出给审计人员的对账差异台账和会签材料。

## 功能特性

- **声纳雷达图ASCII渲染**：用终端字符绘制雷达图，三个轴分别代表HRP入库、三级库消耗、UDI报到覆盖情况，盲区标红
- **五种断点类型检测**：
  1. 有消耗无入库报到
  2. 入库晚于消耗
  3. 消耗晚于UDI报到
  4. 入库与UDI数量不匹配
  5. 无消耗有入库
- **时间线对齐引擎**：按批次号+时间窗口将三源数据对齐
- **会签版差异台账**：Markdown格式，支持导入科务会材料
- **示例数据生成器**：无需真实数据即可演示

## 技术栈

- Golang（CLI实现）
- 标准库flag（无外部依赖）
- 纯ASCII字符渲染

## 安装方法

```bash
go install github.com/yourname/udi-sonar-radar@latest
```

或下载对应平台的预编译二进制文件。

## 快速开始

### 3步上手

1. **安装**：下载或编译二进制文件
2. **准备CSV**：准备三个CSV文件（HRP入库、三级库消耗、UDI报到）
3. **运行分析**：
```bash
udi-sonar-radar analyze --hrp hrp.csv --consume consume.csv --udi udi.csv
```

### 生成示例数据

```bash
udi-sonar-radar sample
```

将在sample/目录下生成三个示例CSV文件。

### 完整分析示例

```bash
# 生成示例数据
udi-sonar-radar sample

# 运行分析
udi-sonar-radar analyze \
  --hrp sample/hrp_in.csv \
  --consume sample/consume.csv \
  --udi sample/udi_report.csv
```

## 输入文件格式

### HRP入库记录 (CSV)

| 列名 | 说明 | 必填 |
|------|------|------|
| batch_no | 批次号 | 是 |
| material_code | 物资编码 | 是 |
| material_name | 物资名称 | 是 |
| quantity | 数量 | 是 |
| in_time | 入库时间 | 是 |
| supplier | 供应商 | 否 |

### 三级库消耗记录 (CSV)

| 列名 | 说明 | 必填 |
|------|------|------|
| batch_no | 批次号 | 是 |
| material_code | 物资编码 | 是 |
| patient_id | 患者ID | 是 |
| dept_code | 科室编码 | 是 |
| quantity | 数量 | 是 |
| consume_time | 消耗时间 | 是 |

### UDI报到记录 (CSV)

| 列名 | 说明 | 必填 |
|------|------|------|
| di | DI | 是 |
| pi | PI | 是 |
| batch_no | 批次号 | 是 |
| device_serial | 设备序列号 | 否 |
| report_time | 报到时间 | 是 |
| reporter | 报到人 | 否 |

## 输出说明

### ASCII声纳雷达图

```
          HRP入库
             ↑
             │
    0.8    ──┼──    0.9
             │
  ←─────────────────→
 UDI报到    │    三级库消耗
             │
             ↓
```

- 中心点：三源数据完全匹配
- 轴间距离越大 = 盲区越大 = 断点越严重
- 红色标记：检测到的异常点

### Markdown台账

生成的差异台账包含：
- 生成时间和统计摘要
- 按类型分组的差异明细
- 每条差异包含：类型、描述、责任方、建议操作
- 会签栏（供多部门签字）

## 配置文件

config.yaml.example 提供完整配置项：

```yaml
time_window_days: 7        # 时间窗口容差天数
hrp_columns:
  batch_no: batch_no
  material_code: material_code
  material_name: material_name
  quantity: quantity
  in_time: in_time
  supplier: supplier
consume_columns:
  batch_no: batch_no
  material_code: material_code
  patient_id: patient_id
  dept_code: dept_code
  quantity: quantity
  consume_time: consume_time
udi_columns:
  di: di
  pi: pi
  batch_no: batch_no
  device_serial: device_serial
  report_time: report_time
  reporter: reporter
output_format: both        # ascii/markdown/both
output_dir: ./output/      # 台账输出目录
```

## 命令行参数

```
udi-sonar-radar [command]

可用命令：
  analyze  分析三个CSV文件，输出雷达图和台账
  sample   生成示例数据到sample/目录
  version  显示版本信息

analyze子命令参数：
  --hrp string      HRP入库记录CSV路径
  --consume string  三级库消耗记录CSV路径
  --udi string      UDI报到记录CSV路径
  --config string   配置文件路径（默认config.yaml）
  --output-dir      台账输出目录（默认./output/）
  --format string   输出格式：ascii/markdown/both（默认both）
  --time-window int 时间窗口天数（默认7天）
```

## 示例数据说明

sample/目录包含预生成的示例数据：
- `hrp_in.csv`：20条HRP入库记录，覆盖10个批次号
- `consume.csv`：25条三级库消耗记录，与HRP部分匹配
- `udi_report.csv`：15条UDI报到记录，与HRP部分匹配

示例数据包含5种断点类型各至少1个案例，用于验证检测逻辑。

## 常见问题

**Q: 提示找不到列？**
A: 检查CSV列名是否与config.yaml.example中的配置一致，或通过--config指定自定义配置文件。

**Q: 雷达图显示乱码？**
A: 确保终端支持UTF-8编码，或使用--format markdown只输出台账。

**Q: 如何处理大体量数据？**
A: 程序使用流式处理，默认支持十万级记录分析。

## 项目结构

```
udi-sonar-radar/
├── cmd/                    # CLI入口
├── internal/
│   ├── config/            # 配置加载
│   ├── engine/            # 对齐引擎和断点检测
│   ├── models/            # 数据模型
│   ├── parser/            # CSV解析器
│   └── renderer/          # 渲染器
├── sample/                # 示例数据目录
├── .gitignore
├── go.mod
├── go.sum
├── README.md
└── buymeacoffee.png
```

## License

MIT

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |