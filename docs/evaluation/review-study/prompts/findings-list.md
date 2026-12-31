Write the problems to `{{findings_path}}`, one JSON object per line, each as soon as you have confirmed it:

{"file": "path from the repository root", "line": 12, "category": "error_handling", "sentence": "One sentence that says what is wrong and names the function it is in."}

`line` is the line in the file as it is now. `category` is one of: correctness, error_handling, concurrency, security, resource, api_contract, state, architecture, complexity, tests, other.

Write one line per problem, and list every problem you confirmed. There is no limit. If you find none, create the file and leave it empty.
