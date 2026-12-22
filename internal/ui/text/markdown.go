package text

import (
	"fmt"
	"io"
	"strings"

	"github.com/olle/docops/internal/view"
)

type Markdown struct{}

var markdownEscaper = strings.NewReplacer(
	"\\", "\\\\",
	"`", "\\`",
	"*", "\\*",
	"_", "\\_",
	"[", "\\[",
	"]", "\\]",
	"<", "\\<",
	">", "\\>",
)

func (Markdown) ContentType() string {
	return "text/markdown; charset=utf-8"
}

func (Markdown) Render(w io.Writer, snapshot view.Snapshot) error {
	if _, err := fmt.Fprintf(w, "# %s\n", markdownLine(snapshot.Greeting)); err != nil {
		return err
	}
	summaries := view.Summaries(snapshot)
	if len(summaries) == 0 {
		return nil
	}
	if _, err := io.WriteString(w, "\n## Specifications\n\n"); err != nil {
		return err
	}
	for _, doc := range summaries {
		if _, err := fmt.Fprintf(w, "- %s: %s\n", markdownLine(doc.KindLabel), markdownLine(doc.DisplayName)); err != nil {
			return err
		}
	}
	if inventories := view.C4Inventories(snapshot); len(inventories) > 0 {
		if _, err := io.WriteString(w, "\n## Architecture inventory\n"); err != nil {
			return err
		}
		for _, inventory := range inventories {
			if _, err := fmt.Fprintf(w, "\n### %s\n", markdownLine(inventory.Title)); err != nil {
				return err
			}
			if inventory.Description != "" {
				if _, err := fmt.Fprintf(w, "\n%s\n", markdownLine(inventory.Description)); err != nil {
					return err
				}
			}
			if len(inventory.Views) > 0 {
				if _, err := io.WriteString(w, "\nViews:\n"); err != nil {
					return err
				}
				for _, v := range inventory.Views {
					if _, err := fmt.Fprintf(w, "- %s\n", markdownLine(view.C4ViewLabel(v))); err != nil {
						return err
					}
				}
			}
			appendElements := func(title string, elements []view.C4Element) error {
				if len(elements) == 0 {
					return nil
				}
				if _, err := fmt.Fprintf(w, "\n%s:\n", title); err != nil {
					return err
				}
				for _, elem := range elements {
					line := view.C4ElementLabel(elem)
					if elem.Description != "" {
						line += ": " + elem.Description
					}
					if _, err := fmt.Fprintf(w, "- %s\n", markdownLine(line)); err != nil {
						return err
					}
				}
				return nil
			}
			for _, group := range []struct {
				title    string
				elements []view.C4Element
			}{
				{"People", inventory.People},
				{"Software systems", inventory.Systems},
				{"Containers", inventory.Containers},
			} {
				if err := appendElements(group.title, group.elements); err != nil {
					return err
				}
			}
			if len(inventory.Relationships) > 0 {
				if _, err := io.WriteString(w, "\nRelationships:\n"); err != nil {
					return err
				}
				for _, rel := range inventory.Relationships {
					if _, err := fmt.Fprintf(w, "- %s\n", markdownLine(view.C4RelationLabel(rel, inventory.Model))); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func markdownLine(s string) string {
	return markdownEscaper.Replace(strings.Join(strings.Fields(s), " "))
}
