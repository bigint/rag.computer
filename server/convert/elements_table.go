package convert

import "strings"

func locateTable(full []rune, item *doclingNode, cursor int) (string, located, int) {
	probe := []rune(firstCell(item.Data))
	line := lineStartFrom(full, cursor)
	for line < len(full) {
		if full[line] != '|' {
			line = nextLine(full, line)
			continue
		}
		end := tableBlockEnd(full, line)
		block := full[line:end]
		if len(probe) == 0 || indexRunes(block, probe, 0) >= 0 {
			return string(block), located{start: line, end: end, ok: true}, end
		}
		line = nextLine(full, end)
	}
	return gridMarkdown(item.Data), located{}, cursor
}

func lineStartFrom(full []rune, at int) int {
	if at <= 0 {
		return 0
	}
	if at < len(full) && full[at-1] == '\n' {
		return at
	}
	return nextLine(full, at)
}

func nextLine(full []rune, at int) int {
	next := indexRunes(full, []rune("\n"), at)
	if next < 0 {
		return len(full)
	}
	return next + 1
}

func tableBlockEnd(full []rune, start int) int {
	end := start
	for end < len(full) && full[end] == '|' {
		next := indexRunes(full, []rune("\n"), end)
		if next < 0 {
			return len(full)
		}
		end = next + 1
	}
	for end > start && isSpace(full[end-1]) {
		end--
	}
	return end
}

func firstCell(table *doclingTable) string {
	if table == nil {
		return ""
	}
	for _, row := range table.Grid {
		for _, cell := range row {
			if text := stripText(cell.Text); text != "" {
				return text
			}
		}
	}
	return ""
}

func gridMarkdown(table *doclingTable) string {
	if table == nil || len(table.Grid) == 0 {
		return ""
	}
	var lines []string
	for i, row := range table.Grid {
		cells := make([]string, len(row))
		for j, cell := range row {
			cells[j] = strings.ReplaceAll(stripText(cell.Text), "|", `\|`)
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		if i == 0 {
			lines = append(lines, "|"+strings.Repeat("---|", len(row)))
		}
	}
	return strings.Join(lines, "\n")
}
