package tui

import (
	"strings"

	"github.com/olle/docops/internal/view"
)

func detailContent(doc view.Document) string {
	title := doc.DisplayName
	if title == "" {
		title = doc.Source
	}
	fields := []string{
		doc.KindLabel + ": " + title,
		"",
		"Source:      " + doc.Source,
		"Spec ver:    " + doc.SpecVersion,
		"ID:          " + doc.ID,
		"Version:     " + doc.Version,
		"Title:       " + doc.Title,
		"Name:        " + doc.Name,
		"Description: " + doc.Description,
		"",
		"Channels:      " + joinValues(doc.Structure.Channels),
		"Operations:    " + joinValues(doc.Structure.Operations),
		"Paths:         " + joinValues(doc.Structure.Paths),
		"Methods:       " + joinMethods(doc.Structure.Methods),
		"Properties:    " + joinValues(doc.Structure.Properties),
		"Fields:        " + joinValues(doc.Structure.Fields),
		"Elements:      " + joinValues(doc.Structure.Elements),
		"Relationships: " + joinValues(doc.Structure.Relationships),
	}
	if doc.C4 != nil {
		fields = append(fields, "", "Architecture inventory:")
		fields = append(fields, view.C4InventoryLines(view.C4InventoryForDocument(doc))...)
	}
	return strings.Join(fields, "\n")
}

func joinValues(values []string) string {
	if len(values) == 0 {
		return "—"
	}
	return strings.Join(values, ", ")
}

func joinMethods(methods []view.Method) string {
	if len(methods) == 0 {
		return "—"
	}
	labels := make([]string, len(methods))
	for i, method := range methods {
		labels[i] = view.MethodLabel(method)
	}
	return strings.Join(labels, ", ")
}
