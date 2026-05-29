# Simple Proximity Subtitle Merger

A lightweight, dependency-free Go command-line tool that merges two SRT subtitle files into a single bilingual subtitle file using a **start-time proximity matching** algorithm.

This tool replicates the behavior of online services like SubtitleTools.com — producing clean dual-language subtitles with the primary language on top and the secondary language on bottom, with no extra styling injected.

---

## How It Works

For each subtitle block in the **secondary** file (e.g., Japanese), the tool scans all blocks in the **primary** file (e.g., English) to find the one with the closest start time. If the difference is within the configured threshold (default `1000`ms), the two blocks are merged:

- **Primary language** text goes on **top**
- **Secondary language** text goes on **bottom**
- Timestamps from the primary block are used for the merged block
- Unmatched secondary blocks are kept as standalone blocks with their original timing

All blocks are then sorted chronologically and re-indexed sequentially.

---

## Build

Make sure you have [Go 1.21+](https://go.dev/doc/install) installed.

From inside the `simple-merger` directory:

```bash
go build -o sub-merger-simple main.go
```

Or run directly without building:

```bash
go run main.go [flags]
```

---

## Usage

```bash
./sub-merger-simple -a <primary.srt> -b <secondary.srt> -o <output.srt> [options]
```

### Required Flags

| Flag | Description |
|------|-------------|
| `-a` | Path to the **primary** subtitle file (e.g., English — placed on top) |
| `-b` | Path to the **secondary** subtitle file (e.g., Japanese — placed on bottom) |

### Optional Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-o` | `merged.srt` | Output file path |
| `-threshold` | `1000` | Maximum start-time difference in milliseconds to merge two blocks |

---

## Examples

### Basic merge (English on top, Japanese on bottom)
```bash
./sub-merger-simple \
  -a English.srt \
  -b Japanese.srt \
  -o dual.srt
```

### Tighter proximity threshold (500ms)
```bash
./sub-merger-simple \
  -a English.srt \
  -b Japanese.srt \
  -o dual.srt \
  -threshold 500
```

### Run directly with go run
```bash
go run main.go \
  -a ../English.srt \
  -b ../Japanese.srt \
  -o ../output.srt
```

---

## Output Format

The merged output is a standard `.srt` file. No extra styling is injected — existing tags in the original files (e.g. `<i>`) are preserved as-is:

```srt
6
00:01:18,011 --> 00:01:19,945
<i>Jagshemash.</i>
ジャグシェマッシュ

7
00:01:20,046 --> 00:01:21,843
My name-a Borat.
私の名前はボラットです。
```
