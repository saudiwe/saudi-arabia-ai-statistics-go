// Package saudiwe provides the Saudi Arabia AI Statistics 2026 open dataset.
//
// Data portal: https://saudiwe.com/data/
// Canonical page: https://saudiwe.com/en/saudi-arabia-ai-statistics-2026/
// Zenodo DOI: https://doi.org/10.5281/zenodo.25190857
// Harvard Dataverse DOI: https://doi.org/10.7910/DVN/2K9SYL
//
// 19 official indicators on AI adoption, investment and governance in
// Saudi Arabia (sources: SDAIA, GASTAT, Ministry of Commerce).
// Data licence: CC BY 4.0. Wrapper licence: MIT.
// Author: Khaled Al-Turki, SaudiWe (Riyadh), info@saudiwe.com.
package saudiwe

// Statistic is one official indicator from the dataset.
type Statistic struct {
	Statistic string
	Value     string
	Change    string
	Source    string
	SourceURL string
	AsOf      string
}

// PortalURL is the bilingual data portal with CSV/JSON downloads.
const PortalURL = "https://saudiwe.com/data/"

// ZenodoDOI is the Zenodo permanent DOI for the dataset.
const ZenodoDOI = "https://doi.org/10.5281/zenodo.25190857"

// HarvardDataverseDOI is the Harvard Dataverse permanent DOI.
const HarvardDataverseDOI = "https://doi.org/10.7910/DVN/2K9SYL"

// Statistics holds the 19 official indicators (CC BY 4.0).
var Statistics = []Statistic{
	{Statistic: "AI-related business registrations (active)", Value: "24693", Change: "+31% YoY", Source: "Saudi Ministry of Commerce via SPA", SourceURL: "https://spa.gov.sa/en/N2735093", AsOf: "2026-Q3"},
	{Statistic: "Cloud computing business registrations (active)", Value: "7362", Change: "+35% YoY", Source: "Saudi Ministry of Commerce via SPA", SourceURL: "https://spa.gov.sa/en/N2735093", AsOf: "2026-Q3"},
	{Statistic: "Cybersecurity business registrations (active)", Value: "11274", Change: "+22% YoY", Source: "Saudi Ministry of Commerce via SPA", SourceURL: "https://spa.gov.sa/en/N2735093", AsOf: "2026-Q3"},
	{Statistic: "Know what AI is (% of Saudis surveyed)", Value: "84", Change: "", Source: "SDAIA State of AI study", SourceURL: "https://sdaia.gov.sa/en/MediaCenter/KnowledgeCenter/ResearchLibrary/State-of-AI.pdf", AsOf: "2026"},
	{Statistic: "Know real-world AI uses (% of Saudis surveyed)", Value: "74", Change: "", Source: "SDAIA State of AI study", SourceURL: "https://sdaia.gov.sa/en/MediaCenter/KnowledgeCenter/ResearchLibrary/State-of-AI.pdf", AsOf: "2026"},
	{Statistic: "People trained under SAMAI", Value: "1200000", Change: "1.2M+ by July 2026", Source: "SDAIA State of AI study", SourceURL: "https://sdaia.gov.sa/en/MediaCenter/KnowledgeCenter/ResearchLibrary/State-of-AI.pdf", AsOf: "2026-07"},
	{Statistic: "Total AI training beneficiaries", Value: "1560000", Change: "1.56M+ incl. 14495+ specialists", Source: "SDAIA June 2026 statement", SourceURL: "https://me.peoplemattersglobal.com/news/economy-policy/saudi-arabia-expands-ai-push-as-training-reaches-more-than-15-million-citizens-52251", AsOf: "2026-06"},
	{Statistic: "Tech graduates 2021-2025", Value: "69300", Change: "69.3K+", Source: "SDAIA State of AI study", SourceURL: "https://sdaia.gov.sa/en/MediaCenter/KnowledgeCenter/ResearchLibrary/State-of-AI.pdf", AsOf: "2025"},
	{Statistic: "AI talent density growth (% per year)", Value: "15", Change: "", Source: "SDAIA State of AI study", SourceURL: "https://sdaia.gov.sa/en/MediaCenter/KnowledgeCenter/ResearchLibrary/State-of-AI.pdf", AsOf: "2026"},
	{Statistic: "Government bodies with an AI strategy (%)", Value: "90", Change: "", Source: "SDAIA State of AI study", SourceURL: "https://sdaia.gov.sa/en/MediaCenter/KnowledgeCenter/ResearchLibrary/State-of-AI.pdf", AsOf: "2026"},
	{Statistic: "Government bodies using or developing AI (%)", Value: "97", Change: "", Source: "SDAIA State of AI study", SourceURL: "https://sdaia.gov.sa/en/MediaCenter/KnowledgeCenter/ResearchLibrary/State-of-AI.pdf", AsOf: "2026"},
	{Statistic: "AI use among internet-using establishments (%)", Value: "33.1", Change: "27.6% in 2024", Source: "GASTAT", SourceURL: "https://jornews.com/post/160621", AsOf: "2025"},
	{Statistic: "AI use in ICT sector (%)", Value: "61.1", Change: "", Source: "GASTAT", SourceURL: "https://jornews.com/post/160621", AsOf: "2025"},
	{Statistic: "WhatsApp general-purpose AI assistants enforcement date", Value: "2026-12-14", Change: "", Source: "Meta WhatsApp Business Solution Terms 4.7", SourceURL: "https://saudiwe.com/en/whatsapp-ai-assistants-block-december-2026/", AsOf: "2026-12-14"},
	{Statistic: "Twin WhatsApp assistant deadline outside EEA/Turkey/Brazil", Value: "2027-01-04", Change: "", Source: "Twin Meta notice 2026-12-04", SourceURL: "https://thethreshold.media/blog/whatsapp-ai-agent-ban-december-14-instinct-muse-2026", AsOf: "2026-12-04"},
	{Statistic: "UK CMA WhatsApp AI case opened", Value: "2026-12-09", Change: "", Source: "UK Competition and Markets Authority", SourceURL: "https://saudiwe.com/en/whatsapp-ai-assistants-block-december-2026/", AsOf: "2026-12-09"},
	{Statistic: "HUMAIN+ launch date", Value: "2026-11-12", Change: "", Source: "HUMAIN PR Newswire", SourceURL: "https://www.arabnews.com/eye-on-ai/humain-targets-saudi-arabias-ai-skills-gap-with-hands-on-training-3012443", AsOf: "2026-11-12"},
	{Statistic: "HUMAIN+ Riyadh learner places per year", Value: "1500", Change: "", Source: "Arab News", SourceURL: "https://www.arabnews.com/eye-on-ai/humain-targets-saudi-arabias-ai-skills-gap-with-hands-on-training-3012443", AsOf: "2026-11"},
	{Statistic: "Muse Gulf launch date", Value: "2026-12-10", Change: "", Source: "Meta", SourceURL: "https://saudiwe.com/en/saudi-arabia-ai-statistics-2026/", AsOf: "2026-12-10"},
}

// Get returns the statistic with the given exact name, if present.
func Get(name string) (Statistic, bool) {
	for _, s := range Statistics {
		if s.Statistic == name {
			return s, true
		}
	}
	return Statistic{}, false
}
