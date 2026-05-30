package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Subtitle represents a parsed subtitle entry.
type Subtitle struct {
	Index    int
	Start    time.Duration
	End      time.Duration
	StartStr string
	EndStr   string
	Text     []string
}

func main() {
	// Define command-line flags
	fileAPath := flag.String("a", "", "Path to the first subtitle file (primary)")
	fileBPath := flag.String("b", "", "Path to the second subtitle file")
	outputPath := flag.String("o", "merged.srt", "Path to the output merged subtitle file")
	timeMode := flag.String("time-mode", "union", "Timing strategy for merged segments: 'union', 'intersection', 'proximity', 'a', 'b'")
	thresholdMs := flag.Int("threshold", 1000, "Overlap/proximity threshold in milliseconds")

	// Styling flags for File A
	colorA := flag.String("color-a", "", "Font color for file A text (e.g. 'yellow', '#ffffff')")
	italicA := flag.Bool("italic-a", false, "Make file A text italic")
	boldA := flag.Bool("bold-a", false, "Make file A text bold")

	// Styling flags for File B
	colorB := flag.String("color-b", "", "Font color for file B text (e.g. 'cyan', '#cccccc')")
	italicB := flag.Bool("italic-b", false, "Make file B text italic")
	boldB := flag.Bool("bold-b", false, "Make file B text bold")

	flag.Parse()

	// Validate inputs
	if *fileAPath == "" || *fileBPath == "" {
		fmt.Fprintln(os.Stderr, "Error: Both -a and -b flags are required.")
		flag.Usage()
		os.Exit(1)
	}

	// Validate time-mode
	switch *timeMode {
	case "union", "intersection", "proximity", "a", "b":
		// Valid
	default:
		fmt.Fprintf(os.Stderr, "Error: Invalid time-mode '%s'. Must be one of 'union', 'intersection', 'proximity', 'a', 'b'.\n", *timeMode)
		os.Exit(1)
	}

	overlapThreshold := time.Duration(*thresholdMs) * time.Millisecond

	// Load and parse File A
	fmt.Printf("Reading File A: %s...\n", *fileAPath)
	contentA, err := os.ReadFile(*fileAPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading File A: %v\n", err)
		os.Exit(1)
	}
	subsA, err := ParseSRT(string(contentA))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing File A: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Successfully parsed %d subtitle blocks from File A.\n", len(subsA))

	// Load and parse File B
	fmt.Printf("Reading File B: %s...\n", *fileBPath)
	contentB, err := os.ReadFile(*fileBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading File B: %v\n", err)
		os.Exit(1)
	}
	subsB, err := ParseSRT(string(contentB))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing File B: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Successfully parsed %d subtitle blocks from File B.\n", len(subsB))

	// Merge Subtitles
	fmt.Println("Merging subtitles...")
	merged := MergeSubtitles(subsA, subsB, *timeMode, overlapThreshold, *colorA, *colorB, *italicA, *italicB, *boldA, *boldB)
	fmt.Printf("Generated %d merged subtitle blocks.\n", len(merged))

	// Format and write output
	outputContent := FormatSRT(merged)
	err = os.WriteFile(*outputPath, []byte(outputContent), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing merged file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("SUCCESS: Merged subtitles saved to %s\n", *outputPath)
}

// ParseSRT parses raw SRT content into a slice of Subtitle structs.
func ParseSRT(content string) ([]Subtitle, error) {
	var subs []Subtitle
	// Normalize line endings to LF (\n)
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")

	var currentSub *Subtitle
	state := 0 // 0: looking for index, 1: looking for timecode, 2: reading text

	for i, line := range lines {
		line = strings.TrimSpace(line)

		// Handle UTF-8 BOM on the very first line
		if i == 0 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}

		if line == "" {
			if currentSub != nil && state == 2 {
				// Finished reading text for the current subtitle block
				subs = append(subs, *currentSub)
				currentSub = nil
				state = 0
			}
			continue
		}

		switch state {
		case 0:
			// Expecting subtitle index number
			idx, err := strconv.Atoi(line)
			if err != nil {
				// Sometimes index is missing, and this line is actually the timecode.
				if strings.Contains(line, "-->") {
					currentSub = &Subtitle{Index: len(subs) + 1}
					if err := parseTimecode(line, currentSub); err == nil {
						state = 2
						continue
					}
				}
				// Skip random noise/empty lines
				continue
			}
			currentSub = &Subtitle{Index: idx}
			state = 1

		case 1:
			// Expecting timecode line: hh:mm:ss,ms --> hh:mm:ss,ms
			if err := parseTimecode(line, currentSub); err != nil {
				// Malformed timecode line, reset and look for next index
				currentSub = nil
				state = 0
				continue
			}
			state = 2

		case 2:
			// Reading subtitle text lines
			currentSub.Text = append(currentSub.Text, line)
		}
	}

	// Append any trailing subtitle that wasn't followed by a blank line
	if currentSub != nil && state == 2 && len(currentSub.Text) > 0 {
		subs = append(subs, *currentSub)
	}

	return subs, nil
}

func parseTimecode(line string, sub *Subtitle) error {
	parts := strings.Split(line, "-->")
	if len(parts) != 2 {
		return fmt.Errorf("invalid timecode format")
	}

	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])

	startDur, err := parseDuration(startStr)
	if err != nil {
		return fmt.Errorf("invalid start duration: %w", err)
	}

	endDur, err := parseDuration(endStr)
	if err != nil {
		return fmt.Errorf("invalid end duration: %w", err)
	}

	sub.Start = startDur
	sub.End = endDur
	sub.StartStr = startStr
	sub.EndStr = endStr
	return nil
}

func parseDuration(s string) (time.Duration, error) {
	var h, m, sec, ms int
	// Support standard comma ',' separator for milliseconds
	n, err := fmt.Sscanf(s, "%d:%d:%d,%d", &h, &m, &sec, &ms)
	if err != nil || n != 4 {
		// Also support dot '.' separator
		n, err = fmt.Sscanf(s, "%d:%d:%d.%d", &h, &m, &sec, &ms)
		if err != nil || n != 4 {
			return 0, fmt.Errorf("unrecognized duration format: %s", s)
		}
	}

	d := time.Duration(h)*time.Hour +
		time.Duration(m)*time.Minute +
		time.Duration(sec)*time.Second +
		time.Duration(ms)*time.Millisecond

	return d, nil
}

// applyStyle wraps text lines in HTML-like tags supported by most SRT players
func applyStyle(lines []string, color string, italic bool, bold bool) []string {
	if len(lines) == 0 {
		return lines
	}
	styled := make([]string, len(lines))
	for i, line := range lines {
		s := line
		if color != "" {
			s = fmt.Sprintf("<font color=\"%s\">%s</font>", color, s)
		}
		if italic {
			s = fmt.Sprintf("<i>%s</i>", s)
		}
		if bold {
			s = fmt.Sprintf("<b>%s</b>", s)
		}
		styled[i] = s
	}
	return styled
}

// hasOverlap checks if subtitle a and b overlap in time by at least the threshold
func hasOverlap(a, b Subtitle, threshold time.Duration) bool {
	start := max(b.Start, a.Start)

	end := min(b.End, a.End)

	overlap := end - start
	return overlap >= threshold
}

// MergeSubtitles performs timing-based merging and applies style options.
func MergeSubtitles(subsA, subsB []Subtitle, timeMode string, overlapThreshold time.Duration,
	colorA, colorB string, italicA, italicB, boldA, boldB bool) []Subtitle {

	if timeMode == "proximity" {
		return mergeByProximity(subsA, subsB, overlapThreshold, colorA, colorB, italicA, italicB, boldA, boldB)
	}

	var merged []Subtitle
	mergedB := make(map[int]bool)

	for _, a := range subsA {
		var matchedB []Subtitle
		for _, b := range subsB {
			if hasOverlap(a, b, overlapThreshold) {
				matchedB = append(matchedB, b)
				mergedB[b.Index] = true
			}
		}

		if len(matchedB) > 0 {
			// Apply styles to File A texts
			textA := applyStyle(a.Text, colorA, italicA, boldA)

			// Combine all matching B lines and apply styles
			var textB []string
			for _, b := range matchedB {
				textB = append(textB, applyStyle(b.Text, colorB, italicB, boldB)...)
			}

			// Merge texts
			combinedText := append([]string{}, textA...)
			combinedText = append(combinedText, textB...)

			// Establish merged timing interval
			start := a.Start
			end := a.End

			switch timeMode {
			case "union":
				for _, b := range matchedB {
					if b.Start < start {
						start = b.Start
					}
					if b.End > end {
						end = b.End
					}
				}
			case "intersection":
				for _, b := range matchedB {
					if b.Start > start {
						start = b.Start
					}
					if b.End < end {
						end = b.End
					}
				}
			case "b":
				start = matchedB[0].Start
				end = matchedB[len(matchedB)-1].End
			}

			merged = append(merged, Subtitle{
				Start: start,
				End:   end,
				Text:  combinedText,
			})
		} else {
			// No overlapping subtitles from track B; keep A only
			merged = append(merged, Subtitle{
				Start: a.Start,
				End:   a.End,
				Text:  applyStyle(a.Text, colorA, italicA, boldA),
			})
		}
	}

	// Add all subtitles from B that had zero overlaps with A
	for _, b := range subsB {
		if !mergedB[b.Index] {
			merged = append(merged, Subtitle{
				Start: b.Start,
				End:   b.End,
				Text:  applyStyle(b.Text, colorB, italicB, boldB),
			})
		}
	}

	// Chronologically sort all subtitles by Start time, and then End time
	sort.Slice(merged, func(i, j int) bool {
		if merged[i].Start == merged[j].Start {
			return merged[i].End < merged[j].End
		}
		return merged[i].Start < merged[j].Start
	})

	// Re-assign sequential indices
	for i := range merged {
		merged[i].Index = i + 1
	}

	return merged
}

// mergeByProximity matches subtitles by closest start-time within the threshold.
// Each B subtitle is paired with the A subtitle whose start time is nearest.
// Merged blocks use File A's timing. Unmatched B blocks are appended standalone.
func mergeByProximity(subsA, subsB []Subtitle, threshold time.Duration,
	colorA, colorB string, italicA, italicB, boldA, boldB bool) []Subtitle {

	// For each B subtitle, find the closest A subtitle by start-time
	matches := make(map[int][]Subtitle) // key = index into subsA
	assignedB := make(map[int]bool)     // key = B subtitle's Index field

	for _, b := range subsB {
		bestIdx := -1
		var minDiff time.Duration = -1

		for i, a := range subsA {
			diff := b.Start - a.Start
			if diff < 0 {
				diff = -diff
			}

			if diff <= threshold {
				if minDiff == -1 || diff < minDiff {
					minDiff = diff
					bestIdx = i
				}
			}
		}

		if bestIdx != -1 {
			matches[bestIdx] = append(matches[bestIdx], b)
			assignedB[b.Index] = true
		}
	}

	var merged []Subtitle

	// Build merged list: A blocks with their matched B text
	for i, a := range subsA {
		textA := applyStyle(a.Text, colorA, italicA, boldA)
		combinedText := append([]string{}, textA...)

		if matchedB, ok := matches[i]; ok {
			for _, b := range matchedB {
				combinedText = append(combinedText, applyStyle(b.Text, colorB, italicB, boldB)...)
			}
		}

		merged = append(merged, Subtitle{
			Start: a.Start,
			End:   a.End,
			Text:  combinedText,
		})
	}

	// Append unmatched B blocks as standalone segments
	for _, b := range subsB {
		if !assignedB[b.Index] {
			merged = append(merged, Subtitle{
				Start: b.Start,
				End:   b.End,
				Text:  applyStyle(b.Text, colorB, italicB, boldB),
			})
		}
	}

	// Chronologically sort
	sort.Slice(merged, func(i, j int) bool {
		if merged[i].Start == merged[j].Start {
			return merged[i].End < merged[j].End
		}
		return merged[i].Start < merged[j].Start
	})

	// Re-assign sequential indices
	for i := range merged {
		merged[i].Index = i + 1
	}

	return merged
}

// FormatSRT formats a slice of Subtitle structs into the standard SRT string format.
func FormatSRT(subs []Subtitle) string {
	var sb strings.Builder
	for i, sub := range subs {
		sb.WriteString(strconv.Itoa(i+1) + "\n")
		sb.WriteString(fmt.Sprintf("%s --> %s\n", formatDuration(sub.Start), formatDuration(sub.End)))
		for _, line := range sub.Text {
			sb.WriteString(line + "\n")
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func formatDuration(d time.Duration) string {
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	d -= s * time.Second
	ms := d / time.Millisecond

	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}
