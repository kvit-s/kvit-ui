package phone

// kvit-ui's rule for components holds for the pages: every control a
// screen reader reaches has a role and a name. A page's controls are HTML's
// own (a link, a button, a field, a fold's summary), which have their roles
// already, so what is checked is the name: the words a screen reader says
// for the control, from its text, its label, or its aria-label.

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// interactiveRoles are the roles a page may give an element that make it a
// control.
var interactiveRoles = map[string]bool{"button": true, "link": true, "checkbox": true, "radio": true, "tab": true,
	"switch": true, "menuitem": true, "option": true, "textbox": true, "combobox": true, "slider": true}

// Unnamed lists the controls in a page's HTML that a screen reader would
// reach without a name, each as its tag with its class or name; none for a
// page whose every control has one. A control under aria-hidden is not
// reached, and a control hidden until the script shows it is checked as if
// it were shown.
func Unnamed(page string) ([]string, error) {
	root, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return nil, err
	}
	labelled := map[string]bool{}
	ids := map[string]*html.Node{}
	walk(root, func(n *html.Node) bool {
		if id := attr(n, "id"); id != "" {
			ids[id] = n
		}
		if n.DataAtom == atom.Label {
			if target := attr(n, "for"); target != "" && strings.TrimSpace(textOf(n)) != "" {
				labelled[target] = true
			}
		}
		return true
	})
	var out []string
	walk(root, func(n *html.Node) bool {
		if attr(n, "aria-hidden") == "true" {
			return false
		}
		if !isControl(n) {
			return true
		}
		if !named(n, labelled, ids) {
			out = append(out, describe(n))
		}
		return true
	})
	return out, nil
}

// walk visits n and what is under it, element by element, not under an
// element visit answers false for.
func walk(n *html.Node, visit func(*html.Node) bool) {
	if n.Type == html.ElementNode && !visit(n) {
		return
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		walk(child, visit)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

// isControl is whether a screen reader reaches n as a control.
func isControl(n *html.Node) bool {
	if interactiveRoles[attr(n, "role")] {
		return true
	}
	switch n.DataAtom {
	case atom.A:
		return hasAttr(n, "href")
	case atom.Button, atom.Textarea, atom.Select, atom.Summary:
		return true
	case atom.Input:
		return attr(n, "type") != "hidden"
	}
	return false
}

// named is whether n has a name a screen reader says.
func named(n *html.Node, labelled map[string]bool, ids map[string]*html.Node) bool {
	if strings.TrimSpace(attr(n, "aria-label")) != "" || strings.TrimSpace(attr(n, "title")) != "" {
		return true
	}
	if by := attr(n, "aria-labelledby"); by != "" {
		for _, id := range strings.Fields(by) {
			if target, ok := ids[id]; ok && strings.TrimSpace(textOf(target)) != "" {
				return true
			}
		}
	}
	if id := attr(n, "id"); id != "" && labelled[id] {
		return true
	}
	for up := n.Parent; up != nil; up = up.Parent {
		if up.Type == html.ElementNode && up.DataAtom == atom.Label {
			if strings.TrimSpace(textOf(up)) != "" {
				return true
			}
			break
		}
	}
	switch n.DataAtom {
	case atom.A, atom.Button, atom.Summary:
		return strings.TrimSpace(textOf(n)) != ""
	case atom.Input:
		switch attr(n, "type") {
		case "submit", "button", "reset":
			return strings.TrimSpace(attr(n, "value")) != ""
		case "image":
			return strings.TrimSpace(attr(n, "alt")) != ""
		}
		return strings.TrimSpace(attr(n, "placeholder")) != ""
	case atom.Textarea:
		return strings.TrimSpace(attr(n, "placeholder")) != ""
	}
	return strings.TrimSpace(textOf(n)) != ""
}

// textOf is the words a screen reader reads in n: its text and the text
// alternatives of its pictures, without what is aria-hidden.
func textOf(n *html.Node) string {
	var b strings.Builder
	var read func(*html.Node)
	read = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			b.WriteString(n.Data)
			return
		case html.ElementNode:
			if attr(n, "aria-hidden") == "true" {
				return
			}
			if label := attr(n, "aria-label"); label != "" {
				b.WriteString(" " + label + " ")
				return
			}
			if n.DataAtom == atom.Img {
				b.WriteString(" " + attr(n, "alt") + " ")
				return
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			read(child)
		}
	}
	read(n)
	return b.String()
}

// describe names a control for the list Unnamed answers.
func describe(n *html.Node) string {
	words := "<" + n.Data
	for _, key := range []string{"class", "name", "href", "type"} {
		if value := attr(n, key); value != "" {
			words += fmt.Sprintf(" %s=%q", key, value)
		}
	}
	return words + ">"
}
