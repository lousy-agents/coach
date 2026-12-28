package noshow

import (
	"slices"
	"unicode/utf8"
)

// trimLastOfList leaves out the white space at the end of the open paragraph when it is the last text of a list, as Claude
// Code does before it reads what is in the list's last item. Nothing but a link definition is read otherwise for it. The line being
// read goes on in the first inside containers.
func (b *markdownBlocks) trimLastOfList(inside int) {
	if !b.asClaude || !holdsList(b.containers) {
		return
	}
	last := &b.paragraph[len(b.paragraph)-1]
	end := withoutBlankEnd(b.text, last.start, last.end)
	if end < last.end && b.listEnds(inside) {
		last.end = end
	}
}

// withoutBlankEnd returns where the white space starts that text[start:end] ends in.
func withoutBlankEnd(text []byte, start, end int) int {
	for end > start {
		_, size := utf8.DecodeLastRune(text[start:end])
		if blankLength(text[end-size:end]) == 0 {
			break
		}
		end -= size
	}
	return end
}

func holdsList(containers []markdownContainer) bool {
	return slices.ContainsFunc(containers, func(c markdownContainer) bool { return !c.quote })
}

// listEnds is listEndsAt for the line being read, which goes on in the first inside containers whatever its indentation.
func (b *markdownBlocks) listEnds(inside int) bool {
	line, _ := goingOn(b.containers, b.lineOf(lineAt(b.text, b.lineStart)))
	return (line.isBlank() || inside < len(b.containers)) && b.listEndsAt(b.lineStart)
}

// listEndsAt reports whether the first line from at on that holds text, or the end of the file, ends a list that is open.
func (b *markdownBlocks) listEndsAt(at int) bool {
	for at < len(b.text) {
		next := lineAt(b.text, at)
		b.charge(next.next - at + len(b.containers))
		line, goOn := goingOn(b.containers, b.lineOf(next))
		switch ended := b.containers[goOn:]; {
		case len(ended) > 0 && holdsList(ended[1:]):
			return true
		case len(ended) > 0 && !ended[0].quote:
			return !line.startsItemOf(ended[0])
		case !line.isBlank():
			return false
		}
		at = next.next
	}
	return true
}

// goingOn returns line without what the first of containers need, and how many of them it goes on in.
func goingOn(containers []markdownContainer, line markdownLine) (markdownLine, int) {
	for i, container := range containers {
		if !container.quote && !line.wideTabs {
			line.wideTabs = true
			line.findInk()
		}
		if !container.continuesOn(&line) {
			return line, i
		}
	}
	return line, len(containers)
}

// startsItemOf reports whether the line starts another item of the list that item is in.
func (l *markdownLine) startsItemOf(item markdownContainer) bool {
	length := listMarkerLength(l.rest())
	return length > 0 && l.indent() < tabStop && l.rest()[length-1] == item.mark && !l.isRule()
}
