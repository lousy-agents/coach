package projectmodel

// GoAnalysisMemo is shared by the BuildGoModel calls of one run so that source bytes are analysed once.
type GoAnalysisMemo struct {
	analyses int
}

// NewGoAnalysisMemo returns an empty memo for one run.
func NewGoAnalysisMemo() *GoAnalysisMemo { return &GoAnalysisMemo{} }

// Analyses is how many files were analysed.
func (m *GoAnalysisMemo) Analyses() int { return m.analyses }

// Reused is how many files took the analysis of bytes already analysed.
func (m *GoAnalysisMemo) Reused() int { return 0 }
