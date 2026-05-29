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

// Subtitle represents an SRT subtitle block.
type Subtitle struct {
	Index    int
	Start    time.Duration
	End      time.Duration
	StartStr string
	EndStr   string
	Text     []string
}

func main() {
	fileAPath := flag.String("a", "", "Path to the primary subtitle file (e.g. English)")
	fileBPath := flag.String("b", "", "Path to the secondary subtitle file (e.g. Japanese)")
	outputPath := flag.String("o", "merged.srt", "Path to the output merged subtitle file")
	thresholdMs := flag.Int("threshold", 1000, "Maximum start-time proximity threshold in milliseconds to merge blocks")

	flag.Parse()

	if *fileAPath == "" || *fileBPath == "" {
		fmt.Fprintln(os.Stderr, "Error: Both -a and -b flags are required.")
		flag.Usage()
		os.Exit(1)
	}

	threshold := time.Duration(*thresholdMs) * time.Millisecond

	// Load File A
	fmt.Printf("Reading File A (Primary): %s...\n", *fileAPath)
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
	fmt.Printf("Parsed %d subtitle blocks from File A.\n", len(subsA))

	// Load File B
	fmt.Printf("Reading File B (Secondary): %s...\n", *fileBPath)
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
	fmt.Printf("Parsed %d subtitle blocks from File B.\n", len(subsB))

	// Run Proximity Merge
	fmt.Println("Performing start-time proximity merge...")
	merged := MergeByProximity(subsA, subsB, threshold)
	fmt.Printf("Generated %d merged subtitle blocks.\n", len(merged))

	// Format and save output
	outputContent := FormatSRT(merged)
	err = os.WriteFile(*outputPath, []byte(outputContent), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing merged file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("SUCCESS: Saved merged subtitles to %s\n", *outputPath)
}

// ParseSRT parses raw SRT content into a slice of Subtitle blocks.
func ParseSRT(content string) ([]Subtitle, error) {
	var subs []Subtitle
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")

	var currentSub *Subtitle
	state := 0 // 0: index, 1: timecode, 2: text

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if i == 0 {
			line = strings.TrimPrefix(line, "\uFEFF") // Remove UTF-8 BOM
		}

		if line == "" {
			if currentSub != nil && state == 2 {
				subs = append(subs, *currentSub)
				currentSub = nil
				state = 0
			}
			continue
		}

		switch state {
		case 0:
			idx, err := strconv.Atoi(line)
			if err != nil {
				if strings.Contains(line, "-->") {
					currentSub = &Subtitle{Index: len(subs) + 1}
					if err := parseTimecode(line, currentSub); err == nil {
						state = 2
						continue
					}
				}
				continue
			}
			currentSub = &Subtitle{Index: idx}
			state = 1
		case 1:
			if err := parseTimecode(line, currentSub); err != nil {
				currentSub = nil
				state = 0
				continue
			}
			state = 2
		case 2:
			currentSub.Text = append(currentSub.Text, line)
		}
	}

	if currentSub != nil && state == 2 && len(currentSub.Text) > 0 {
		subs = append(subs, *currentSub)
	}

	return subs, nil
}

func parseTimecode(line string, sub *Subtitle) error {
	parts := strings.Split(line, "-->")
	if len(parts) != 2 {
		return fmt.Errorf("invalid timecode line")
	}

	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])

	startDur, err := parseDuration(startStr)
	if err != nil {
		return err
	}
	endDur, err := parseDuration(endStr)
	if err != nil {
		return err
	}

	sub.Start = startDur
	sub.End = endDur
	sub.StartStr = startStr
	sub.EndStr = endStr
	return nil
}

func parseDuration(s string) (time.Duration, error) {
	var h, m, sec, ms int
	n, err := fmt.Sscanf(s, "%d:%d:%d,%d", &h, &m, &sec, &ms)
	if err != nil || n != 4 {
		n, err = fmt.Sscanf(s, "%d:%d:%d.%d", &h, &m, &sec, &ms)
		if err != nil || n != 4 {
			return 0, fmt.Errorf("unrecognized format: %s", s)
		}
	}

	return time.Duration(h)*time.Hour +
		time.Duration(m)*time.Minute +
		time.Duration(sec)*time.Second +
		time.Duration(ms)*time.Millisecond, nil
}

// MergeByProximity matches secondary subtitles to primary subtitles by closest start-time.
func MergeByProximity(subsA, subsB []Subtitle, threshold time.Duration) []Subtitle {
	// Maps indices in subsA to matched subtitles from subsB
	matches := make(map[int][]Subtitle)
	assignedB := make(map[int]bool)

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

	// 1. Build list with A's timing and matched B text blocks
	for i, a := range subsA {
		combinedText := append([]string{}, a.Text...)

		if matchedB, ok := matches[i]; ok {
			for _, b := range matchedB {
				combinedText = append(combinedText, b.Text...)
			}
		}

		merged = append(merged, Subtitle{
			Start: a.Start,
			End:   a.End,
			Text:  combinedText,
		})
	}

	// 2. Append unmatched B blocks as standalone segments
	for _, b := range subsB {
		if !assignedB[b.Index] {
			merged = append(merged, Subtitle{
				Start: b.Start,
				End:   b.End,
				Text:  b.Text,
			})
		}
	}

	// 3. Sort chronologically by start-time, then end-time
	sort.Slice(merged, func(i, j int) bool {
		if merged[i].Start == merged[j].Start {
			return merged[i].End < merged[j].End
		}
		return merged[i].Start < merged[j].Start
	})

	// 4. Sequential re-indexing
	for i := range merged {
		merged[i].Index = i + 1
	}

	return merged
}

// FormatSRT formats a slice of Subtitles into regular SRT format.
func FormatSRT(subs []Subtitle) string {
	var sb strings.Builder
	for i, sub := range subs {
		sb.WriteString(strconv.Itoa(i+1) + "\n")
		fmt.Fprintf(&sb, "%s --> %s\n", formatDuration(sub.Start), formatDuration(sub.End))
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
