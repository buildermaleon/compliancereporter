# ComplianceReporter 📋

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Automated regulatory compliance reporting**

</div>

## Overview

ComplianceReporter generates automated compliance reports for banking regulations (PCI-DSS, Basel III, SOX). Reduces manual effort and ensures consistency.

## Features

| Feature | Description |
|---------|-------------|
| 📊 **Multi-Framework** | PCI-DSS, Basel III, SOX |
| 🔄 **Automated** | Scheduled generation |
| 📄 **Professional** | Audit-ready format |
| ⚙️ **Customizable** | Add your controls |
| 📈 **Trend Analysis** | Track over time |

## Installation

```bash
go install github.com/buildermaleon/compliancereporter@latest
```

## Quick Start

```bash
# Generate PCI-DSS report
compliancereporter -f pci-dss -p "Q1-2026"

# Generate Basel III report
compliancereporter -f basel-iii -p "2025"

# Generate SOX report
compliancereporter -f sox -p "Q4-2025"
```

## Usage

```
Flags:
  -f, --framework string   Framework: pci-dss, basel-iii, sox
  -p, --period string     Reporting period (e.g., Q1-2026)
  -o, --output string     Output file
```

## Supported Frameworks

### PCI-DSS (Payment Card Industry)
- Firewall Configuration
- Cardholder Data Protection
- Access Control
- Network Security
- Vulnerability Management

### Basel III (Banking)
- Capital Requirements
- Liquidity Standards
- Leverage Ratio
- Risk Management

### SOX (Sarbanes-Oxley)
- Section 302: Disclosure Controls
- Section 404: Internal Controls
- Section 409: Real-time Disclosure

## Example Output

```
═══════════════════════════════════════════════════════════════
  PCI-DSS Compliance Report
═══════════════════════════════════════════════════════════════

Period:    Q1-2026
Generated: 2026-03-02 11:00

✅ 1.1 - Firewall Configuration
   Status: COMPLIANT

✅ 3.1 - Cardholder Data Protection  
   Status: COMPLIANT

⚠️ 8.1 - Access Control
   Status: REVIEW_REQUIRED

───────────────────────────────────────────────────────────────
  SUMMARY
───────────────────────────────────────────────────────────────
  Compliant:        2
  Review Required:  1
  Non-Compliant:   0

⚠️  OVERALL STATUS: REVIEW_REQUIRED
   1 section(s) need management review
```

## Integration

```go
// Use as library
report := GenerateReport("pci-dss", "Q1-2026")
json, _ := json.Marshal(report)
```

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
