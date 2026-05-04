# UDI-Sonar-Radar - 耗材三联追溯声纳雷达

HRP入库记录、三级库消耗记录、UDI追溯平台报到记录三者从未被连用分析。用声纳/雷达图UI展示耗材数据覆盖盲区，自动标出「有消耗无入库报到」「入库晚于消耗」等断点，生成可导出给审计人员的对账差异台账和会签材料。

## Features

- **ASCII Sonar Radar Chart**: Uses terminal characters to draw radar chart with three axes representing HRP inbound, tier-3 warehouse consumption, and UDI report coverage; blind spots marked in red
- **Five Breakpoint Type Detection**:
  1. Consumption without inbound report
  2. Inbound later than consumption
  3. Consumption later than UDI report
  4. Inbound and UDI quantity mismatch
  5. Inbound without consumption
- **Timeline Alignment Engine**: Aligns three-source data by batch number + time window
- **Sign-off Version Difference Ledger**: Markdown format, supports import into department meeting materials
- **Sample Data Generator**: Demo without real data

## Tech Stack

- Golang (CLI implementation)
- Standard library flag (no external dependencies)
- Pure ASCII character rendering

## Installation

```bash
go install github.com/yourname/udi-sonar-radar@latest
```

Or download precompiled binaries for your platform.

## Quick Start

### 3 Steps

1. **Install**: Download or compile the binary
2. **Prepare CSVs**: Prepare three CSV files (HRP inbound, tier-3 warehouse consumption, UDI report)
3. **Run analysis**:
```bash
udi-sonar-radar analyze --hrp hrp.csv --consume consume.csv --udi udi.csv
```

### Generate Sample Data

```bash
udi-sonar-radar sample
```

Generates three sample CSV files in the sample/ directory.

### Full Analysis Example

```bash
# Generate sample data
udi-sonar-radar sample

# Run analysis
udi-sonar-radar analyze \
  --hrp sample/hrp_in.csv \
  --consume sample/consume.csv \
  --udi sample/udi_report.csv
```

## Input File Formats

### HRP Inbound Record (CSV)

| Column | Description | Required |
|--------|-------------|----------|
| batch_no | Batch number | Yes |
| material_code | Material code | Yes |
| material_name | Material name | Yes |
| quantity | Quantity | Yes |
| in_time | Inbound time | Yes |
| supplier | Supplier | No |

### Tier-3 Warehouse Consumption Record (CSV)

| Column | Description | Required |
|--------|-------------|----------|
| batch_no | Batch number | Yes |
| material_code | Material code | Yes |
| patient_id | Patient ID | Yes |
| dept_code | Department code | Yes |
| quantity | Quantity | Yes |
| consume_time | Consumption time | Yes |

### UDI Report Record (CSV)

| Column | Description | Required |
|--------|-------------|----------|
| di | DI | Yes |
| pi | PI | Yes |
| batch_no | Batch number | Yes |
| device_serial | Device serial number | No |
| report_time | Report time | Yes |
| reporter | Reporter | No |

## Output

### ASCII Sonar Radar Chart

```
          HRP Inbound
             ↑
             │
    0.8    ──┼──    0.9
             │
  ←─────────────────→
 UDI Report   |   Tier-3 Consumption
             │
             ↓
```

- Center point: All three sources match perfectly
- Larger axis distance = larger blind spot = more serious breakpoints
- Red markers: Detected anomalies

### Markdown Ledger

Generated difference ledger includes:
- Generation timestamp and statistical summary
- Difference details grouped by type
- Each difference includes: type, description, responsible party, suggested action
- Sign-off section (for multi-department signing)

## Configuration

config.yaml.example provides full configuration options:

```yaml
time_window_days: 7        # Time window tolerance in days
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
output_dir: ./output/      # Ledger output directory
```

## Command Line

```
udi-sonar-radar [command]

Available commands:
  analyze  Analyze three CSV files, output radar chart and ledger
  sample   Generate sample data to sample/ directory
  version  Show version info

analyze subcommand flags:
  --hrp string      HRP inbound record CSV path
  --consume string  Tier-3 warehouse consumption CSV path
  --udi string      UDI report CSV path
  --config string   Config file path (default config.yaml)
  --output-dir      Ledger output directory (default ./output/)
  --format string   Output format: ascii/markdown/both (default both)
  --time-window int Time window in days (default 7)
```

## Sample Data

The sample/ directory contains pre-generated sample data:
- hrp_in.csv: 20 HRP inbound records, covering 10 batch numbers
- consume.csv: 25 tier-3 warehouse consumption records, partially matched with HRP
- udi_report.csv: 15 UDI report records, partially matched with HRP

Sample data contains at least 1 case of each of the 5 breakpoint types for validation.

## FAQ

**Q: Column not found error?**
A: Check if CSV column names match config.yaml.example, or specify custom config with --config.

**Q: Garbled radar chart?**
A: Ensure terminal supports UTF-8 encoding, or use --format markdown for ledger only.

**Q: How to handle large datasets?**
A: Program uses streaming processing, supports 100k+ records by default.

## Project Structure

```
udi-sonar-radar/
├── cmd/                    # CLI entry point
├── internal/
│   ├── config/            # Configuration loading
│   ├── engine/            # Alignment engine and breakpoint detection
│   ├── models/            # Data models
│   ├── parser/            # CSV parser
│   └── renderer/          # Renderer
├── sample/                # Sample data directory
├── .gitignore
├── go.mod
├── go.sum
├── README.md
└── buymeacoffee.png
```

## License

MIT
