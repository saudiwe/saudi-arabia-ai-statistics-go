# Saudi Arabia AI Statistics 2026 - Go package

Go accessor for **Saudi Arabia AI Statistics 2026**, an open dataset of 19 official indicators on AI adoption, investment and governance in Saudi Arabia (sources: SDAIA, GASTAT, Ministry of Commerce), published by SaudiWe (Riyadh).

- Data portal (bilingual, CSV/JSON downloads): https://saudiwe.com/data/
- Canonical page: https://saudiwe.com/en/saudi-arabia-ai-statistics-2026/
- Zenodo DOI: https://doi.org/10.5281/zenodo.25190857
- Harvard Dataverse DOI: https://doi.org/10.7910/DVN/2K9SYL

## Usage

```go
import saudiwe "github.com/saudiwe/saudi-arabia-ai-statistics-go"

for _, s := range saudiwe.Statistics {
    println(s.Statistic, s.Value, s.AsOf)
}
```

## Licence

Data: CC BY 4.0. Go wrapper: MIT (see LICENSE).

Author: Khaled Al-Turki, SaudiWe, Riyadh - info@saudiwe.com
