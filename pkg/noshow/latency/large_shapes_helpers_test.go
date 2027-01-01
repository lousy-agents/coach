package latency_test

import "fmt"

// largeShape is a kind of repository of largeRepository entries that the uniform one does not stand for.
type largeShape struct {
	name, folder string
	made         func() *repository
}

var largeShapes = []largeShape{
	{"most files in modules and 9,900 in one folder", "50000-entries-flat", repositoryWithFlatFolder},
	{"2,380 small modules with a .gitignore each", "50000-entries-modules", repositoryOfSmallModules},
	{"909 deep Java modules with a .gitignore each", "50000-entries-gradle", repositoryOfGradleModules},
}

// repositoryWithFlatFolder has one folder with very many files, and the walk comes to it last.
func repositoryWithFlatFolder() *repository {
	r := repositoryOfShape()
	for f := range 9_900 {
		r.add(fmt.Sprintf("assets/icon-%05d.svg", f), "")
	}
	return r.filledWith(func(module string) { r.addModule(module, 6, 5) })
}

func repositoryOfSmallModules() *repository {
	r := repositoryOfShape()
	return r.filledWith(func(module string) {
		r.add(module+"/.gitignore", "/build\n")
		r.addModule(module, 3, 4)
	})
}

// repositoryOfGradleModules has the deep source folders of Java.
func repositoryOfGradleModules() *repository {
	r := repositoryOfShape()
	return r.filledWith(func(module string) {
		r.add(module+"/.gitignore", "/build\n")
		r.add(module+"/build.gradle.kts", "")
		sets := []string{"main", "test", "androidTest"}
		for f := range 12 * len(sets) {
			r.add(fmt.Sprintf("%s/src/%s/java/com/example/%s/File%02d.kt", module, sets[f%len(sets)], module[len(shapedModules):], f), "")
		}
	})
}

// shapedModules is the folder of a shape's modules.
const shapedModules = "app/"

func repositoryOfShape() *repository {
	r := newRepository()
	r.add("CLAUDE.md", "@AGENTS.md\n")
	r.add("AGENTS.md", "# Rules\n")
	r.add(".gitignore", "node_modules/\n/dist\n*.log\n.env*\n")
	return r
}

// filledWith adds modules while another fits into largeRepository, and files at the root for what is left.
func (r *repository) filledWith(addModule func(folder string)) *repository {
	perModule := 0
	for m := 0; r.size()+perModule <= largeRepository; m++ {
		before := r.size()
		addModule(fmt.Sprintf(shapedModules+"m%04d", m))
		perModule = r.size() - before
	}
	r.fillUpTo(largeRepository)
	return r
}

func (r *repository) addModule(module string, folders, files int) {
	for f := range 3 {
		r.add(fmt.Sprintf("%s/f%d.ts", module, f), "")
	}
	for d := range folders {
		for f := range files {
			r.add(fmt.Sprintf("%s/src/s%02d/f%d.ts", module, d, f), "")
		}
	}
}
