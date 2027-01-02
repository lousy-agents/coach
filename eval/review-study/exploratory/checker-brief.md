# Check claims about code

Each line of the list is a claim that somebody made about a code change: id, folder of the code, file, sometimes a line, and a sentence. The claims come from different sources in random order. You are not told which. Judge each on its own, by what the code does and not by how the sentence sounds.

The folder is a Git repository. The last commit is the code before the change, and the uncommitted files are the change. `CLAUDE.md` and `docs/engineering-rules.md` in it, where they exist, hold the project's rules.

Give each claim one verdict:

- `right`: what it says is true of this code, AND a maintainer would want it changed (wrong behavior in a situation that can really happen, a broken project rule, a test that does not test what it says, code that is hard to work with).
- `right_minor`: what it says is true, but a sensible maintainer would leave the code as it is: a mere measurement of code that reads well, something the function exists to do, a situation that is far-fetched or harmless.
- `wrong`: what it says is not true of this code, or the described harm cannot happen.
- `undecided`: you could not tell.

Prove it by running where that is cheap: write a small test or program in a COPY of the folder (`cp -r` to a folder below /tmp/chk/work), and never change the folders under /tmp/chk/code. Set `how` to `ran` if you ran something that shows it, else `read`. For a claim that only measures size or nesting, checking the code by eye is enough.

Write your answers to the given output file, one JSON object per line: {"id","verdict","how","note"}; note is at most 25 words. Every id must be in it once. Work only from /tmp/chk/code and your copies. Do not look at other folders on this machine, in particular not /home/claude, /tmp/g* or /tmp/rr, and do not use Git or the network to look for where the claims come from. Use about 40 tool calls at most, and batch your work.

Reply with the counts per verdict and nothing else.
