package view

import "strings"

func cloneC4Model(model *C4Model) *C4Model {
	if model == nil {
		return nil
	}
	cloned := &C4Model{
		Elements:      make([]C4Element, 0, len(model.Elements)),
		Relationships: make([]C4Relation, 0, len(model.Relationships)),
		Views:         append([]C4View(nil), model.Views...),
	}
	for _, elem := range model.Elements {
		cloned.Elements = append(cloned.Elements, C4Element{
			ID:          elem.ID,
			Name:        elem.Name,
			Description: elem.Description,
			Technology:  elem.Technology,
			Kind:        elem.Kind,
			ParentID:    elem.ParentID,
			Properties:  cloneC4Properties(elem.Properties),
			Tags:        append([]string(nil), elem.Tags...),
			URL:         elem.URL,
			Links:       append([]C4Link(nil), elem.Links...),
		})
	}
	for _, rel := range model.Relationships {
		cloned.Relationships = append(cloned.Relationships, C4Relation{
			From:        rel.From,
			To:          rel.To,
			Description: rel.Description,
			Technology:  rel.Technology,
			Properties:  cloneC4Properties(rel.Properties),
			Tags:        append([]string(nil), rel.Tags...),
			URL:         rel.URL,
			Links:       append([]C4Link(nil), rel.Links...),
		})
	}
	return cloned
}

func cloneC4Properties(properties map[string]string) map[string]string {
	if properties == nil {
		return nil
	}
	copied := make(map[string]string, len(properties))
	for key, value := range properties {
		copied[key] = value
	}
	return copied
}

// C4Inventories projects the structured C4 models in a snapshot into grouped,
// human-navigable inventories in document order.
func C4Inventories(snapshot Snapshot) []C4Inventory {
	var inventories []C4Inventory
	for _, doc := range snapshot.Documents {
		if doc.C4 == nil {
			continue
		}
		inventories = append(inventories, C4InventoryForDocument(doc))
	}
	return inventories
}

func C4InventoryForDocument(doc Document) C4Inventory {
	inventory := C4Inventory{
		Title:         preferredTitle(doc.Title, doc.DisplayName, doc.Source),
		Description:   doc.Description,
		Views:         append([]C4View(nil), doc.C4.Views...),
		Relationships: append([]C4Relation(nil), doc.C4.Relationships...),
		Model:         doc.C4,
	}
	if doc.C4 != nil {
		for _, elem := range doc.C4.Elements {
			switch elem.Kind {
			case "person":
				inventory.People = append(inventory.People, elem)
			case "softwareSystem":
				inventory.Systems = append(inventory.Systems, elem)
			case "container":
				inventory.Containers = append(inventory.Containers, elem)
			}
		}
	}
	return inventory
}

func C4ElementLabel(elem C4Element) string {
	label := preferredTitle(elem.Name, elem.ID)
	if elem.Technology != "" {
		label += " [" + elem.Technology + "]"
	}
	return label
}

func C4RelationLabel(rel C4Relation, model *C4Model) string {
	names := c4NamesByID(model)
	from := preferredTitle(names[rel.From], rel.From)
	to := preferredTitle(names[rel.To], rel.To)
	label := from + " -> " + to
	if rel.Description != "" {
		label += ": " + rel.Description
	}
	if rel.Technology != "" {
		label += " (" + rel.Technology + ")"
	}
	return label
}

func C4ViewLabel(view C4View) string {
	label := preferredTitle(view.Title, view.Key, view.Kind)
	if view.Kind != "" && view.Kind != label {
		label += " (" + view.Kind + ")"
	}
	if view.Description != "" {
		label += ": " + view.Description
	}
	return label
}

func c4NamesByID(model *C4Model) map[string]string {
	names := map[string]string{}
	if model == nil {
		return names
	}
	for _, elem := range model.Elements {
		names[elem.ID] = preferredTitle(elem.Name, elem.ID)
	}
	return names
}

// C4InventoryLines produces a stable plain-text representation of a structured
// C4 inventory, shared by static text, PDF and workbench detail views.
func C4InventoryLines(inventory C4Inventory) []string {
	var lines []string
	lines = append(lines, inventory.Title)
	if inventory.Description != "" {
		lines = append(lines, inventory.Description)
	}
	if len(inventory.Views) > 0 {
		views := make([]string, 0, len(inventory.Views))
		for _, view := range inventory.Views {
			views = append(views, C4ViewLabel(view))
		}
		lines = append(lines, "Views: "+strings.Join(views, ", "))
	}
	appendSection := func(title string, elements []C4Element) {
		if len(elements) == 0 {
			return
		}
		lines = append(lines, title+":")
		for _, elem := range elements {
			line := "- " + C4ElementLabel(elem)
			if elem.Description != "" {
				line += ": " + elem.Description
			}
			lines = append(lines, line)
			lines = append(lines, c4MetadataLines(elem.Tags, elem.URL, elem.Links)...)
		}
	}
	appendSection("People", inventory.People)
	appendSection("Software systems", inventory.Systems)
	appendSection("Containers", inventory.Containers)
	if len(inventory.Relationships) > 0 {
		lines = append(lines, "Relationships:")
		for _, rel := range inventory.Relationships {
			lines = append(lines, "- "+C4RelationLabel(rel, inventory.Model))
			lines = append(lines, c4MetadataLines(rel.Tags, rel.URL, rel.Links)...)
		}
	}
	return lines
}

func c4MetadataLines(tags []string, url string, links []C4Link) []string {
	var lines []string
	if len(tags) > 0 {
		lines = append(lines, "  tags: "+strings.Join(tags, ", "))
	}
	if url != "" {
		lines = append(lines, "  url: "+url)
	}
	for _, link := range links {
		line := "  link: " + link.Rel + " -> " + link.Target
		if link.Title != "" {
			line += " (" + link.Title + ")"
		}
		lines = append(lines, line)
	}
	return lines
}
