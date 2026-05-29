# Styled Interval Subtitle Merger

A fast, dependency-free Go command-line tool that merges two SRT subtitle files into a single bilingual subtitle file using a **time-interval overlap matching** algorithm with full visual styling support.

---

## How It Works

This tool aligns subtitles from two files by detecting **overlapping time intervals** — i.e., when a subtitle from file A and a subtitle from file B are both active on screen at the same time. Matched pairs are merged into a single block, with one language on top and the other on bottom.

Unmatched subtitles from either file are preserved as standalone blocks.

---

## Build

Make sure you have [Go 1.21+](https://go.dev/doc/install) installed.

From the root directory of this program:

```bash
go build -o sub-merger main.go
```

Or run directly without building:

```bash
go run main.go [flags]
```

---

## Usage

```bash
./sub-merger -a <file_a.srt> -b <file_b.srt> -o <output.srt> [options]
```

### Required Flags

| Flag | Description |
|------|-------------|
| `-a` | Path to the first subtitle file (e.g., Japanese) |
| `-b` | Path to the second subtitle file (e.g., English) |

### Optional Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-o` | `merged.srt` | Output file path |
| `-time-mode` | `union` | Timing strategy: `union`, `intersection`, `a`, or `b` |
| `-threshold` | `100` | Minimum overlap in milliseconds to merge two blocks |
| `-color-a` | _(none)_ | Font color for file A text (e.g. `yellow`, `#ffffff`) |
| `-color-b` | _(none)_ | Font color for file B text (e.g. `cyan`, `#cccccc`) |
| `-italic-a` | `false` | Render file A text in italics |
| `-italic-b` | `false` | Render file B text in italics |
| `-bold-a` | `false` | Render file A text in bold |
| `-bold-b` | `false` | Render file B text in bold |

### Timing Modes

- **`union`** _(default)_: The merged block spans the full duration of both subtitles, giving more reading time.
- **`intersection`**: The merged block is limited to only the time both subtitles overlap.
- **`a`**: Preserve the timing of file A.
- **`b`**: Preserve the timing of file B.

---

## Examples

### Basic merge (no styling)
```bash
./sub-merger -a Japanese.srt -b English.srt -o dual.srt
```

### Merge with English in yellow italics below Japanese
```bash
./sub-merger \
  -a Japanese.srt \
  -b English.srt \
  -o dual.srt \
  -color-b "yellow" \
  -italic-b
```

### Merge two English tracks with intersection timing
```bash
./sub-merger \
  -a track1.srt \
  -b track2.srt \
  -o combined.srt \
  -time-mode intersection
```

---

## Output Format

The merged output is a standard `.srt` file. HTML-compatible styling tags supported by most media players are used for coloring:

```srt
6
00:01:18,011 --> 00:01:19,945
ジャグシェマッシュ
<i><font color="yellow">Jagshemash.</font></i>

7
00:01:20,046 --> 00:01:21,843
私の名前はボラットです。
<i><font color="yellow">My name-a Borat.</font></i>
```
