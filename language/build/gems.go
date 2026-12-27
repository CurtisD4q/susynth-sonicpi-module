package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/CurtisD4q/susynth-sonicpi-module/language"
)

// file is one name in a folder of the file system that Ruby carries within its
// memory (wasi-vfs: src/embed/linked_storage.c): where its dirent, its name, its
// link and its node are.
type file struct {
	name               string
	dirent, at         int
	link, node, length int // length is a file's bytes, or how many names a folder has
}

// The sizes of wasi-vfs's structs. A dirent is a link, a name and the next
// dirent; a link is its parent and a node; a node is whether it is a folder, how
// much it has, and where that is.
const (
	direntSize = 12
	linkSize   = 8
	nodeSize   = 12
)

// leaveGems takes the gems of language.Gems out of Ruby's memory: every file of
// the folder /bundle, its names and what pointed to them are zeros in the file
// that is built, and Ruby finds an empty folder there. A Ruby whose /bundle has
// anything else in it is not built with.
func leaveGems(mem []byte) error {
	top := -1
	// the program's data and what was made as the files were packed, which are
	// before anything Ruby made as it ran
	for i := 0; i+nodeSize <= min(len(mem), 32<<20); i += 4 {
		in, ok := folder(mem, i)
		if !ok || !slices.ContainsFunc(in, func(f file) bool { return f.name == "gems" }) {
			continue
		}
		if top >= 0 {
			return fmt.Errorf("this Ruby has more than one folder of gems")
		}
		top = i
	}
	if top < 0 {
		return fmt.Errorf("Ruby's gems are not where they were: no folder of them is found")
	}
	in, _ := folder(mem, top)
	if got, want := names(in), []string{"extensions", "gems", "setup.rb"}; !slices.Equal(got, want) {
		return fmt.Errorf("Ruby's folder /bundle has %v, and had %v", got, want)
	}
	for _, f := range in {
		if f.name != "gems" {
			continue
		}
		gems, _ := folder(mem, f.node)
		if got := names(gems); !slices.Equal(got, language.Gems) {
			return fmt.Errorf("this Ruby has the gems %v, and those left out are %v", got, language.Gems)
		}
	}
	return empty(mem, top)
}

// empty makes the folder whose node is at i one with nothing in it, and all
// that was in it zeros.
func empty(mem []byte, i int) error {
	in, ok := folder(mem, i)
	if !ok {
		return fmt.Errorf("a folder of Ruby's gems is not one, at %d", i)
	}
	for _, f := range in {
		if mem[f.node] == 1 {
			if err := empty(mem, f.node); err != nil {
				return err
			}
		} else if from := word(mem, f.node+8); f.length > 0 {
			if from < 1<<16 || from+f.length > len(mem) {
				return fmt.Errorf("the file %s of Ruby's gems is not in its memory", f.name)
			}
			clear(mem[from : from+f.length])
		}
		clear(mem[f.at : f.at+len(f.name)])
		clear(mem[f.node : f.node+nodeSize])
		clear(mem[f.link : f.link+linkSize])
		clear(mem[f.dirent : f.dirent+direntSize])
	}
	clear(mem[i+4 : i+nodeSize])
	return nil
}

// folder is what the folder whose node is at i has in it; ok is whether there is
// a folder there: every name of it is one, and there are as many as it says.
func folder(mem []byte, i int) (in []file, ok bool) {
	if i < 1<<16 || i+nodeSize > len(mem) || mem[i] != 1 {
		return nil, false
	}
	n, at := word(mem, i+4), word(mem, i+8)
	if n > 1<<16 {
		return nil, false
	}
	inside := func(p, size int) bool { return p >= 1<<16 && p%4 == 0 && p+size <= len(mem) }
	for range n {
		if !inside(at, direntSize) {
			return nil, false
		}
		f := file{dirent: at, link: word(mem, at), at: word(mem, at+4)}
		if !inside(f.link, linkSize) || f.at < 1<<16 || f.at+256 > len(mem) {
			return nil, false
		}
		end := bytes.IndexByte(mem[f.at:f.at+256], 0)
		if end < 1 || slices.ContainsFunc(mem[f.at:f.at+end], func(b byte) bool { return b <= ' ' || b > '~' || b == '/' }) {
			return nil, false
		}
		f.name = string(mem[f.at : f.at+end])
		if f.node = word(mem, f.link+4); !inside(f.node, nodeSize) || mem[f.node] > 1 {
			return nil, false
		}
		f.length = word(mem, f.node+4)
		in = append(in, f)
		at = word(mem, at+8)
	}
	return in, at == 0
}

func word(mem []byte, i int) int { return int(binary.LittleEndian.Uint32(mem[i:])) }

func names(in []file) (out []string) {
	for _, f := range in {
		out = append(out, f.name)
	}
	slices.Sort(out)
	return out
}
