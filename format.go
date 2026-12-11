package kit

import (
	"math"
	"strconv"
)

// Sizes count in 1024s and are written KB, MB, GB, TB, as Windows writes
// them. A size moves to the next unit when it would be written as 1024 or
// more, so that 1023.96 MB is "1.00 GB", never "1024.0 MB".

var sizeUnits = [...]string{"B", "KB", "MB", "GB", "TB"}

// sizeDigits is how many decimals a size shows in a unit: none in bytes
// and kilobytes, one in megabytes, two below ten gigabytes or terabytes
// and one from there.
func sizeDigits(unit int, v float64) int {
	switch {
	case unit < 2:
		return 0
	case unit == 2:
		return 1
	case v < 10:
		return 2
	}
	return 1
}

// round rounds v to digits decimals.
func round(v float64, digits int) float64 {
	p := math.Pow10(digits)
	return math.Round(v*p) / p
}

// shown writes v, which counts in units from the first of units, in the
// unit it is written in: digits gives the decimals for a unit and value.
func shown(v float64, units []string, digits func(int, float64) int) string {
	unit := 0
	for unit < len(units)-1 {
		d := digits(unit, v)
		if round(v, d) < 1024 {
			break
		}
		v /= 1024
		unit++
	}
	d := digits(unit, v)
	// Rounding into the next band, as 9.996 GB, takes that band's digits.
	if r := round(v, d); r != v && digits(unit, r) != d {
		d = digits(unit, r)
	}
	return strconv.FormatFloat(round(v, d), 'f', d, 64) + " " + units[unit]
}

// Size writes a size in bytes: "512 B", "18 KB", "640.0 MB", "1.00 GB".
func Size(bytes int64) string {
	return shown(float64(bytes), sizeUnits[:], sizeDigits)
}

var rateUnits = [...]string{"KB/s", "MB/s", "GB/s"}

// Rate writes a rate in bytes a second: whole kilobytes, then megabytes
// with one decimal and gigabytes with two. A rate above nothing is never
// written as nothing: it is at least "1 KB/s". In a table, write an idle
// rate (below 1 B/s) as a bare "0" instead, so that busy rows stand out.
func Rate(bytesPerSecond float64) string {
	if bytesPerSecond < 1 {
		return "0 KB/s"
	}
	return shown(max(bytesPerSecond/1024, 1), rateUnits[:], func(unit int, _ float64) int { return unit })
}
