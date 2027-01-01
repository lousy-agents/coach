You check how a program sorted review findings. You see ten findings that reviewers wrote about code changes. For each one you also see the code around the place it names, and the problems that are known to be in that change.

For each finding, decide which known problem it describes, if any.

- It describes a problem when a developer who acts on the finding would look at that problem and understand what is wrong.
- The same place is not enough. A finding about something else in the same function describes none of them.
- The words do not have to match, and the file or line may be a little off.
- When you are not sure, answer null.

Work only from what is below. Answer with one JSON object per line, in the order of the findings, and nothing else:

{"finding": "f01", "problem": "p2"}
{"finding": "f02", "problem": null}

{{items}}
