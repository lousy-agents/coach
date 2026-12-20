package doctor

// pathNodes names each real path a link resolution looks at by a number, kept for the rest of the run. A resolution
// moves from a folder to a child by the folder's number and the child's name, and back up by the folder's parent, so
// each step costs the length of one name, however deep the path, and a link whose text walks 1,000 folders down costs
// 1,000 steps, not the square of that (review round 2, R2-H2).
type pathNodes struct {
	nodes  []pathNode
	ids    map[nodeKey]int32
	byPath map[string]int32
}

// pathNode is one real path: the path itself, built once when it is first named, its parent folder, how many folders
// below the root it lies, what Lstat said about it once it was asked, and the child last stepped into, which makes
// padding such as "d/../" repeated cost a comparison a step.
type pathNode struct {
	path      string
	parent    int32
	depth     int
	fact      pathFact
	looked    bool
	lastName  string
	lastChild int32
}

type nodeKey struct {
	parent int32
	name   string
}

// rootNode is the tree's root, ".".
const rootNode int32 = 0

func newPathNodes() pathNodes {
	return pathNodes{nodes: []pathNode{{path: "."}}, ids: map[nodeKey]int32{}, byPath: map[string]int32{".": rootNode}}
}

// lastChild returns the child of parent last stepped into, when it is named name: a resolution that pads its text
// with "d/../" pays a comparison for each step.
func (p *pathNodes) lastChild(parent int32, name string) (int32, bool) {
	node := &p.nodes[parent]
	return node.lastChild, node.lastChild != rootNode && node.lastName == name
}

// child returns the number of the path name inside the folder parent, naming it the first time.
func (p *pathNodes) child(parent int32, name string) int32 {
	if id, named := p.lastChild(parent, name); named {
		return id
	}
	key := nodeKey{parent: parent, name: name}
	id, found := p.ids[key]
	if !found {
		id = int32(len(p.nodes))
		path := joinRepoPath(p.nodes[parent].path, name)
		p.nodes = append(p.nodes, pathNode{path: path, parent: parent, depth: p.nodes[parent].depth + 1})
		p.ids[key], p.byPath[path] = id, id
	}
	p.nodes[parent].lastName, p.nodes[parent].lastChild = name, id
	return id
}

// folder returns the number of a real folder the walk met, which holds no link, naming it and the folders above it
// the first time.
func (p *pathNodes) folder(path string) int32 {
	if id, found := p.byPath[path]; found {
		return id
	}
	parent, name := rootNode, path
	if cut := lastSlash(path); cut >= 0 {
		parent, name = p.folder(path[:cut]), path[cut+1:]
	}
	return p.child(parent, name)
}

func lastSlash(path string) int {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return i
		}
	}
	return -1
}

// nodeFact returns what the walk knows about the path node names, asking the FS only the first time. It reports false
// when the walk must stop.
func (w *walker) nodeFact(node int32) (pathFact, bool) {
	if n := &w.paths.nodes[node]; n.looked {
		return n.fact, true
	}
	fact, ok := w.lookUp(w.paths.nodes[node].path)
	if ok {
		w.paths.nodes[node].fact, w.paths.nodes[node].looked = fact, true
	}
	return fact, ok
}
