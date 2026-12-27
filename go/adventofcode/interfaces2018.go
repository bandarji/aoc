package adventofcode

import (
	"fmt"
	"log"
	"time"
)

type Y18D01 struct{}

func (d *Y18D01) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D01) Part1(year, day int) string {
	start := time.Now()
	return fmt.Sprintf("Year=%d Day=%02d Part 1: %d (%v)", year, day, y18d01(d.GetInput(year, day), 1), time.Since(start))
}

func (d *Y18D01) Part2(year, day int) string {
	start := time.Now()
	return fmt.Sprintf("Year=%d Day=%02d Part 2: %d (%v)", year, day, y18d01(d.GetInput(year, day), 2), time.Since(start))
}

type Y18D02 struct{}

func (d *Y18D02) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D02) Part1(year, day int) string {
	start := time.Now()
	return fmt.Sprintf("Year=%d Day=%02d Part 1: %s (%v)", year, day, y18d02(d.GetInput(year, day), 1), time.Since(start))
}

func (d *Y18D02) Part2(year, day int) string {
	start := time.Now()
	return fmt.Sprintf("Year=%d Day=%02d Part 2: %s (%v)", year, day, y18d02(d.GetInput(year, day), 2), time.Since(start))
}

type Y18D03 struct{}

func (d *Y18D03) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D03) Part1(year, day int) string {
	start := time.Now()
	return fmt.Sprintf("Year=%d Day=%02d Part 1: %d (%v)", year, day, y18d03(d.GetInput(year, day), 1), time.Since(start))
}

func (d *Y18D03) Part2(year, day int) string {
	start := time.Now()
	return fmt.Sprintf("Year=%d Day=%02d Part 2: %d (%v)", year, day, y18d03(d.GetInput(year, day), 2), time.Since(start))
}

type Y18D04 struct{}

func (d *Y18D04) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D04) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D04) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D05 struct{}

func (d *Y18D05) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D05) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D05) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D06 struct{}

func (d *Y18D06) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D06) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D06) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D07 struct{}

func (d *Y18D07) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D07) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D07) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D08 struct{}

func (d *Y18D08) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D08) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D08) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D09 struct{}

func (d *Y18D09) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D09) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D09) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D10 struct{}

func (d *Y18D10) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D10) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D10) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D11 struct{}

func (d *Y18D11) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D11) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D11) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D12 struct{}

func (d *Y18D12) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D12) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D12) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D13 struct{}

func (d *Y18D13) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D13) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D13) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D14 struct{}

func (d *Y18D14) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D14) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D14) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D15 struct{}

func (d *Y18D15) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D15) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D15) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D16 struct{}

func (d *Y18D16) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D16) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D16) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D17 struct{}

func (d *Y18D17) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D17) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D17) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D18 struct{}

func (d *Y18D18) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D18) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D18) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D19 struct{}

func (d *Y18D19) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D19) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D19) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D20 struct{}

func (d *Y18D20) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D20) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D20) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D21 struct{}

func (d *Y18D21) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D21) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D21) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D22 struct{}

func (d *Y18D22) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D22) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D22) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D23 struct{}

func (d *Y18D23) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D23) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D23) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D24 struct{}

func (d *Y18D24) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D24) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D24) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

type Y18D25 struct{}

func (d *Y18D25) GetInput(year, day int) string {
	return readContent(formatFilename(year, day))
}

func (d *Y18D25) Part1(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}

func (d *Y18D25) Part2(year, day int) string {
	log.Printf("%d, %02d: not yet implemented.", year, day)
	return ""
}
