// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package customds

import (
	"bytes"
	"html"
)

// hrefs returns the href of every <a> element of an HTML document, in
// document order, entity-decoded, as Renovate's html format reads a page:
// every link is a release string, the path kept as written. An empty href
// is dropped, a repeated one is kept once.
//
// A tokenizer, not a pattern over the text: comments, <script> and <style>
// bodies, other elements' attributes and quoted '>' characters do not
// yield links. It reads tags and attributes only; the tree does not
// matter for "every <a href>".
func hrefs(doc []byte) []string {
	var out []string
	seen := map[string]bool{}
	for i := 0; i < len(doc); {
		lt := bytes.IndexByte(doc[i:], '<')
		if lt < 0 {
			break
		}
		i += lt + 1
		switch {
		case bytes.HasPrefix(doc[i:], []byte("!--")):
			end := bytes.Index(doc[i+3:], []byte("-->"))
			if end < 0 {
				return out
			}
			i += 3 + end + 3
			continue
		case i < len(doc) && (doc[i] == '!' || doc[i] == '?' || doc[i] == '/'):
			i = skipTag(doc, i)
			continue
		case i >= len(doc) || !isLetter(doc[i]):
			continue // a bare '<' in text
		}
		start := i
		for i < len(doc) && !isSpace(doc[i]) && doc[i] != '>' && doc[i] != '/' {
			i++
		}
		name := string(bytes.ToLower(doc[start:i]))
		attrs, next := readAttrs(doc, i)
		i = next
		switch name {
		case "a":
			if v, ok := attrs["href"]; ok && v != "" && !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		case "script", "style":
			end := bytes.Index(bytes.ToLower(doc[i:]), []byte("</"+name))
			if end < 0 {
				return out
			}
			i += end
		}
	}
	return out
}

// readAttrs reads a start tag's attributes from i, just past its name, to
// the end of the tag; the first of a repeated attribute counts, as in an
// HTML parser. It returns the index after the closing '>'.
func readAttrs(doc []byte, i int) (map[string]string, int) {
	attrs := map[string]string{}
	for i < len(doc) {
		for i < len(doc) && (isSpace(doc[i]) || doc[i] == '/') {
			i++
		}
		if i >= len(doc) {
			break
		}
		if doc[i] == '>' {
			return attrs, i + 1
		}
		start := i
		for i < len(doc) && !isSpace(doc[i]) && doc[i] != '=' && doc[i] != '>' && doc[i] != '/' {
			i++
		}
		name := string(bytes.ToLower(doc[start:i]))
		for i < len(doc) && isSpace(doc[i]) {
			i++
		}
		value := ""
		if i < len(doc) && doc[i] == '=' {
			i++
			for i < len(doc) && isSpace(doc[i]) {
				i++
			}
			if i < len(doc) && (doc[i] == '"' || doc[i] == '\'') {
				q := doc[i]
				end := bytes.IndexByte(doc[i+1:], q)
				if end < 0 {
					return attrs, len(doc)
				}
				value = string(doc[i+1 : i+1+end])
				i += 1 + end + 1
			} else {
				vs := i
				for i < len(doc) && !isSpace(doc[i]) && doc[i] != '>' {
					i++
				}
				value = string(doc[vs:i])
			}
		}
		if _, dup := attrs[name]; !dup && name != "" {
			attrs[name] = html.UnescapeString(value)
		}
	}
	return attrs, len(doc)
}

// skipTag moves past a declaration, processing instruction or end tag.
func skipTag(doc []byte, i int) int {
	end := bytes.IndexByte(doc[i:], '>')
	if end < 0 {
		return len(doc)
	}
	return i + end + 1
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }
