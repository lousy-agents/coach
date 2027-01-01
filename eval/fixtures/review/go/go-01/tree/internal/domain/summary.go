package domain

import (
	"cmp"
	"slices"
)

// Group totals the objects that share an extension.
type Group struct {
	Extension string
	Files     int
	Bytes     int64
}

// Summary is the content of a bucket by extension, largest group first.
type Summary struct {
	Groups []Group
	Files  int
	Bytes  int64
}

func Summarize(objects []Object) Summary {
	byExt := make(map[string]Group)
	var total Summary
	for _, o := range objects {
		ext := Extension(o.Key)
		g := byExt[ext]
		byExt[ext] = Group{Extension: ext, Files: g.Files + 1, Bytes: g.Bytes + o.Size}
		total.Files++
		total.Bytes += o.Size
	}
	for _, g := range byExt {
		total.Groups = append(total.Groups, g)
	}
	slices.SortFunc(total.Groups, func(a, b Group) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Extension, b.Extension))
	})
	return total
}
