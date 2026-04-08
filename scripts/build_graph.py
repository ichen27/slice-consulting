#!/usr/bin/env python3
"""
Graphify-compatible knowledge graph builder for Slice Consulting.
Extracts entities, relationships, and communities from markdown files.
Outputs graph.json in graphify's schema.
"""

import os
import re
import sys
import json
import hashlib
from pathlib import Path
from collections import Counter, defaultdict
from typing import NamedTuple

import networkx as nx
import community as community_louvain  # python-louvain


# --- Extraction ---

STOP_WORDS = {
    'the', 'and', 'for', 'are', 'but', 'not', 'you', 'all', 'can', 'had',
    'her', 'was', 'one', 'our', 'out', 'has', 'have', 'been', 'some', 'them',
    'than', 'its', 'over', 'also', 'that', 'this', 'with', 'will', 'each',
    'from', 'they', 'were', 'which', 'their', 'would', 'there', 'could',
    'other', 'into', 'more', 'these', 'your', 'what', 'when', 'make',
    'like', 'just', 'very', 'after', 'most', 'only', 'should', 'about',
    'where', 'those', 'does', 'much', 'many', 'well', 'back', 'then',
    'here', 'come', 'made', 'find', 'know', 'need', 'thing', 'before',
    'being', 'same', 'another', 'while', 'last', 'might', 'still', 'since',
    'every', 'under', 'between', 'such', 'through', 'feel', 'seem',
    'keep', 'take', 'want', 'give', 'good', 'look', 'help', 'tell',
    'work', 'first', 'even', 'going', 'because', 'people', 'think', 'time',
    'year', 'right', 'day', 'way', 'part', 'place', 'case', 'week', 'point',
    'different', 'shall', 'including', 'without', 'please', 'thank', 'next',
    'following', 'below', 'above', 'using', 'used', 'however', 'during',
}

HEADING_RE = re.compile(r'^(#{1,4})\s+(.+)$', re.MULTILINE)
LINK_RE = re.compile(r'\[([^\]]*)\]\(([^)]+)\)')
BOLD_RE = re.compile(r'\*\*([^*]+)\*\*')
EMAIL_RE = re.compile(r'[\w.-]+@[\w.-]+\.\w+')
URL_RE = re.compile(r'https?://[^\s)]+')
BULLET_RE = re.compile(r'^\s*[-*+]\s+(.+)$', re.MULTILINE)


class FileInfo(NamedTuple):
    path: str
    title: str
    headings: list
    keywords: set
    entities: set
    links: list
    word_count: int


def extract_file(filepath: str, rel_path: str) -> FileInfo:
    """Extract structured info from a markdown file."""
    try:
        with open(filepath, 'r', errors='replace') as f:
            content = f.read()
    except Exception:
        return FileInfo(rel_path, rel_path.split('/')[-1], [], set(), set(), [], 0)

    # Title
    title = rel_path.split('/')[-1].replace('.md', '')
    for m in HEADING_RE.finditer(content):
        if m.group(1) == '#':
            title = m.group(2).strip()
            break

    # Headings
    headings = [m.group(2).strip() for m in HEADING_RE.finditer(content)]

    # Keywords from headings + bold text + full content
    keywords = set()
    text_sources = headings + [title] + BOLD_RE.findall(content)

    # Also extract from bullet points (common in meeting notes)
    bullets = BULLET_RE.findall(content)
    text_sources.extend(bullets[:20])  # Cap to avoid huge lists

    for text in text_sources:
        for word in re.findall(r'[a-zA-Z]{4,}', text.lower()):
            if word not in STOP_WORDS:
                keywords.add(word)

    # Extract significant terms from full body (top TF terms)
    all_words = re.findall(r'[a-zA-Z]{4,}', content.lower())
    word_freq = Counter(w for w in all_words if w not in STOP_WORDS)
    # Add top 15 most frequent terms as keywords
    for word, _ in word_freq.most_common(15):
        keywords.add(word)

    # Named entities: capitalized multi-word phrases
    entities = set()
    for m in re.finditer(r'\b([A-Z][a-z]+(?:\s+[A-Z][a-z]+)+)\b', content):
        entity = m.group(1)
        if len(entity) > 5 and len(entity) < 60:
            entities.add(entity)

    # Also treat bold terms as entities
    for bold in BOLD_RE.findall(content):
        bold = bold.strip()
        if 3 < len(bold) < 60 and not bold.startswith('http'):
            entities.add(bold)

    # Internal links
    links = []
    for m in LINK_RE.finditer(content):
        target = m.group(2)
        if not target.startswith(('http://', 'https://', '#', 'mailto:')):
            links.append(target)

    word_count = len(content.split())

    return FileInfo(rel_path, title, headings, keywords, entities, links, word_count)


# --- Graph Building ---

def build_graph(data_dir: str, scope: str) -> dict:
    """Build a graphify-compatible graph from markdown files."""
    scope_dir = os.path.join(data_dir, scope)
    if not os.path.isdir(scope_dir):
        return {"nodes": [], "edges": [], "hyperedges": [], "communities": {}, "cohesion": {}}

    # 1. Scan and extract all files
    files: dict[str, FileInfo] = {}
    for root, dirs, filenames in os.walk(scope_dir):
        # Skip hidden dirs
        dirs[:] = [d for d in dirs if not d.startswith('.')]
        for fname in filenames:
            if not fname.endswith('.md'):
                continue
            full_path = os.path.join(root, fname)
            rel_path = os.path.relpath(full_path, data_dir)
            info = extract_file(full_path, rel_path)
            files[rel_path] = info

    if not files:
        return {"nodes": [], "edges": [], "hyperedges": [], "communities": {}, "cohesion": {}}

    # 2. Build NetworkX graph
    G = nx.Graph()

    # Add nodes
    for path, info in files.items():
        node_id = path
        G.add_node(node_id,
                    label=info.title,
                    file_type="document",
                    source_file=path,
                    word_count=info.word_count)

    # 3. Extract edges

    # 3a. Explicit markdown links (EXTRACTED, confidence=1.0)
    for path, info in files.items():
        for link_target in info.links:
            resolved = os.path.normpath(os.path.join(os.path.dirname(path), link_target))
            if resolved in files and resolved != path:
                G.add_edge(path, resolved,
                           relation="references",
                           confidence="EXTRACTED",
                           confidence_score=1.0,
                           weight=1.0)

    # 3b. Shared entities (INFERRED)
    # Build entity -> files index
    entity_index = defaultdict(set)
    for path, info in files.items():
        for entity in info.entities:
            entity_index[entity.lower()].add(path)

    for entity, file_set in entity_index.items():
        file_list = list(file_set)
        if len(file_list) < 2 or len(file_list) > 6:
            continue
        for i in range(len(file_list)):
            for j in range(i + 1, len(file_list)):
                if not G.has_edge(file_list[i], file_list[j]):
                    score = min(1.0, 0.5 + 0.1 * len(file_list))
                    G.add_edge(file_list[i], file_list[j],
                               relation="conceptually_related_to",
                               confidence="INFERRED",
                               confidence_score=score,
                               weight=score)

    # 3c. Keyword similarity (INFERRED) — Jaccard coefficient
    paths = list(files.keys())
    for i in range(len(paths)):
        ki = files[paths[i]].keywords
        if not ki:
            continue
        for j in range(i + 1, len(paths)):
            kj = files[paths[j]].keywords
            if not kj:
                continue
            intersection = ki & kj
            union = ki | kj
            if not union:
                continue
            jaccard = len(intersection) / len(union)
            if jaccard >= 0.25 and len(intersection) >= 8:
                if not G.has_edge(paths[i], paths[j]):
                    G.add_edge(paths[i], paths[j],
                               relation="semantically_similar_to",
                               confidence="INFERRED",
                               confidence_score=round(min(1.0, jaccard * 2), 3),
                               weight=round(jaccard, 3))

    # 3d. Directory proximity — chain neighbors (INFERRED)
    dir_groups = defaultdict(list)
    for path in sorted(files.keys()):
        d = os.path.dirname(path)
        dir_groups[d].append(path)

    for d, group in dir_groups.items():
        if len(group) < 2 or len(group) > 50:
            continue
        for k in range(1, len(group)):
            if not G.has_edge(group[k - 1], group[k]):
                G.add_edge(group[k - 1], group[k],
                           relation="shares_data_with",
                           confidence="INFERRED",
                           confidence_score=0.3,
                           weight=0.3)

    # 4. Community detection (Louvain)
    if len(G.nodes) > 0 and len(G.edges) > 0:
        partition = community_louvain.best_partition(G, resolution=1.2)
    else:
        partition = {n: 0 for n in G.nodes}

    # Group nodes by community
    comm_nodes = defaultdict(list)
    for node, comm_id in partition.items():
        comm_nodes[comm_id].append(node)

    # Label communities by most common directory or entity
    communities = {}
    cohesion = {}
    for comm_id, node_list in sorted(comm_nodes.items(), key=lambda x: -len(x[1])):
        # Find label from most common directory leaf
        dir_counts = Counter()
        for node in node_list:
            parts = node.split('/')
            if len(parts) >= 2:
                dir_counts[parts[-2]] += 1

        if dir_counts:
            label = dir_counts.most_common(1)[0][0]
        else:
            label = f"Cluster {comm_id}"

        # Clean label
        label = label.replace('_', ' ').strip()
        if label:
            label = label[0].upper() + label[1:]

        communities[label] = node_list

        # Compute cohesion
        subgraph = G.subgraph(node_list)
        n = len(node_list)
        possible = n * (n - 1) / 2 if n > 1 else 1
        actual = subgraph.number_of_edges()
        cohesion[label] = round(actual / possible, 4) if possible > 0 else 0

    # 5. Build output in graphify schema
    nodes_out = []
    for node in G.nodes:
        data = G.nodes[node]
        nodes_out.append({
            "id": node,
            "label": data.get("label", node.split("/")[-1]),
            "file_type": data.get("file_type", "document"),
            "source_file": data.get("source_file", node),
            "source_location": None,
            "source_url": None,
            "captured_at": None,
            "author": None,
            "contributor": None,
        })

    edges_out = []
    for u, v, data in G.edges(data=True):
        edges_out.append({
            "source": u,
            "target": v,
            "relation": data.get("relation", "related_to"),
            "confidence": data.get("confidence", "INFERRED"),
            "confidence_score": data.get("confidence_score", 0.5),
            "source_file": u,
            "source_location": None,
            "weight": data.get("weight", 1.0),
        })

    # Hyperedges: group shared entities as hyperedges
    hyperedges = []
    for entity, file_set in entity_index.items():
        if 3 <= len(file_set) <= 15:
            hyperedges.append({
                "id": re.sub(r'[^a-z0-9]+', '_', entity.lower()).strip('_'),
                "label": entity,
                "nodes": list(file_set),
                "relation": "participate_in",
                "confidence": "INFERRED",
                "confidence_score": 0.7,
                "source_file": None,
            })

    return {
        "nodes": nodes_out,
        "edges": edges_out,
        "hyperedges": hyperedges,
        "communities": communities,
        "cohesion": cohesion,
    }


# --- Cache ---

def compute_cache_hash(scope_dir: str) -> str:
    """SHA256 of all file mtimes in scope for change detection."""
    h = hashlib.sha256()
    for root, dirs, filenames in os.walk(scope_dir):
        dirs[:] = sorted(d for d in dirs if not d.startswith('.'))
        for fname in sorted(filenames):
            if fname.endswith('.md'):
                full = os.path.join(root, fname)
                h.update(f"{full}:{os.path.getmtime(full)}".encode())
    return h.hexdigest()


def main():
    if len(sys.argv) < 3:
        print("Usage: build_graph.py <data_dir> <scope>", file=sys.stderr)
        sys.exit(1)

    data_dir = sys.argv[1]
    scope = sys.argv[2]
    out_dir = os.path.join(data_dir, "graphify-out")
    out_path = os.path.join(out_dir, "graph.json")
    cache_path = os.path.join(out_dir, ".cache_hash")
    scope_dir = os.path.join(data_dir, scope)

    # Check cache
    current_hash = compute_cache_hash(scope_dir)
    if os.path.exists(cache_path) and os.path.exists(out_path):
        with open(cache_path) as f:
            cached_hash = f.read().strip()
        if cached_hash == current_hash:
            print(json.dumps({"status": "cached", "path": out_path}))
            return

    # Build
    print(f"Building graph for {scope}...", file=sys.stderr)
    graph = build_graph(data_dir, scope)

    os.makedirs(out_dir, exist_ok=True)
    with open(out_path, 'w') as f:
        json.dump(graph, f, indent=2)

    with open(cache_path, 'w') as f:
        f.write(current_hash)

    stats = {
        "status": "built",
        "path": out_path,
        "nodes": len(graph["nodes"]),
        "edges": len(graph["edges"]),
        "hyperedges": len(graph["hyperedges"]),
        "communities": len(graph["communities"]),
    }
    print(json.dumps(stats))


if __name__ == "__main__":
    main()
