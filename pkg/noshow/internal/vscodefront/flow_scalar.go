package vscodefront

import "bytes"

// flowScalar reads text between brackets, which goes on over the next lines when neither they nor it have quotes.
func (p *parser) flowScalar() Scalar {
	read := scalarOf(p.advance())
	joined := false
	for read.IsPlain {
		used := 0
		for p.peek(used).isSpace() {
			used++
		}
		next := p.peek(used)
		if next.kind != scalar || !next.isPlain {
			break
		}
		if !joined {
			read.Text, joined = bytes.Clone(read.Text), true
		}
		kept := keptText(read.Text)
		kept.add(' ')
		kept.add(next.text...)
		read.Text, read.End = kept, next.end
		p.use(used + 1)
	}
	return read
}
