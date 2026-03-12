package ocr

import (
    "regexp"
    "strings"
    "time"
)

type ParsedItem struct {
    Name       string
    Quantity   int
    AmountCents int64
    LineNo     int
    Confidence float64
}

type ParsedResult struct {
    Merchant   string
    Date       *time.Time
    Subtotal   int64
    Tax        int64
    Tip        int64
    Total      int64
    Confidence float64
    Items      []ParsedItem
}

var (
    totalRE = regexp.MustCompile(`(?i)total\s+([0-9]+\.[0-9]{2})`)
    taxRE   = regexp.MustCompile(`(?i)tax\s+([0-9]+\.[0-9]{2})`)
    tipRE   = regexp.MustCompile(`(?i)tip\s+([0-9]+\.[0-9]{2})`)
    moneyRE = regexp.MustCompile(`([0-9]+\.[0-9]{2})$`)
    dateRE  = regexp.MustCompile(`([0-9]{4}-[0-9]{2}-[0-9]{2})`)
)

func ParseReceipt(text string) ParsedResult {
    lines := strings.Split(text, "\n")
    res := ParsedResult{Confidence: 0.4}

    for i, line := range lines {
        l := strings.TrimSpace(line)
        if l == "" {
            continue
        }

        if res.Merchant == "" && len(l) > 3 {
            res.Merchant = l
        }

        if res.Date == nil {
            if m := dateRE.FindStringSubmatch(l); len(m) == 2 {
                if t, err := time.Parse("2006-01-02", m[1]); err == nil {
                    res.Date = &t
                }
            }
        }

        if m := totalRE.FindStringSubmatch(l); len(m) == 2 {
            res.Total = parseAmount(m[1])
        }
        if m := taxRE.FindStringSubmatch(l); len(m) == 2 {
            res.Tax = parseAmount(m[1])
        }
        if m := tipRE.FindStringSubmatch(l); len(m) == 2 {
            res.Tip = parseAmount(m[1])
        }

        if m := moneyRE.FindStringSubmatch(l); len(m) == 2 {
            amount := parseAmount(m[1])
            name := strings.TrimSpace(strings.TrimSuffix(l, m[1]))
            if name != "" {
                res.Items = append(res.Items, ParsedItem{
                    Name:       name,
                    Quantity:   1,
                    AmountCents: amount,
                    LineNo:     i + 1,
                    Confidence: 0.3,
                })
            }
        }
    }

    if res.Subtotal == 0 && res.Total > 0 {
        res.Subtotal = res.Total - res.Tax - res.Tip
        if res.Subtotal < 0 {
            res.Subtotal = 0
        }
    }

    return res
}

func parseAmount(s string) int64 {
    parts := strings.SplitN(s, ".", 2)
    if len(parts) != 2 {
        return 0
    }
    dollars := parseInt(parts[0])
    cents := parseInt(parts[1])
    if len(parts[1]) == 1 {
        cents *= 10
    }
    return dollars*100 + cents
}

func parseInt(s string) int64 {
    var n int64
    for _, r := range s {
        if r < '0' || r > '9' {
            continue
        }
        n = n*10 + int64(r-'0')
    }
    return n
}
