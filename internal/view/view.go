package view

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/olle/docops/internal/docops"
)

type Method = docops.Method
type C4Model = docops.C4Model
type C4Element = docops.C4Element
type C4Relation = docops.C4Relation
type C4View = docops.C4View
type C4Link = docops.DocOpsLink

type Structure struct {
	Channels      []string
	Operations    []string
	Paths         []string
	Methods       []Method
	Properties    []string
	Fields        []string
	Elements      []string
	Relationships []string
}

type Document struct {
	Source      string
	Kind        string
	KindLabel   string
	SpecVersion string
	ID          string
	Version     string
	Title       string
	Name        string
	DisplayName string
	Description string
	Structure   Structure
	C4          *C4Model
}

type C4Inventory struct {
	Title         string
	Description   string
	Views         []C4View
	People        []C4Element
	Systems       []C4Element
	Containers    []C4Element
	Relationships []C4Relation
	Model         *C4Model
}

type Snapshot struct {
	Greeting  string
	Documents []Document
	Warnings  []string
}

func NewSnapshot(name string, catalog docops.Catalog, err error) Snapshot {
	documents := make([]Document, 0, len(catalog.Documents))
	for _, spec := range catalog.Documents {
		documents = append(documents, Document{
			Source:      spec.Source,
			Kind:        string(spec.Kind),
			KindLabel:   KindLabel(spec.Kind),
			SpecVersion: spec.SpecVersion,
			ID:          spec.ID,
			Version:     spec.Version,
			Title:       spec.Title,
			Name:        spec.Name,
			DisplayName: preferredTitle(spec.Title, spec.Name),
			Description: spec.Description,
			Structure: Structure{
				Channels:      append([]string(nil), spec.Structure.Channels...),
				Operations:    append([]string(nil), spec.Structure.Operations...),
				Paths:         append([]string(nil), spec.Structure.Paths...),
				Methods:       append([]Method(nil), spec.Structure.Methods...),
				Properties:    append([]string(nil), spec.Structure.Properties...),
				Fields:        append([]string(nil), spec.Structure.Fields...),
				Elements:      append([]string(nil), spec.Structure.Elements...),
				Relationships: append([]string(nil), spec.Structure.Relationships...),
			},
			C4: cloneC4Model(spec.C4),
		})
	}
	return Snapshot{
		Greeting:  "Hello " + name + "!",
		Documents: documents,
		Warnings:  warningLines(err),
	}
}

func KindLabel(kind docops.Kind) string {
	switch kind {
	case docops.AsyncAPIKind:
		return "AsyncAPI"
	case docops.AvroKind:
		return "Avro"
	case docops.C4Kind:
		return "C4"
	case docops.JSONSchemaKind:
		return "JSON Schema"
	case docops.OpenAPIKind:
		return "OpenAPI"
	default:
		return "Unknown"
	}
}

func Summaries(snapshot Snapshot) []Document {
	summaries := make([]Document, 0, len(snapshot.Documents))
	for _, doc := range snapshot.Documents {
		if doc.Kind == "" || doc.DisplayName == "" {
			continue
		}
		summaries = append(summaries, doc)
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].KindLabel != summaries[j].KindLabel {
			return summaries[i].KindLabel < summaries[j].KindLabel
		}
		return summaries[i].DisplayName < summaries[j].DisplayName
	})
	return summaries
}

func Debug(snapshot Snapshot) string {
	return DebugAtDepth(snapshot, 3)
}

func DebugAtDepth(snapshot Snapshot, depth int) string {
	switch {
	case depth <= 1:
		return debugOverview(snapshot)
	case depth == 2:
		return debugCatalog(snapshot, false)
	default:
		return debugCatalog(snapshot, true)
	}
}

func debugOverview(snapshot Snapshot) string {
	var b strings.Builder
	b.WriteString("catalog:\n")
	fmt.Fprintf(&b, "  count: %d\n", len(snapshot.Documents))
	if len(snapshot.Documents) == 0 {
		return b.String()
	}
	b.WriteString("  documents:\n")
	for _, doc := range snapshot.Documents {
		fmt.Fprintf(&b, "    - %s: %s\n", doc.KindLabel, doc.DisplayName)
	}
	return b.String()
}

func debugCatalog(snapshot Snapshot, includeStructure bool) string {
	var b strings.Builder
	b.WriteString("catalog:\n")
	fmt.Fprintf(&b, "  count: %d\n", len(snapshot.Documents))
	if len(snapshot.Documents) == 0 {
		return b.String()
	}
	b.WriteString("  documents:\n")
	for _, doc := range snapshot.Documents {
		b.WriteString(indentDebugBlock("- "+debugDocument(doc, includeStructure), "    "))
	}
	return b.String()
}

func debugDocument(doc Document, includeStructure bool) string {
	var b strings.Builder
	b.WriteString("specification:\n")
	fmt.Fprintf(&b, "  source: %q\n", doc.Source)
	fmt.Fprintf(&b, "  kind: %s\n", doc.KindLabel)
	fmt.Fprintf(&b, "  specVersion: %q\n", doc.SpecVersion)
	fmt.Fprintf(&b, "  id: %q\n", doc.ID)
	fmt.Fprintf(&b, "  version: %q\n", doc.Version)
	fmt.Fprintf(&b, "  title: %q\n", doc.Title)
	fmt.Fprintf(&b, "  name: %q\n", doc.Name)
	fmt.Fprintf(&b, "  description: %q\n", doc.Description)
	if includeStructure {
		b.WriteString(indentDebugBlock(debugStructure(doc.Structure), "  "))
		if doc.C4 != nil {
			b.WriteString(indentDebugBlock(debugC4Model(doc.C4), "  "))
		}
	}
	return b.String()
}

func debugC4Model(model *C4Model) string {
	var b strings.Builder
	b.WriteString("model:\n")
	if len(model.Views) > 0 {
		views := make([]string, 0, len(model.Views))
		for _, view := range model.Views {
			label := preferredTitle(view.Title, view.Key, view.Kind)
			if view.Kind != "" && view.Kind != label {
				label += " [" + view.Kind + "]"
			}
			if view.Scope != "" {
				label += " scope=" + strconv.Quote(view.Scope)
			}
			if view.Description != "" {
				label += " " + strconv.Quote(view.Description)
			}
			views = append(views, label)
		}
		fmt.Fprintf(&b, "  views: %s\n", debugStringList(views))
	}
	b.WriteString("  elements:\n")
	for _, elem := range model.Elements {
		fmt.Fprintf(&b, "    - kind=%s id=%s name=%s description=%s",
			strconv.Quote(elem.Kind), strconv.Quote(elem.ID), strconv.Quote(elem.Name), strconv.Quote(elem.Description))
		if elem.ParentID != "" {
			fmt.Fprintf(&b, " parent=%s", strconv.Quote(elem.ParentID))
		}
		if elem.Technology != "" {
			fmt.Fprintf(&b, " technology=%s", strconv.Quote(elem.Technology))
		}
		if len(elem.Tags) > 0 {
			fmt.Fprintf(&b, " tags=%s", debugStringList(elem.Tags))
		}
		if elem.URL != "" {
			fmt.Fprintf(&b, " url=%s", strconv.Quote(elem.URL))
		}
		if len(elem.Properties) > 0 {
			fmt.Fprintf(&b, " properties=%s", debugC4Properties(elem.Properties))
		}
		if len(elem.Links) > 0 {
			fmt.Fprintf(&b, " links=%s", debugC4Links(elem.Links))
		}
		b.WriteString("\n")
	}
	b.WriteString("  relationships:\n")
	for _, rel := range model.Relationships {
		fmt.Fprintf(&b, "    - from=%s to=%s description=%s technology=%s",
			strconv.Quote(rel.From), strconv.Quote(rel.To), strconv.Quote(rel.Description), strconv.Quote(rel.Technology))
		if len(rel.Tags) > 0 {
			fmt.Fprintf(&b, " tags=%s", debugStringList(rel.Tags))
		}
		if len(rel.Properties) > 0 {
			fmt.Fprintf(&b, " properties=%s", debugC4Properties(rel.Properties))
		}
		if len(rel.Links) > 0 {
			fmt.Fprintf(&b, " links=%s", debugC4Links(rel.Links))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func debugC4Properties(properties map[string]string) string {
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	items := make([]string, 0, len(keys))
	for _, key := range keys {
		items = append(items, strconv.Quote(key)+"="+strconv.Quote(properties[key]))
	}
	return "[" + strings.Join(items, ", ") + "]"
}

func debugC4Links(links []C4Link) string {
	items := make([]string, 0, len(links))
	for _, link := range links {
		items = append(items, strconv.Quote(link.Rel+" -> "+link.Target))
	}
	return "[" + strings.Join(items, ", ") + "]"
}

func debugStructure(structure Structure) string {
	var b strings.Builder
	b.WriteString("structure:\n")
	fmt.Fprintf(&b, "  channels: %s\n", debugStringList(structure.Channels))
	fmt.Fprintf(&b, "  operations: %s\n", debugStringList(structure.Operations))
	fmt.Fprintf(&b, "  paths: %s\n", debugStringList(structure.Paths))
	fmt.Fprintf(&b, "  methods: %s\n", debugMethods(structure.Methods))
	fmt.Fprintf(&b, "  properties: %s\n", debugStringList(structure.Properties))
	fmt.Fprintf(&b, "  fields: %s\n", debugStringList(structure.Fields))
	fmt.Fprintf(&b, "  elements: %s\n", debugStringList(structure.Elements))
	fmt.Fprintf(&b, "  relationships: %s\n", debugStringList(structure.Relationships))
	return b.String()
}

func debugStringList(values []string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = strconv.Quote(value)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func debugMethods(methods []Method) string {
	quoted := make([]string, len(methods))
	for i, method := range methods {
		quoted[i] = strconv.Quote(MethodLabel(method))
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func MethodLabel(method Method) string {
	label := method.Name
	if method.Path != "" {
		label += " " + method.Path
	}
	if method.Summary != "" {
		return label + " - " + method.Summary
	}
	if method.OperationID != "" {
		return label + " - " + method.OperationID
	}
	return label
}

func indentDebugBlock(text, prefix string) string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n") + "\n"
}

func preferredTitle(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func warningLines(err error) []string {
	if err == nil {
		return nil
	}
	return strings.Split(err.Error(), "\n")
}
