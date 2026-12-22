package docops

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var dslRelationshipPattern = regexp.MustCompile(`^(.*?)(--[a-zA-Z0-9_-]*->|->)(.*)$`)

type dslLink struct {
	Rel    string
	Target string
	Title  string
	Node   string
}

type dslElement struct {
	kind        string
	identifier  string
	name        string
	description string
	technology  string
	tags        []string
	url         string
	properties  map[string]string
	links       []dslLink
	containers  []*dslElement
}

type dslRelationship struct {
	from        string
	to          string
	description string
	technology  string
	tags        []string
	url         string
	properties  map[string]string
	links       []dslLink
}

type dslView struct {
	key         string
	kind        string
	scope       string
	title       string
	description string
}

type dslWorkspace struct {
	name          string
	description   string
	tags          []string
	url           string
	properties    map[string]string
	links         []dslLink
	people        []*dslElement
	systems       []*dslElement
	relationships []*dslRelationship
	views         []*dslView
}

type dslFrame struct {
	kind         string
	element      *dslElement
	relationship *dslRelationship
	view         *dslView
}

type dslParser struct {
	workspace   *dslWorkspace
	stack       []dslFrame
	identifiers map[string]*dslElement
}

// ParseStructurizrDSLObject parses the Structurizr C4 DSL subset used by DocOps
// and projects it onto the same object shape as the DocOps C4 YAML format.
//
// Native DSL metadata (properties, tags, url) and docops.link.* properties are
// retained in x-docops so the shared model can carry identity and links across
// formats without coupling the engine to DSL syntax.
func ParseStructurizrDSLObject(data []byte) (map[string]any, error) {
	p := &dslParser{
		workspace: &dslWorkspace{
			properties: map[string]string{},
		},
		identifiers: map[string]*dslElement{},
	}
	if err := p.parseLines(string(data)); err != nil {
		return nil, err
	}
	p.resolveIdentifiers()
	return p.object(), nil
}

func IsStructurizrDSL(data []byte) bool {
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(stripDSLComment(raw))
		if line == "" {
			continue
		}
		tokens := dslTokens(line)
		return len(tokens) > 0 && tokens[0] == "workspace"
	}
	return false
}

func (p *dslParser) parseLines(content string) error {
	inBlockComment := false
	for number, raw := range strings.Split(content, "\n") {
		var cleaned string
		cleaned, inBlockComment = stripDSLBlockComment(stripDSLComment(raw), inBlockComment)
		line := strings.TrimSpace(cleaned)
		if line == "" {
			continue
		}
		if err := p.parseLine(line); err != nil {
			return fmt.Errorf("line %d: %w", number+1, err)
		}
	}
	return nil
}

func (p *dslParser) parseLine(line string) error {
	if line == "}" {
		if len(p.stack) == 0 {
			return fmt.Errorf("unexpected closing brace")
		}
		p.stack = p.stack[:len(p.stack)-1]
		return nil
	}

	body := line
	opens := false
	if strings.HasSuffix(body, "{") {
		body = strings.TrimSpace(strings.TrimSuffix(body, "{"))
		opens = true
	}
	tokens := dslTokens(body)
	if len(tokens) == 0 {
		return nil
	}

	if p.inIgnore() || strings.HasPrefix(tokens[0], "!") {
		if opens {
			p.stack = append(p.stack, dslFrame{kind: "ignore"})
		}
		return nil
	}

	if rel, ok := parseDSLRelationship(tokens); ok {
		if opens {
			p.workspace.relationships = append(p.workspace.relationships, rel)
			p.stack = append(p.stack, dslFrame{kind: "relationship", relationship: rel})
		} else {
			p.workspace.relationships = append(p.workspace.relationships, rel)
		}
		return nil
	}

	if opens && tokens[0] == "workspace" {
		p.workspace.name = dslArg(tokens, 1)
		p.workspace.description = dslArg(tokens, 2)
		p.stack = append(p.stack, dslFrame{kind: "workspace"})
		return nil
	}
	if opens && tokens[0] == "model" {
		p.stack = append(p.stack, dslFrame{kind: "model"})
		return nil
	}
	if opens && tokens[0] == "views" {
		p.stack = append(p.stack, dslFrame{kind: "views"})
		return nil
	}
	if p.inViews() {
		if opens {
			if view, ok := parseDSLView(tokens); ok {
				p.workspace.views = append(p.workspace.views, view)
				p.stack = append(p.stack, dslFrame{kind: "view", view: view})
			} else {
				p.stack = append(p.stack, dslFrame{kind: "ignore"})
			}
		} else if p.current().view != nil {
			return p.applyStatement(tokens)
		}
		return nil
	}
	if opens && tokens[0] == "properties" {
		target := p.current()
		p.stack = append(p.stack, dslFrame{
			kind:         "properties",
			element:      target.element,
			relationship: target.relationship,
		})
		return nil
	}

	if elem, ok := parseDSLElement(tokens); ok {
		parent := p.currentElement()
		identifier := elem.identifier
		if parent != nil {
			if parent.kind == "softwareSystem" {
				identifier = parent.identifier + "." + identifier
			}
			elem.identifier = identifier
			parent.containers = append(parent.containers, elem)
		} else if elem.kind == "person" {
			p.workspace.people = append(p.workspace.people, elem)
		} else {
			p.workspace.systems = append(p.workspace.systems, elem)
		}
		if identifier != "" {
			p.identifiers[identifier] = elem
			leaf := identifier
			if index := strings.LastIndex(identifier, "."); index >= 0 {
				leaf = identifier[index+1:]
			}
			if _, exists := p.identifiers[leaf]; !exists {
				p.identifiers[leaf] = elem
			}
		}
		if opens {
			p.stack = append(p.stack, dslFrame{kind: "element", element: elem})
		}
		return nil
	}

	if opens {
		p.stack = append(p.stack, dslFrame{kind: "ignore"})
		return nil
	}

	return p.applyStatement(tokens)
}

func (p *dslParser) applyStatement(tokens []string) error {
	frame := p.current()
	if frame.kind == "properties" {
		if len(tokens) < 2 {
			return nil
		}
		key := tokens[0]
		value := strings.Join(tokens[1:], " ")
		switch {
		case frame.element != nil:
			frame.element.properties[key] = value
		case frame.relationship != nil:
			frame.relationship.properties[key] = value
		default:
			p.workspace.properties[key] = value
		}
		return nil
	}

	if frame.kind == "ignore" {
		return nil
	}

	key := tokens[0]
	value := dslArg(tokens, 1)
	if frame.view != nil {
		switch key {
		case "title":
			frame.view.title = value
		case "description":
			frame.view.description = value
		}
		return nil
	}
	switch key {
	case "name", "description", "technology", "url":
		if frame.element != nil {
			switch key {
			case "name":
				frame.element.name = value
			case "description":
				frame.element.description = value
			case "technology":
				frame.element.technology = value
			case "url":
				frame.element.url = value
			}
		} else if frame.relationship != nil {
			switch key {
			case "description":
				frame.relationship.description = value
			case "technology":
				frame.relationship.technology = value
			case "url":
				frame.relationship.url = value
			}
		} else if frame.kind == "workspace" {
			switch key {
			case "name":
				p.workspace.name = value
			case "description":
				p.workspace.description = value
			case "url":
				p.workspace.url = value
			}
		}
	case "tag", "tags":
		values := append([]string(nil), tokens[1:]...)
		if frame.element != nil {
			frame.element.tags = append(frame.element.tags, splitDSLTags(values)...)
		} else if frame.relationship != nil {
			frame.relationship.tags = append(frame.relationship.tags, splitDSLTags(values)...)
		} else if frame.kind == "workspace" {
			p.workspace.tags = append(p.workspace.tags, splitDSLTags(values)...)
		}
	}
	return nil
}

func (p *dslParser) inViews() bool {
	if len(p.stack) == 0 {
		return false
	}
	kind := p.stack[len(p.stack)-1].kind
	return kind == "views" || kind == "view"
}

func (p *dslParser) current() dslFrame {
	if len(p.stack) == 0 {
		return dslFrame{kind: "workspace"}
	}
	return p.stack[len(p.stack)-1]
}

func (p *dslParser) inIgnore() bool {
	for _, frame := range p.stack {
		if frame.kind == "ignore" {
			return true
		}
	}
	return false
}

func (p *dslParser) currentElement() *dslElement {
	for i := len(p.stack) - 1; i >= 0; i-- {
		if p.stack[i].element != nil {
			return p.stack[i].element
		}
		if p.stack[i].kind == "ignore" {
			return nil
		}
	}
	return nil
}

func (p *dslParser) resolveIdentifiers() {
	for _, rel := range p.workspace.relationships {
		rel.from = p.stableID(rel.from)
		rel.to = p.stableID(rel.to)
	}
}

func (p *dslParser) stableID(identifier string) string {
	elem, ok := p.identifiers[identifier]
	if !ok {
		return identifier
	}
	if id := elem.properties["docops.id"]; id != "" {
		return id
	}
	if elem.identifier != "" {
		return elem.identifier
	}
	return elem.name
}

func (p *dslParser) object() map[string]any {
	version := p.workspace.properties["docops.version"]
	if version == "" {
		version = "c4/dsl"
	}
	docID := p.workspace.properties["docops.id"]
	object := map[string]any{
		"docops":      version,
		"id":          docID,
		"title":       p.workspace.name,
		"description": p.workspace.description,
		"properties":  dslPropertiesObject(p.workspace.properties),
		"x-docops":    dslMetadataObject(p.workspace.tags, p.workspace.url, p.workspace.properties, dslLinksFromProperties(p.workspace.properties), docID),
		"people":      make([]any, 0, len(p.workspace.people)),
		"systems":     make([]any, 0, len(p.workspace.systems)),
	}
	for _, person := range p.workspace.people {
		object["people"] = append(object["people"].([]any), dslElementObject(person))
	}
	for _, system := range p.workspace.systems {
		object["systems"] = append(object["systems"].([]any), dslSystemObject(system))
	}
	relationships := make([]any, 0, len(p.workspace.relationships))
	for _, rel := range p.workspace.relationships {
		item := map[string]any{
			"from":        rel.from,
			"to":          rel.to,
			"description": rel.description,
			"technology":  rel.technology,
			"x-docops":    dslMetadataObject(rel.tags, rel.url, rel.properties, dslLinksFromProperties(rel.properties), ""),
		}
		relationships = append(relationships, item)
	}
	object["relationships"] = relationships
	views := make([]any, 0, len(p.workspace.views))
	for _, view := range p.workspace.views {
		views = append(views, map[string]any{
			"key":         view.key,
			"kind":        view.kind,
			"scope":       p.stableID(view.scope),
			"title":       view.title,
			"description": view.description,
		})
	}
	object["views"] = views
	return object
}

func parseDSLView(tokens []string) (*dslView, bool) {
	if len(tokens) == 0 {
		return nil, false
	}
	kind := tokens[0]
	switch kind {
	case "systemContext", "container", "component", "systemLandscape", "dynamic", "filtered", "deployment", "custom":
	default:
		return nil, false
	}
	view := &dslView{kind: kind}
	scoped := kind != "systemLandscape" && kind != "custom"
	index := 1
	if scoped && index < len(tokens) {
		view.scope = tokens[index]
		index++
	}
	if index < len(tokens) {
		view.key = tokens[index]
		index++
	}
	if index < len(tokens) {
		view.description = tokens[index]
	}
	return view, true
}

func dslSystemObject(system *dslElement) map[string]any {
	object := dslElementObject(system)
	containers := make([]any, 0, len(system.containers))
	for _, container := range system.containers {
		containers = append(containers, dslElementObject(container))
	}
	object["containers"] = containers
	return object
}

func dslElementObject(elem *dslElement) map[string]any {
	stable := elem.properties["docops.id"]
	if stable == "" {
		stable = elem.identifier
	}
	return map[string]any{
		"id":          stable,
		"name":        elem.name,
		"description": elem.description,
		"technology":  elem.technology,
		"tags":        append([]string(nil), elem.tags...),
		"url":         elem.url,
		"properties":  dslPropertiesObject(elem.properties),
		"x-docops":    dslMetadataObject(elem.tags, elem.url, elem.properties, dslLinksFromProperties(elem.properties), ""),
	}
}

func dslPropertiesObject(properties map[string]string) map[string]any {
	object := make(map[string]any, len(properties))
	for key, value := range properties {
		object[key] = value
	}
	return object
}

func dslMetadataObject(tags []string, url string, properties map[string]string, links []dslLink, id string) map[string]any {
	metadata := map[string]any{}
	if id != "" {
		metadata["id"] = id
	}
	if len(tags) > 0 {
		metadata["tags"] = append([]string(nil), tags...)
	}
	if url != "" {
		metadata["url"] = url
	}
	if len(properties) > 0 {
		metadata["properties"] = dslPropertiesObject(properties)
	}
	if len(links) > 0 {
		metadata["links"] = dslLinksObject(links)
	}
	return metadata
}

func dslLinksObject(links []dslLink) []any {
	items := make([]any, 0, len(links))
	for _, link := range links {
		item := map[string]any{"rel": link.Rel, "target": link.Target}
		if link.Title != "" {
			item["title"] = link.Title
		}
		if link.Node != "" {
			item["node"] = link.Node
		}
		items = append(items, item)
	}
	return items
}

// dslLinksFromProperties reads the flat docops.link.N.{rel,target,title,node}
// convention used to carry x-docops-style links in native Structurizr properties.
func dslLinksFromProperties(properties map[string]string) []dslLink {
	indices := map[int]bool{}
	for key := range properties {
		parts := strings.Split(key, ".")
		if len(parts) == 4 && parts[0] == "docops" && parts[1] == "link" {
			if index, err := strconv.Atoi(parts[2]); err == nil {
				indices[index] = true
			}
		}
	}
	ordered := make([]int, 0, len(indices))
	for index := range indices {
		ordered = append(ordered, index)
	}
	sort.Ints(ordered)

	var links []dslLink
	for _, index := range ordered {
		prefix := fmt.Sprintf("docops.link.%d.", index)
		link := dslLink{
			Rel:    properties[prefix+"rel"],
			Target: properties[prefix+"target"],
			Title:  properties[prefix+"title"],
			Node:   properties[prefix+"node"],
		}
		if link.Target != "" {
			links = append(links, link)
		}
	}
	return links
}

func parseDSLElement(tokens []string) (*dslElement, bool) {
	offset := 0
	identifier := ""
	if len(tokens) >= 3 && tokens[1] == "=" {
		identifier = tokens[0]
		offset = 2
	}
	if offset >= len(tokens) {
		return nil, false
	}
	kind := tokens[offset]
	switch kind {
	case "person", "softwareSystem", "container", "component":
	default:
		return nil, false
	}
	elem := &dslElement{
		kind:       kind,
		identifier: identifier,
		properties: map[string]string{},
	}
	args := tokens[offset+1:]
	if len(args) > 0 {
		elem.name = args[0]
	}
	switch kind {
	case "container", "component":
		if len(args) > 1 {
			elem.description = args[1]
		}
		if len(args) > 2 {
			// technology precedes optional tags; a lone trailing arg is technology.
			if len(args) == 3 {
				elem.technology = args[2]
			} else {
				elem.technology = args[2]
				elem.tags = splitDSLTags(args[3:])
			}
		}
	default:
		if len(args) > 1 {
			elem.description = args[1]
		}
		elem.tags = splitDSLTags(args[2:])
	}
	return elem, true
}

func parseDSLRelationship(tokens []string) (*dslRelationship, bool) {
	for index, token := range tokens {
		parts := dslRelationshipPattern.FindStringSubmatch(token)
		if parts == nil {
			continue
		}
		from := strings.TrimSpace(parts[1])
		if from == "" && index > 0 {
			from = tokens[index-1]
		}
		to := strings.TrimSpace(parts[3])
		if to == "" && index+1 < len(tokens) {
			to = tokens[index+1]
		}
		rel := &dslRelationship{
			from:       from,
			to:         to,
			properties: map[string]string{},
		}
		if strings.HasPrefix(parts[2], "--") && parts[2] != "->" {
			rel.technology = strings.TrimSuffix(strings.TrimPrefix(parts[2], "--"), "->")
		}
		args := tokens[index+1:]
		if to != "" && len(args) > 0 && args[0] == to {
			args = args[1:]
		}
		if len(args) > 0 {
			rel.description = args[0]
		}
		if len(args) > 1 {
			rel.technology = args[1]
		}
		rel.tags = splitDSLTags(args[2:])
		return rel, true
	}
	return nil, false
}

func dslArg(tokens []string, index int) string {
	if index >= len(tokens) {
		return ""
	}
	return tokens[index]
}

func splitDSLTags(tokens []string) []string {
	var tags []string
	for _, token := range tokens {
		for _, tag := range strings.Split(token, ",") {
			if tag = strings.TrimSpace(tag); tag != "" {
				tags = appendUnique(tags, tag)
			}
		}
	}
	return tags
}

func stripDSLComment(line string) string {
	quote := rune(0)
	escaped := false
	for index, char := range line {
		if escaped {
			escaped = false
			continue
		}
		if char == '\\' && quote != 0 {
			escaped = true
			continue
		}
		if quote != 0 {
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '"' || char == '\'' {
			quote = char
			continue
		}
		if char == '/' && index+1 < len(line) && line[index+1] == '/' {
			return line[:index]
		}
	}
	return line
}

func stripDSLBlockComment(line string, inBlock bool) (string, bool) {
	var out strings.Builder
	for index := 0; index < len(line); {
		if inBlock {
			end := strings.Index(line[index:], "*/")
			if end < 0 {
				return out.String(), true
			}
			inBlock = false
			index += end + 2
			continue
		}
		if index+1 < len(line) && line[index] == '/' && line[index+1] == '*' {
			inBlock = true
			index += 2
			continue
		}
		out.WriteByte(line[index])
		index++
	}
	return out.String(), inBlock
}

func dslTokens(line string) []string {
	var tokens []string
	var current strings.Builder
	inToken := false

	flush := func() {
		if inToken {
			tokens = append(tokens, current.String())
			current.Reset()
			inToken = false
		}
	}

	for index := 0; index < len(line); {
		char := line[index]
		if char == '"' || char == '\'' {
			quote := char
			end := index + 1
			for end < len(line) {
				if line[end] == '\\' && end+1 < len(line) {
					end += 2
					continue
				}
				if line[end] == quote {
					break
				}
				end++
			}
			raw := line[index+1 : min(end, len(line))]
			if quote == '"' {
				if value, err := strconv.Unquote(`"` + raw + `"`); err == nil {
					current.WriteString(value)
				} else {
					current.WriteString(raw)
				}
			} else {
				current.WriteString(strings.ReplaceAll(strings.ReplaceAll(raw, `\'`, `'`), `\\`, `\`))
			}
			inToken = true
			if end < len(line) {
				index = end + 1
			} else {
				index = end
			}
			continue
		}
		if char == '-' && index+1 < len(line) && line[index+1] == '>' {
			flush()
			tokens = append(tokens, "->")
			index += 2
			continue
		}
		if char == '-' && index+1 < len(line) && line[index+1] == '-' {
			if arrow := strings.Index(line[index:], "->"); arrow >= 0 {
				flush()
				tokens = append(tokens, line[index:index+arrow+2])
				index += arrow + 2
				continue
			}
		}
		if char == ' ' || char == '\t' || char == '\r' {
			flush()
			index++
			continue
		}
		current.WriteByte(char)
		inToken = true
		index++
	}
	flush()
	return tokens
}
