package text

import (
	"io"

	"github.com/olle/docops/internal/assets"
	"github.com/olle/docops/internal/view"
)

type HTML struct{}

func (HTML) ContentType() string {
	return "text/html; charset=utf-8"
}

func (HTML) Render(w io.Writer, snapshot view.Snapshot) error {
	body := []htmlNode{htmlH1(snapshot.Greeting)}
	if summaries := view.Summaries(snapshot); len(summaries) > 0 {
		items := make([]htmlNode, 0, len(summaries))
		for _, doc := range summaries {
			items = append(items, htmlElement{tag: "li", children: []htmlNode{
				htmlElement{tag: "strong", children: []htmlNode{htmlText(doc.KindLabel)}},
				htmlText(": " + doc.DisplayName),
			}})
		}
		body = append(body, htmlElement{tag: "h2", children: []htmlNode{htmlText("Specifications")}})
		body = append(body, htmlElement{tag: "ul", children: items})
	}

	body = append(body, htmlInventoryNodes(view.C4Inventories(snapshot))...)

	page := htmlElement{
		tag:   "html",
		attrs: []htmlAttribute{{name: "lang", value: "en"}},
		children: []htmlNode{
			htmlElement{tag: "head", children: []htmlNode{
				htmlElement{tag: "meta", attrs: []htmlAttribute{{name: "charset", value: "utf-8"}}, void: true},
				htmlElement{tag: "title", children: []htmlNode{htmlText(snapshot.Greeting)}},
				htmlElement{tag: "style", children: []htmlNode{htmlRaw(assets.CSS)}},
			}},
			htmlElement{tag: "body", children: []htmlNode{
				htmlElement{tag: "main", children: body},
			}},
		},
	}

	if _, err := io.WriteString(w, "<!doctype html>\n"); err != nil {
		return err
	}
	if err := page.writeHTML(w); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	return err
}

func htmlInventoryNodes(inventories []view.C4Inventory) []htmlNode {
	if len(inventories) == 0 {
		return nil
	}
	nodes := []htmlNode{htmlElement{tag: "h2", children: []htmlNode{htmlText("Architecture inventory")}}}
	for _, inventory := range inventories {
		section := []htmlNode{htmlElement{tag: "h3", children: []htmlNode{htmlText(inventory.Title)}}}
		if inventory.Description != "" {
			section = append(section, htmlElement{tag: "p", children: []htmlNode{htmlText(inventory.Description)}})
		}
		if len(inventory.Views) > 0 {
			views := make([]htmlNode, 0, len(inventory.Views))
			for _, v := range inventory.Views {
				views = append(views, htmlElement{tag: "li", children: []htmlNode{htmlText(view.C4ViewLabel(v))}})
			}
			section = append(section, htmlInventoryGroup("Views", views))
		}
		appendElements := func(title string, elements []view.C4Element) {
			if len(elements) == 0 {
				return
			}
			items := make([]htmlNode, 0, len(elements))
			for _, elem := range elements {
				label := view.C4ElementLabel(elem)
				if elem.Description != "" {
					label += ": " + elem.Description
				}
				items = append(items, htmlElement{tag: "li", children: []htmlNode{htmlText(label)}})
			}
			section = append(section, htmlInventoryGroup(title, items))
		}
		appendElements("People", inventory.People)
		appendElements("Software systems", inventory.Systems)
		appendElements("Containers", inventory.Containers)
		if len(inventory.Relationships) > 0 {
			items := make([]htmlNode, 0, len(inventory.Relationships))
			for _, rel := range inventory.Relationships {
				items = append(items, htmlElement{tag: "li", children: []htmlNode{htmlText(view.C4RelationLabel(rel, inventory.Model))}})
			}
			section = append(section, htmlInventoryGroup("Relationships", items))
		}
		nodes = append(nodes, section...)
	}
	return nodes
}

func htmlInventoryGroup(title string, items []htmlNode) htmlNode {
	return htmlElement{tag: "section", children: []htmlNode{
		htmlElement{tag: "h4", children: []htmlNode{htmlText(title)}},
		htmlElement{tag: "ul", children: items},
	}}
}
