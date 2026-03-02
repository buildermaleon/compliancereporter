package main

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var (
	framework string
	period    string
	output    string
)

type Report struct {
	Title     string    `json:"title"`
	Framework string    `json:"framework"`
	Period    string    `json:"period"`
	Generated time.Time `json:"generated"`
	Sections  []Section `json:"sections"`
}

type Section struct {
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Items   []Item   `json:"items"`
}

type Item struct {
	Description string `json:"description"`
	Status      string `json:"status"`
}

var frameworks = map[string][]Section{
	"pci-dss": {
		{
			Name: "1.1 - Firewall Configuration",
			Status: "COMPLIANT",
			Items: []Item{
				{"Firewall rules documented", "PASS"},
				{"Inbound restrictions configured", "PASS"},
				{"Outbound restrictions configured", "PASS"},
			},
		},
		{
			Name: "3.1 - Cardholder Data Protection",
			Status: "COMPLIANT",
			Items: []Item{
				{"Data encryption at rest", "PASS"},
				{"Data transmission encryption", "PASS"},
				{"Key management procedures", "PASS"},
			},
		},
		{
			Name: "8.1 - Access Control",
			Status: "REVIEW_REQUIRED",
			Items: []Item{
				{"Unique user IDs", "PASS"},
				{"Password complexity", "FAIL"},
				{"Session timeout", "PASS"},
			},
		},
	},
	"basel-iii": {
		{
			Name: "Capital Requirements",
			Status: "COMPLIANT",
			Items: []Item{
				{"Tier 1 capital ratio > 6%", "PASS"},
				{"Total capital ratio > 8%", "PASS"},
				{"Leverage ratio > 3%", "PASS"},
			},
		},
		{
			Name: "Liquidity Standards",
			Status: "COMPLIANT",
			Items: []Item{
				{"LCR > 100%", "PASS"},
				{"NSFR > 100%", "PASS"},
			},
		},
	},
	"sox": {
		{
			Name: "Section 302 - Disclosure Controls",
			Status: "COMPLIANT",
			Items: []Item{
				{"CEO/CFO certification", "PASS"},
				{"Internal controls documentation", "PASS"},
				{"Control testing completed", "PASS"},
			},
		},
		{
			Name: "Section 404 - Internal Controls",
			Status: "REVIEW_REQUIRED",
			Items: []Item{
				{"Control documentation", "PASS"},
				{"Control testing", "FAIL"},
				{"Management assessment", "PENDING"},
			},
		},
	},
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "compliancereporter",
		Short: "Regulatory compliance report generator",
		Run:   runReport,
	}
	rootCmd.Flags().StringVarP(&framework, "framework", "f", "", "Framework: pci-dss, basel-iii, sox")
	rootCmd.Flags().StringVarP(&period, "period", "p", "Q1-2026", "Reporting period")
	rootCmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")
	rootCmd.MarkFlagRequired("framework")
	rootCmd.Execute()
}

func runReport(cmd *cobra.Command, args []string) {
	fmt.Printf("📋 ComplianceReporter v1.0.0\n")
	fmt.Printf("   Framework: %s\n", framework)
	fmt.Printf("   Period: %s\n\n", period)

	sections, ok := frameworks[framework]
	if !ok {
		fmt.Printf("❌ Unknown framework: %s\n", framework)
		fmt.Printf("   Available: pci-dss, basel-iii, sox\n")
		return
	}

	report := Report{
		Title:     fmt.Sprintf("%s Compliance Report", frameworkToTitle(framework)),
		Framework: framework,
		Period:    period,
		Generated: time.Now(),
		Sections:  sections,
	}

	// Print report
	printReport(report)

	// Write to file if requested
	if output != "" {
		writeReport(report, output)
	}
}

func printReport(report Report) {
	fmt.Printf("═══════════════════════════════════════════════════════════════\n")
	fmt.Printf("  %s\n", report.Title)
	fmt.Printf("═══════════════════════════════════════════════════════════════\n\n")
	
	fmt.Printf("Period:    %s\n", report.Period)
	fmt.Printf("Generated: %s\n\n", report.Generated.Format("2006-01-02 15:04"))
	
	compliant := 0
	review := 0
	fail := 0
	
	for _, section := range report.Sections {
		status := section.Status
		if status == "COMPLIANT" {
			compliant++
		} else if status == "REVIEW_REQUIRED" {
			review++
		} else {
			fail++
		}
		
		statusIcon := "✅"
		if status == "REVIEW_REQUIRED" {
			statusIcon = "⚠️"
		} else if status == "NON_COMPLIANT" {
			statusIcon = "❌"
		}
		
		fmt.Printf("%s %s\n", statusIcon, section.Name)
		fmt.Printf("   Status: %s\n", status)
		
		for _, item := range section.Items {
			itemIcon := "✓"
			if item.Status == "FAIL" {
				itemIcon = "✗"
			} else if item.Status == "PENDING" {
				itemIcon = "○"
			}
			fmt.Printf("   [%s] %s\n", itemIcon, item.Description)
		}
		fmt.Println()
	}
	
	// Summary
	fmt.Printf("───────────────────────────────────────────────────────────────\n")
	fmt.Printf("  SUMMARY\n")
	fmt.Printf("───────────────────────────────────────────────────────────────\n")
	fmt.Printf("  Compliant:        %d\n", compliant)
	fmt.Printf("  Review Required:  %d\n", review)
	fmt.Printf("  Non-Compliant:    %d\n\n", fail)
	
	if fail > 0 {
		fmt.Printf("❌ OVERALL STATUS: NON_COMPLIANT\n")
		fmt.Printf("   Action required for %d section(s)\n", fail)
	} else if review > 0 {
		fmt.Printf("⚠️  OVERALL STATUS: REVIEW_REQUIRED\n")
		fmt.Printf("   %d section(s) need management review\n", review)
	} else {
		fmt.Printf("✅ OVERALL STATUS: COMPLIANT\n")
		fmt.Printf("   All requirements met\n")
	}
}

func writeReport(report Report, filename string) {
	// Simplified - just write text to file
	content := fmt.Sprintf("%s Report - %s\n", report.Framework, report.Period)
	content += fmt.Sprintf("Generated: %s\n\n", report.Generated.Format("2006-01-02 15:04"))
	
	for _, section := range report.Sections {
		content += fmt.Sprintf("\n%s - %s\n", section.Name, section.Status)
		for _, item := range section.Items {
			content += fmt.Sprintf("  - %s: %s\n", item.Status, item.Description)
		}
	}
	
	os.WriteFile(filename, []byte(content), 0644)
	fmt.Printf("\n✅ Report written to: %s\n", filename)
}

func frameworkToTitle(f string) string {
	switch f {
	case "pci-dss":
		return "PCI-DSS"
	case "basel-iii":
		return "Basel III"
	case "sox":
		return "SOX"
	default:
		return f
	}
}
