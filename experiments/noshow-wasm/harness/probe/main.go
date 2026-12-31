// Command probe says which file operations work on one directory.
package main

import (
	"fmt"
	"io/fs"
	"os"
)

func main() {
	dir := os.Args[1]
	say := func(what string, value any, err error) {
		if err != nil {
			fmt.Println(what, "ERR", err)
			return
		}
		fmt.Println(what, "ok", value)
	}
	names := func(entries []fs.DirEntry) (out []string) {
		for _, e := range entries {
			out = append(out, e.Name()+":"+e.Type().String())
		}
		return out
	}
	entries, err := os.ReadDir(dir)
	say("os.ReadDir", names(entries), err)
	data, err := os.ReadFile(dir + "/CLAUDE.md")
	say("os.ReadFile", len(data), err)
	for _, link := range []string{"file-link", "dir-link", "junction"} {
		info, err := os.Lstat(dir + "/" + link)
		if err == nil {
			say("os.Lstat "+link, info.Mode().Type().String(), nil)
		} else {
			say("os.Lstat "+link, nil, err)
		}
		target, err := os.Readlink(dir + "/" + link)
		say("os.Readlink "+link, fmt.Sprintf("%q", target), err)
	}
	root, err := os.OpenRoot(dir)
	say("os.OpenRoot", "", err)
	if err != nil {
		return
	}
	for _, name := range []string{".", "sub", "CLAUDE.md", "sub/a.md", "file-link", "dir-link/a.md", "junction/a.md"} {
		info, err := root.Stat(name)
		if err == nil {
			say("root.Stat "+name, info.Mode().Type().String(), nil)
		} else {
			say("root.Stat "+name, nil, err)
		}
		file, err := root.Open(name)
		say("root.Open "+name, "", err)
		if err != nil {
			continue
		}
		if info != nil && info.IsDir() {
			list, err := file.ReadDir(-1)
			say("root.ReadDir "+name, names(list), err)
		}
		file.Close()
	}
}
