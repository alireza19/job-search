package search

import (
	"fmt"
	"regexp"
	"strings"
)

var ExperienceOrderClause = "CASE " +
	"WHEN experience LIKE 'Intern%' THEN 1 " +
	"WHEN experience LIKE 'Associate / Junior%' THEN 2 " +
	"WHEN experience LIKE 'Software Engineer%' THEN 3 " +
	"WHEN experience LIKE 'Senior Software Engineer%' THEN 4 " +
	"WHEN experience LIKE 'Staff Software Engineer%' THEN 5 " +
	"WHEN experience LIKE 'Senior Staff Engineer%' THEN 6 " +
	"WHEN experience LIKE 'Principal Engineer%' THEN 7 " +
	"WHEN experience LIKE 'Distinguished Engineer%' THEN 8 " +
	"WHEN experience LIKE 'Fellow / Chief Engineer%' THEN 9 " +
	"ELSE 10 END"

func parseYearsOfExperience(text string) (int, bool) {
	t := strings.ToLower(text)
	patterns := []string{
		`(?m)(\d{1,2})\s*\+\s*(?:years|year|yrs|yr)`,
		`(?m)(\d{1,2})\s*-\s*(\d{1,2})\s*(?:years|year|yrs|yr)`,
		`(?m)(?:at\s+least|min(?:imum)?\s+of?\s*)(\d{1,2})\s*(?:years|year|yrs|yr)`,
		`(?m)(\d{1,2})\s*(?:years|year|yrs|yr)\s+of\s+experience`,
	}

	var found bool
	minYears := 0

	for _, p := range patterns {
		re := regexp.MustCompile(p)
		matches := re.FindAllStringSubmatch(t, -1)
		for _, m := range matches {
			if len(m) >= 2 {
				y := 0
				fmt.Sscanf(m[1], "%d", &y)
				if y > 0 {
					if !found || y < minYears {
						minYears = y
						found = true
					}
				}
			}
		}
	}

	reGeneric := regexp.MustCompile(`(?m)(\d{1,2})\s*(?:years|year|yrs|yr)`)
	idxs := reGeneric.FindAllStringSubmatchIndex(t, -1)
	for _, idx := range idxs {
		if len(idx) < 4 {
			continue
		}
		fullEnd := idx[1]
		numStart, numEnd := idx[2], idx[3]
		lookahead := t[fullEnd:]
		trimmed := lookahead
		if len(trimmed) > 6 {
			trimmed = trimmed[:6]
		}
		trimmed = strings.TrimLeft(trimmed, " ,.;:()[]{}\t\n\r")
		if strings.HasPrefix(trimmed, "old") || strings.HasPrefix(trimmed, "old ") || strings.HasPrefix(trimmed, "old,") || strings.HasPrefix(trimmed, "old.") || strings.HasPrefix(trimmed, " old") {
			continue
		}
		y := 0
		fmt.Sscanf(t[numStart:numEnd], "%d", &y)
		if y > 0 {
			if !found || y < minYears {
				minYears = y
				found = true
			}
		}
	}

	return minYears, found
}

func mapYearsToRank(years int) string {
	switch {
	case years <= 1:
		return "Associate / Junior"
	case years <= 4:
		return "Software Engineer"
	case years <= 7:
		return "Senior Software Engineer"
	case years <= 10:
		return "Staff Software Engineer"
	case years <= 13:
		return "Senior Staff Engineer"
	case years <= 16:
		return "Principal Engineer"
	case years <= 19:
		return "Distinguished Engineer"
	default:
		return "Fellow / Chief Engineer"
	}
}

func mapExperienceQueryValues(value string) []string {
	v := strings.ToLower(strings.TrimSpace(value))
	switch v {
	case "intern", "internship":
		return []string{"Intern"}
	case "associate", "junior", "jr":
		return []string{"Associate / Junior"}
	case "software", "engineer", "software engineer":
		return []string{"Software Engineer"}
	case "senior", "sr", "senior software engineer", "lead":
		return []string{"Senior Software Engineer"}
	case "staff", "staff software engineer":
		return []string{"Staff Software Engineer"}
	case "senior staff", "senior staff engineer":
		return []string{"Senior Staff Engineer"}
	case "principal", "principal engineer":
		return []string{"Principal Engineer"}
	case "distinguished", "distinguished engineer":
		return []string{"Distinguished Engineer"}
	case "chief", "fellow", "chief engineer", "fellow engineer":
		return []string{"Fellow / Chief Engineer"}
	}
	return nil
}

func DetermineExperienceRank(title string, description string, aux string) string {
	tl := strings.ToLower(title + " " + aux)

	switch {
	case strings.Contains(tl, "intern"):
		return "Intern"
	case strings.Contains(tl, "fellow") || strings.Contains(tl, "chief engineer") || strings.Contains(tl, "chief techn"):
		return "Fellow / Chief Engineer"
	case strings.Contains(tl, "distinguished"):
		return "Distinguished Engineer"
	case strings.Contains(tl, "principal"):
		return "Principal Engineer"
	case strings.Contains(tl, "senior staff"):
		return "Senior Staff Engineer"
	case strings.Contains(tl, "staff"):
		return "Staff Software Engineer"
	case strings.Contains(tl, "senior") || strings.Contains(tl, "lead"):
		return "Senior Software Engineer"
	case strings.Contains(tl, "junior") || strings.Contains(tl, "new grad") || strings.Contains(tl, "associate"):
		return "Associate / Junior"
	}

	if years, ok := parseYearsOfExperience(description); ok {
		return mapYearsToRank(years)
	}
	return "Software Engineer"
}
