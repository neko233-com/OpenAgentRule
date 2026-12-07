package spec

import (
	"fmt"
	"regexp"
	"strings"
)

type Requirement struct {
	Name string
	Body string
}

type Delta struct {
	Added    []Requirement
	Modified []Requirement
	Removed  []string
}

var requirementHeading = regexp.MustCompile(`(?m)^### Requirement:\s*(.+?)\s*$`)
var nextH2Heading = regexp.MustCompile(`(?m)^##\s+`)

func ParseDelta(markdown string) (Delta, error) {
	var delta Delta
	sections, err := splitSections(markdown)
	if err != nil {
		return delta, err
	}
	seen := make(map[string]bool)
	for _, section := range sections {
		title, body := section.title, section.body
		kind := strings.ToLower(strings.TrimSpace(title))
		knownKind := kind == "added requirements" || kind == "modified requirements" || kind == "removed requirements"
		if !knownKind {
			if strings.TrimSpace(body) != "" {
				return delta, fmt.Errorf("unknown non-empty delta section %q", title)
			}
			continue
		}
		if seen[kind] {
			return delta, fmt.Errorf("duplicate delta section %q", title)
		}
		seen[kind] = true
		requirements, err := parseRequirements(body)
		if err != nil {
			return delta, err
		}
		for _, requirement := range requirements {
			key := kind + "\x00" + requirement.Name
			if seen[key] {
				return delta, fmt.Errorf("duplicate requirement %q in %s", requirement.Name, title)
			}
			seen[key] = true
			switch {
			case kind == "added requirements":
				delta.Added = append(delta.Added, requirement)
			case kind == "modified requirements":
				delta.Modified = append(delta.Modified, requirement)
			default:
				delta.Removed = append(delta.Removed, requirement.Name)
			}
		}
	}
	return delta, nil
}

type deltaSection struct {
	title string
	body  string
}

func splitSections(markdown string) ([]deltaSection, error) {
	markdown = strings.TrimPrefix(markdown, "\ufeff")
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	var result []deltaSection
	var current *deltaSection
	flush := func() {
		if current != nil {
			current.body = strings.TrimSpace(current.body)
			result = append(result, *current)
		}
	}
	var prefix []string
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			flush()
			current = &deltaSection{title: strings.TrimSpace(strings.TrimPrefix(line, "## "))}
			continue
		}
		if current == nil {
			prefix = append(prefix, line)
			continue
		}
		current.body += line + "\n"
	}
	flush()
	for _, line := range prefix {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "<!--") && !strings.HasPrefix(trimmed, "-->") {
			return nil, fmt.Errorf("delta prose before the first ## section is not allowed")
		}
	}
	return result, nil
}

func parseRequirements(body string) ([]Requirement, error) {
	matches := requirementHeading.FindAllStringSubmatchIndex(body, -1)
	if len(matches) == 0 {
		return nil, nil
	}
	var requirements []Requirement
	for i, match := range matches {
		start := match[0]
		end := len(body)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		name := strings.TrimSpace(body[match[2]:match[3]])
		section := strings.TrimSpace(body[start:end])
		if name == "" {
			return nil, fmt.Errorf("requirement name cannot be empty")
		}
		requirements = append(requirements, Requirement{Name: name, Body: section})
	}
	return requirements, nil
}

func ValidateDelta(deltaMarkdown, baseline string) error {
	delta, err := ParseDelta(deltaMarkdown)
	if err != nil {
		return err
	}
	var problems []string
	known := RequirementNames(baseline)
	for _, requirement := range delta.Added {
		if strings.Contains(requirement.Body, "MUST") == false && strings.Contains(requirement.Body, "SHALL") == false {
			problems = append(problems, fmt.Sprintf("ADDED %q must contain MUST or SHALL", requirement.Name))
		}
		if !strings.Contains(requirement.Body, "#### Scenario:") {
			problems = append(problems, fmt.Sprintf("ADDED %q needs at least one scenario", requirement.Name))
		}
		if known[requirement.Name] {
			problems = append(problems, fmt.Sprintf("ADDED %q already exists in the main spec; use MODIFIED", requirement.Name))
		}
	}
	for _, requirement := range delta.Modified {
		if !known[requirement.Name] {
			problems = append(problems, fmt.Sprintf("MODIFIED %q does not exist in the main spec; use ADDED or fix the name", requirement.Name))
		}
		if !strings.Contains(requirement.Body, "#### Scenario:") {
			problems = append(problems, fmt.Sprintf("MODIFIED %q needs at least one scenario", requirement.Name))
		}
	}
	for _, name := range delta.Removed {
		if !known[name] {
			problems = append(problems, fmt.Sprintf("REMOVED %q does not exist in the main spec", name))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n- "))
	}
	return nil
}

func RequirementNames(markdown string) map[string]bool {
	result := make(map[string]bool)
	for _, match := range requirementHeading.FindAllStringSubmatch(markdown, -1) {
		result[strings.TrimSpace(match[1])] = true
	}
	return result
}

func Merge(capability, baseline, deltaMarkdown string) (string, error) {
	delta, err := ParseDelta(deltaMarkdown)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(baseline) == "" {
		baseline = fmt.Sprintf("# %s Specification\n\n## Purpose\n\n%s behavior and requirements.\n\n## Requirements\n", capability, capability)
	}
	for _, requirement := range delta.Removed {
		baseline = removeRequirement(baseline, requirement)
	}
	for _, requirement := range delta.Modified {
		if !RequirementNames(baseline)[requirement.Name] {
			return "", fmt.Errorf("cannot modify unknown requirement %q", requirement.Name)
		}
		baseline = replaceRequirement(baseline, requirement)
	}
	for _, requirement := range delta.Added {
		if RequirementNames(baseline)[requirement.Name] {
			return "", fmt.Errorf("requirement %q already exists", requirement.Name)
		}
		baseline = insertRequirement(baseline, requirement.Body)
	}
	return ensureRequirementsHeading(strings.TrimRight(baseline, "\n") + "\n"), nil
}

func removeRequirement(markdown, name string) string {
	matches := requirementHeading.FindAllStringSubmatchIndex(markdown, -1)
	for i, match := range matches {
		if strings.TrimSpace(markdown[match[2]:match[3]]) != name {
			continue
		}
		end := requirementEnd(markdown, match[0], len(markdown), i+1 < len(matches), func() int { return matches[i+1][0] })
		return strings.TrimRight(markdown[:match[0]], "\n") + "\n\n" + strings.TrimLeft(markdown[end:], "\n")
	}
	return markdown
}

func replaceRequirement(markdown string, requirement Requirement) string {
	matches := requirementHeading.FindAllStringSubmatchIndex(markdown, -1)
	for i, match := range matches {
		if strings.TrimSpace(markdown[match[2]:match[3]]) != requirement.Name {
			continue
		}
		end := requirementEnd(markdown, match[0], len(markdown), i+1 < len(matches), func() int { return matches[i+1][0] })
		return strings.TrimRight(markdown[:match[0]], "\n") + "\n\n" + requirement.Body + "\n\n" + strings.TrimLeft(markdown[end:], "\n")
	}
	return markdown
}

func requirementEnd(markdown string, requirementStart, eof int, hasNext bool, nextRequirement func() int) int {
	end := eof
	if hasNext {
		end = nextRequirement()
	}
	rest := markdown[requirementStart:]
	if match := nextH2Heading.FindStringIndex(rest[len("### Requirement:"):]); match != nil {
		candidate := requirementStart + len("### Requirement:") + match[0]
		if candidate < end {
			return candidate
		}
	}
	return end
}

func insertRequirement(markdown, body string) string {
	heading := regexp.MustCompile(`(?m)^##\s+Requirements\s*$`).FindStringIndex(markdown)
	if heading == nil {
		return appendRequirement(markdown, body)
	}
	rest := markdown[heading[1]:]
	next := nextH2Heading.FindStringIndex(rest)
	if next == nil {
		return appendRequirement(markdown, body)
	}
	position := heading[1] + next[0]
	prefix := strings.TrimRight(markdown[:position], "\n")
	suffix := strings.TrimLeft(markdown[position:], "\n")
	return prefix + "\n\n" + strings.TrimSpace(body) + "\n\n" + suffix
}

func appendRequirement(markdown, body string) string {
	return strings.TrimRight(markdown, "\n") + "\n\n" + strings.TrimSpace(body) + "\n"
}

func ensureRequirementsHeading(markdown string) string {
	if strings.Contains(markdown, "## Requirements") {
		return markdown
	}
	return strings.TrimRight(markdown, "\n") + "\n\n## Requirements\n"
}
