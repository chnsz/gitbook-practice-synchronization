package nav_test

import (
	"strings"
	"testing"

	"github.com/chnsz/gitbook-practice-synchronization/internal/nav"
)

func TestExcerptAADEnglishKeepsDefinitionWithinBudget(t *testing.T) {
	index := `# Introduction

## What is Advanced Anti-DDoS (AAD)

Advanced Anti-DDoS (AAD) is a professional DDoS protection service provided by Huawei Cloud. It is designed to protect Internet servers and applications from distributed denial-of-service (DDoS) attacks and other malicious traffic. AAD provides comprehensive protection capabilities, including DDoS traffic cleaning, CC (Challenge Collapsar) attack protection, and intelligent traffic analysis, ensuring the availability and stability of your online services.

AAD offers flexible deployment modes.

## Best Practices Overview
`
	want := "Advanced Anti-DDoS (AAD) is a professional DDoS protection service provided by Huawei Cloud. It is designed to protect Internet servers and applications from distributed denial-of-service (DDoS) attacks and other malicious traffic."
	got := nav.ExcerptWhatIsParagraph(index, nav.EnUS)
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if utf8RuneCount(got) > 320 {
		t.Fatalf("excerpt too long: %d", utf8RuneCount(got))
	}
	if strings.Contains(got, "intelligent traffic analysis") {
		t.Fatalf("should drop the third sentence: %q", got)
	}
	heading, _ := nav.ReadmeNavFromIndex(index, nav.EnUS, "AAD")
	if heading != "Advanced Anti-DDoS (AAD) Best Practices" {
		t.Fatalf("heading=%q", heading)
	}
}

func TestExcerptAntiDDoSEnglishFallsBackToFirstSentence(t *testing.T) {
	index := `# Introduction

## What is Anti-DDoS

Anti-DDoS (Anti-Distributed Denial of Service) is a distributed denial-of-service attack protection service provided by Huawei Cloud, which can effectively protect public IPs from DDoS attacks and ensure stable business operations. Anti-DDoS service provides two protection modes: Basic Protection and Professional Protection. Basic Protection provides free DDoS attack protection capabilities for Huawei Cloud users. When a DDoS attack is detected, the system will automatically start traffic cleaning, filter out attack traffic, and only forward normal traffic to the origin server.

Anti-DDoS service supports protection against multiple attack types.

## Best Practices Overview
`
	want := "Anti-DDoS (Anti-Distributed Denial of Service) is a distributed denial-of-service attack protection service provided by Huawei Cloud, which can effectively protect public IPs from DDoS attacks and ensure stable business operations."
	got := nav.ExcerptWhatIsParagraph(index, nav.EnUS)
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if strings.Contains(got, "two protection modes") {
		t.Fatalf("should not keep later sentences once two-sentence excerpt exceeds 320: %q", got)
	}
	heading, blurb := nav.ReadmeNavFromIndex(index, nav.EnUS, "ANTI-DDOS")
	if heading != "Anti-DDoS Best Practices" {
		t.Fatalf("heading=%q", heading)
	}
	if blurb != want {
		t.Fatalf("blurb=%q", blurb)
	}
}

func TestExcerptKeepsTwoEnglishSentencesWhenWithinBudget(t *testing.T) {
	index := `# Introduction

## What is Data Warehouse Service (DWS)

Data Warehouse Service (DWS) is an online analytical processing (OLAP) enterprise-level data warehouse service provided by Huawei Cloud. Built on Huawei Cloud infrastructure and designed for massive data analysis scenarios, DWS delivers high-performance, highly reliable, and easily scalable data warehouse capabilities. Adopting a distributed massively parallel processing (MPP) architecture with columnar storage and a vectorized execution engine, DWS enables fast query and analysis of trillions of records, helping enterprises quickly build data warehouse and business intelligence (BI) applications on the cloud.

DWS offers multiple forms such as standard data warehouse.

## Best Practices Overview
`
	want := "Data Warehouse Service (DWS) is an online analytical processing (OLAP) enterprise-level data warehouse service provided by Huawei Cloud. Built on Huawei Cloud infrastructure and designed for massive data analysis scenarios, DWS delivers high-performance, highly reliable, and easily scalable data warehouse capabilities."
	got := nav.ExcerptWhatIsParagraph(index, nav.EnUS)
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if utf8RuneCount(got) > 320 {
		t.Fatalf("excerpt too long: %d", utf8RuneCount(got))
	}
	if strings.Contains(got, "MPP") {
		t.Fatalf("should stop after two sentences: %q", got)
	}
}

func TestExcerptPacksSentencesWhenOverBudget(t *testing.T) {
	long := strings.Repeat("Word ", 80)
	para := "Alpha service is provided by Huawei Cloud. " + long + "Beta continues with more detail about capabilities. Gamma closes the paragraph."
	index := "# Introduction\n\n## What is Alpha\n\n" + para + "\n\n## Best Practices Overview\n"
	got := nav.ExcerptWhatIsParagraph(index, nav.EnUS)
	if got == "" {
		t.Fatal("empty excerpt")
	}
	if utf8RuneCount(got) > 320 {
		t.Fatalf("excerpt too long: %d", utf8RuneCount(got))
	}
	if !strings.HasSuffix(strings.TrimSpace(got), ".") {
		t.Fatalf("should end on a sentence boundary: %q", got)
	}
	if strings.Contains(got, "Gamma closes") {
		t.Fatalf("should not keep later sentences: %q", got)
	}
}

func TestExcerptAOMEnglishFallsBackToFirstSentence(t *testing.T) {
	index := `# Introduction

## What is Application Operations Management (AOM)

Application Operations Management (AOM) is a one-stop application operations management platform provided by Huawei Cloud, offering enterprises a unified application operations management entry point. AOM helps enterprises achieve automated operations and intelligent management through application monitoring, log management, alarm management, and other functions, improving operational efficiency and quality.

AOM service supports multiple monitoring metrics.

## Best Practices Overview
`
	got := nav.ExcerptWhatIsParagraph(index, nav.EnUS)
	want := "Application Operations Management (AOM) is a one-stop application operations management platform provided by Huawei Cloud, offering enterprises a unified application operations management entry point."
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	heading, _ := nav.ReadmeNavFromIndex(index, nav.EnUS, "AOM")
	if heading != "Application Operations Management (AOM) Best Practices" {
		t.Fatalf("heading=%q", heading)
	}
}

func TestExcerptChineseKeepsTwoSentencesWithinBudget(t *testing.T) {
	index := `# 简介

## 什么是Anti-DDoS（Anti-DDoS）

Anti-DDoS（Anti-Distributed Denial of Service）是华为云提供的分布式拒绝服务攻击防护服务，能够有效防护针对公网IP的DDoS攻击，保障业务的稳定运行。Anti-DDoS服务提供基础防护和专业版防护两种防护模式，基础防护为华为云用户提供免费的DDoS攻击防护能力，当检测到DDoS攻击时，系统会自动启动流量清洗，将攻击流量过滤后，仅将正常流量转发给源站服务器。

Anti-DDoS服务支持多种攻击类型的防护。

## 最佳实践简述
`
	got := nav.ExcerptWhatIsParagraph(index, nav.ZhCN)
	if !strings.HasPrefix(got, "Anti-DDoS（Anti-Distributed Denial of Service）是华为云提供的") {
		t.Fatalf("got=%q", got)
	}
	if !strings.Contains(got, "稳定运行。") || !strings.Contains(got, "源站服务器。") {
		t.Fatalf("expected two complete sentences, got=%q", got)
	}
	if utf8RuneCount(got) > 200 {
		t.Fatalf("excerpt too long: %d", utf8RuneCount(got))
	}
	if strings.Contains(got, "支持多种攻击类型") {
		t.Fatalf("should stop at first paragraph: %q", got)
	}
	heading, _ := nav.ReadmeNavFromIndex(index, nav.ZhCN, "AAD")
	if heading != "Anti-DDoS（Anti-DDoS）最佳实践" {
		t.Fatalf("heading=%q", heading)
	}
}

func TestExcerptChineseDropsThirdSentence(t *testing.T) {
	index := `# 简介

## 什么是关系型数据库服务（RDS）

关系型数据库服务（Relational Database Service，RDS）是华为云提供的高可用、高性能、易扩展的关系型数据库云服务，支持MySQL、PostgreSQL、SQL Server、MariaDB等多种数据库引擎。RDS提供自动备份、监控告警、弹性扩容、读写分离等功能，能够满足企业级应用的数据库需求。RDS具备高可用性、数据安全性和易用性等特点，支持与ECS、CCE、FunctionGraph等服务的无缝集成。

作为华为云的核心数据库服务之一，RDS支持多种数据库引擎和部署模式。

## 最佳实践简述
`
	got := nav.ExcerptWhatIsParagraph(index, nav.ZhCN)
	if !strings.Contains(got, "多种数据库引擎。") || !strings.Contains(got, "数据库需求。") {
		t.Fatalf("expected first two sentences, got=%q", got)
	}
	if strings.Contains(got, "无缝集成") {
		t.Fatalf("should drop the third sentence: %q", got)
	}
	if utf8RuneCount(got) > 200 {
		t.Fatalf("excerpt too long: %d", utf8RuneCount(got))
	}
}

func utf8RuneCount(s string) int {
	return len([]rune(s))
}
