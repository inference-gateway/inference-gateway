package stt

import (
	"fmt"
	"math"
	"strings"
)

const (
	secondsPerHour   = 3600
	secondsPerMinute = 60
	srtFractionSep   = ","
	vttFractionSep   = "."
	vttHeader        = "WEBVTT\n\n"
)

// Transcript is what was said in the audio: its ISO 639-1 Language, its
// Duration in seconds, the Text, and when each Segment and, when asked for,
// each Word is spoken.
type Transcript struct {
	Language string
	Duration float64
	Text     string
	Segments []Segment
	Words    []Word
}

// Segment is a stretch of speech, timed in seconds from the audio's start.
type Segment struct {
	ID         int
	Start, End float64
	Text       string
}

// Word is one spoken word, timed in seconds from the audio's start.
type Word struct {
	Word       string
	Start, End float64
}

// CleanText strips whisper's bracketed non-speech markers ([BLANK_AUDIO],
// (music), ...) and collapses whitespace, so a clip without speech is "".
func CleanText(raw string) string {
	var out strings.Builder
	square, round := 0, 0
	for _, r := range raw {
		switch {
		case r == '[':
			square++
		case r == ']' && square > 0:
			square--
		case r == '(':
			round++
		case r == ')' && round > 0:
			round--
		case square == 0 && round == 0:
			out.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(out.String()), " ")
}

// SRT renders the segments as SubRip subtitles.
func (t Transcript) SRT() string {
	var out strings.Builder
	for i, s := range t.Segments {
		fmt.Fprintf(&out, "%d\n%s --> %s\n%s\n\n", i+1, timestamp(s.Start, srtFractionSep), timestamp(s.End, srtFractionSep), s.Text)
	}
	return out.String()
}

// VTT renders the segments as WebVTT subtitles.
func (t Transcript) VTT() string {
	var out strings.Builder
	out.WriteString(vttHeader)
	for _, s := range t.Segments {
		fmt.Fprintf(&out, "%s --> %s\n%s\n\n", timestamp(s.Start, vttFractionSep), timestamp(s.End, vttFractionSep), s.Text)
	}
	return out.String()
}

// timestamp formats seconds as HH:MM:SS followed by sep and milliseconds.
func timestamp(seconds float64, sep string) string {
	ms := int64(math.Round(seconds * msPerSecond))
	whole := ms / msPerSecond
	return fmt.Sprintf("%02d:%02d:%02d%s%03d",
		whole/secondsPerHour, whole%secondsPerHour/secondsPerMinute, whole%secondsPerMinute, sep, ms%msPerSecond)
}
