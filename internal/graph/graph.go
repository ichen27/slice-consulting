package graph

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Node struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Group      string `json:"group"`
	Links      int    `json:"links"`
	FileType   string `json:"file_type,omitempty"`
	SourceFile string `json:"source_file,omitempty"`
	Community  int    `json:"community"`
}

type Edge struct {
	Source          string  `json:"source"`
	Target          string  `json:"target"`
	Relation        string  `json:"relation"`
	Confidence      string  `json:"confidence"`
	ConfidenceScore float64 `json:"confidence_score"`
}

type Community struct {
	ID       int      `json:"id"`
	Label    string   `json:"label"`
	Nodes    []string `json:"nodes"`
	Cohesion float64  `json:"cohesion"`
}

type Graph struct {
	Nodes       []Node      `json:"nodes"`
	Edges       []Edge      `json:"edges"`
	Communities []Community `json:"communities"`
}

// GraphifyGraph is the schema used by graphify's graph.json
type GraphifyGraph struct {
	Nodes       []GraphifyNode      `json:"nodes"`
	Edges       []GraphifyEdge      `json:"edges"`
	Hyperedges  []interface{}       `json:"hyperedges"`
	Communities map[string][]string `json:"communities"`
	Cohesion    map[string]float64  `json:"cohesion"`
}

type GraphifyNode struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	FileType   string `json:"file_type"`
	SourceFile string `json:"source_file"`
}

type GraphifyEdge struct {
	Source          string  `json:"source"`
	Target          string  `json:"target"`
	Relation        string  `json:"relation"`
	Confidence      string  `json:"confidence"`
	ConfidenceScore float64 `json:"confidence_score"`
	Weight          float64 `json:"weight"`
}

var linkRegex = regexp.MustCompile(`\[([^\]]*)\]\(([^)]+)\)`)
var wikilinkRegex = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
var headingRegex = regexp.MustCompile(`(?m)^#{1,3}\s+(.+)$`)

type Builder struct {
	root string
}

func NewBuilder(root string) *Builder {
	return &Builder{root: root}
}

func (b *Builder) Build(scope string) (*Graph, error) {
	clean := filepath.Clean(scope)
	if filepath.IsAbs(scope) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("invalid graph scope")
	}
	current := b.root
	if clean != "." {
		for _, part := range strings.Split(clean, string(filepath.Separator)) {
			current = filepath.Join(current, part)
			info, err := os.Lstat(current)
			if os.IsNotExist(err) {
				break
			}
			if err != nil {
				return nil, err
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("symlink graph scope is not allowed")
			}
		}
	}

	// Check for graphify output first
	graphifyPath := filepath.Join(b.root, scope, "graphify-out", "graph.json")
	if g, err := b.loadGraphify(graphifyPath); err == nil {
		return g, nil
	}

	// Fall back to our own builder
	return b.buildFromFiles(scope)
}

func (b *Builder) loadGraphify(path string) (*Graph, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("symlink graph cache is not allowed")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var gg GraphifyGraph
	if err := json.Unmarshal(data, &gg); err != nil {
		return nil, err
	}

	// Convert graphify format to our format
	communityMap := map[string]int{} // node_id -> community_id
	var communities []Community
	idx := 0
	for label, nodeIDs := range gg.Communities {
		cohesion := 0.0
		if c, ok := gg.Cohesion[label]; ok {
			cohesion = c
		}
		communities = append(communities, Community{
			ID:       idx,
			Label:    label,
			Nodes:    nodeIDs,
			Cohesion: cohesion,
		})
		for _, nid := range nodeIDs {
			communityMap[nid] = idx
		}
		idx++
	}

	nodes := make([]Node, 0, len(gg.Nodes))
	for _, gn := range gg.Nodes {
		comm := 0
		if c, ok := communityMap[gn.ID]; ok {
			comm = c
		}
		nodes = append(nodes, Node{
			ID:         gn.ID,
			Label:      gn.Label,
			Group:      gn.FileType,
			FileType:   gn.FileType,
			SourceFile: gn.SourceFile,
			Community:  comm,
		})
	}

	edges := make([]Edge, 0, len(gg.Edges))
	for _, ge := range gg.Edges {
		edges = append(edges, Edge{
			Source:          ge.Source,
			Target:          ge.Target,
			Relation:        ge.Relation,
			Confidence:      ge.Confidence,
			ConfidenceScore: ge.ConfidenceScore,
		})
	}

	// Count links
	linkCount := map[string]int{}
	for _, e := range edges {
		linkCount[e.Source]++
		linkCount[e.Target]++
	}
	for i := range nodes {
		nodes[i].Links = linkCount[nodes[i].ID]
	}

	return &Graph{Nodes: nodes, Edges: edges, Communities: communities}, nil
}

func (b *Builder) buildFromFiles(scope string) (*Graph, error) {
	scopePath := filepath.Join(b.root, scope)

	// Collect all .md files
	type fileInfo struct {
		relPath  string
		title    string
		keywords []string
		headings []string
	}
	files := map[string]*fileInfo{}

	err := filepath.WalkDir(scopePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			rel, _ := filepath.Rel(b.root, path)
			title := extractTitle(path)
			if title == "" {
				title = strings.TrimSuffix(filepath.Base(rel), ".md")
			}
			headings := extractHeadings(path)
			keywords := extractKeywords(headings, title)
			files[rel] = &fileInfo{
				relPath:  rel,
				title:    title,
				keywords: keywords,
				headings: headings,
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Build nodes
	nodes := make(map[string]*Node)
	for filePath, info := range files {
		group := extractGroup(filePath, scope)
		nodes[filePath] = &Node{
			ID:         filePath,
			Label:      info.title,
			Group:      group,
			FileType:   "document",
			SourceFile: filePath,
			Links:      0,
		}
	}

	// Extract edges
	var edges []Edge
	edgeSet := map[string]bool{}

	addEdge := func(src, tgt, relation, confidence string, score float64) {
		key := src + "|" + tgt + "|" + relation
		if edgeSet[key] || src == tgt {
			return
		}
		edgeSet[key] = true
		edges = append(edges, Edge{
			Source:          src,
			Target:          tgt,
			Relation:        relation,
			Confidence:      confidence,
			ConfidenceScore: score,
		})
		if n, ok := nodes[src]; ok {
			n.Links++
		}
		if n, ok := nodes[tgt]; ok {
			n.Links++
		}
	}

	// Basename index for Obsidian-style wikilinks that name a file by basename only
	basenameIndex := map[string][]string{}
	for f := range files {
		basenameIndex[filepath.Base(f)] = append(basenameIndex[filepath.Base(f)], f)
	}

	// 1. Explicit markdown links and wikilinks
	for filePath := range files {
		fullPath := filepath.Join(b.root, filePath)
		links := extractLinks(fullPath, filePath)
		for _, targetRel := range links {
			dir := filepath.Dir(filePath)
			resolved := filepath.Clean(filepath.Join(dir, targetRel))
			if files[resolved] == nil && !strings.Contains(targetRel, "/") {
				if matches := basenameIndex[targetRel]; len(matches) == 1 {
					resolved = matches[0]
				}
			}
			if files[resolved] != nil {
				addEdge(filePath, resolved, "references", "EXTRACTED", 1.0)
			}
		}
	}

	// 2. Shared keywords/headings (semantic similarity)
	fileList := make([]string, 0, len(files))
	for f := range files {
		fileList = append(fileList, f)
	}
	sort.Strings(fileList)

	for i := 0; i < len(fileList); i++ {
		for j := i + 1; j < len(fileList); j++ {
			a := files[fileList[i]]
			bb := files[fileList[j]]
			overlap := keywordOverlap(a.keywords, bb.keywords)
			if overlap >= 4 {
				score := math.Min(1.0, float64(overlap)*0.15)
				addEdge(fileList[i], fileList[j], "conceptually_related_to", "INFERRED", score)
			}
		}
	}

	// 3. Same-directory proximity (chain neighbors only)
	for _, group := range dirGroupFiles(fileList) {
		if len(group) <= 1 || len(group) > 40 {
			continue
		}
		for i := 1; i < len(group); i++ {
			addEdge(group[i-1], group[i], "shares_data_with", "INFERRED", 0.3)
		}
	}

	// Community detection (simple label propagation)
	nodeSlice := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		nodeSlice = append(nodeSlice, *n)
	}

	communities := detectCommunities(nodeSlice, edges)

	// Assign community IDs to nodes
	communityMap := map[string]int{}
	for _, c := range communities {
		for _, nid := range c.Nodes {
			communityMap[nid] = c.ID
		}
	}
	for i := range nodeSlice {
		if cid, ok := communityMap[nodeSlice[i].ID]; ok {
			nodeSlice[i].Community = cid
		}
	}

	if edges == nil {
		edges = []Edge{}
	}

	return &Graph{Nodes: nodeSlice, Edges: edges, Communities: communities}, nil
}

// detectCommunities uses a simple connected-component + directory-based clustering
func detectCommunities(nodes []Node, edges []Edge) []Community {
	// Build adjacency list
	adj := map[string]map[string]bool{}
	for _, n := range nodes {
		adj[n.ID] = map[string]bool{}
	}
	for _, e := range edges {
		if _, ok := adj[e.Source]; ok {
			adj[e.Source][e.Target] = true
		}
		if _, ok := adj[e.Target]; ok {
			adj[e.Target][e.Source] = true
		}
	}

	// Group by leaf directory (deepest folder the file is in)
	dirMap := map[string][]string{}
	for _, n := range nodes {
		parts := strings.Split(n.ID, "/")
		dir := strings.Join(parts[:len(parts)-1], "/")
		dirMap[dir] = append(dirMap[dir], n.ID)
	}

	// Merge very small groups (< 3 files) into their parent
	for dir, nodeIDs := range dirMap {
		if len(nodeIDs) < 3 {
			parts := strings.Split(dir, "/")
			if len(parts) > 1 {
				parent := strings.Join(parts[:len(parts)-1], "/")
				dirMap[parent] = append(dirMap[parent], nodeIDs...)
				delete(dirMap, dir)
			}
		}
	}

	communities := make([]Community, 0)
	idx := 0
	for dir, nodeIDs := range dirMap {
		if len(nodeIDs) == 0 {
			continue
		}
		// Label from directory name
		parts := strings.Split(dir, "/")
		label := parts[len(parts)-1]
		if label == "" && len(parts) >= 2 {
			label = parts[len(parts)-2]
		}
		label = strings.ReplaceAll(label, "_", " ")
		label = strings.Title(label)

		// Compute cohesion: ratio of internal edges to possible edges
		nodeSet := map[string]bool{}
		for _, nid := range nodeIDs {
			nodeSet[nid] = true
		}
		internalEdges := 0
		for _, e := range edges {
			if nodeSet[e.Source] && nodeSet[e.Target] {
				internalEdges++
			}
		}
		n := len(nodeIDs)
		possibleEdges := n * (n - 1) / 2
		cohesion := 0.0
		if possibleEdges > 0 {
			cohesion = float64(internalEdges) / float64(possibleEdges)
		}

		communities = append(communities, Community{
			ID:       idx,
			Label:    label,
			Nodes:    nodeIDs,
			Cohesion: cohesion,
		})
		idx++
	}

	sort.Slice(communities, func(i, j int) bool {
		return len(communities[i].Nodes) > len(communities[j].Nodes)
	})
	for i := range communities {
		communities[i].ID = i
	}

	return communities
}

func dirGroupFiles(files []string) [][]string {
	groups := map[string][]string{}
	for _, f := range files {
		dir := filepath.Dir(f)
		groups[dir] = append(groups[dir], f)
	}
	result := make([][]string, 0, len(groups))
	for _, g := range groups {
		result = append(result, g)
	}
	return result
}

func extractTitle(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return ""
}

func extractHeadings(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	matches := headingRegex.FindAllStringSubmatch(string(data), -1)
	headings := make([]string, 0, len(matches))
	for _, m := range matches {
		headings = append(headings, strings.TrimSpace(m[1]))
	}
	return headings
}

func extractKeywords(headings []string, title string) []string {
	words := map[string]bool{}
	for _, h := range headings {
		for _, w := range strings.Fields(strings.ToLower(h)) {
			w = strings.Trim(w, ".,!?:;()[]{}\"'`#*-_")
			if len(w) > 3 && !isStopWord(w) {
				words[w] = true
			}
		}
	}
	for _, w := range strings.Fields(strings.ToLower(title)) {
		w = strings.Trim(w, ".,!?:;()[]{}\"'`#*-_")
		if len(w) > 3 && !isStopWord(w) {
			words[w] = true
		}
	}
	result := make([]string, 0, len(words))
	for w := range words {
		result = append(result, w)
	}
	return result
}

func keywordOverlap(a, b []string) int {
	set := map[string]bool{}
	for _, w := range a {
		set[w] = true
	}
	count := 0
	for _, w := range b {
		if set[w] {
			count++
		}
	}
	return count
}

var stopWords = map[string]bool{
	"this": true, "that": true, "with": true, "from": true,
	"they": true, "will": true, "have": true, "been": true,
	"were": true, "what": true, "when": true, "where": true,
	"which": true, "their": true, "about": true, "would": true,
	"could": true, "should": true, "there": true, "these": true,
	"those": true, "does": true, "into": true, "over": true,
	"also": true, "some": true, "than": true, "then": true,
	"them": true, "your": true, "each": true, "make": true,
	"like": true, "just": true, "more": true, "other": true,
	"very": true, "after": true, "most": true, "only": true,
	"come": true, "made": true, "find": true, "here": true,
	"thing": true, "many": true, "well": true, "back": true,
	"much": true, "before": true, "know": true, "need": true,
}

func isStopWord(w string) bool {
	return stopWords[w]
}

func extractGroup(filePath, scope string) string {
	rel := strings.TrimPrefix(filePath, scope+"/")
	if rel == filePath {
		rel = strings.TrimPrefix(filePath, scope)
	}
	rel = strings.TrimPrefix(rel, "/")

	parts := strings.SplitN(rel, "/", 2)
	if len(parts) > 0 {
		return parts[0]
	}
	return "other"
}

func extractLinks(fullPath, filePath string) []string {
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil
	}

	var links []string

	for _, m := range linkRegex.FindAllStringSubmatch(string(data), -1) {
		target := m[2]
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
			strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		if strings.HasSuffix(target, ".md") {
			links = append(links, target)
		}
	}

	for _, m := range wikilinkRegex.FindAllStringSubmatch(string(data), -1) {
		target := m[1]
		if i := strings.Index(target, "|"); i >= 0 {
			target = target[:i]
		}
		if i := strings.Index(target, "#"); i >= 0 {
			target = target[:i]
		}
		target = strings.TrimSpace(target)
		if target == "" {
			continue
		}
		if !strings.HasSuffix(target, ".md") {
			target += ".md"
		}
		links = append(links, target)
	}

	return links
}
